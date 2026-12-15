package kernel

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/gotd/td/tg"
	"github.com/gotd/td/tgerr"
)

type flakyParts struct {
	errs  []error // returned in turn, then success
	calls int
}

func (f *flakyParts) next() (bool, error) {
	f.calls++
	if f.calls <= len(f.errs) {
		return false, f.errs[f.calls-1]
	}
	return true, nil
}

func (f *flakyParts) UploadSaveFilePart(context.Context, *tg.UploadSaveFilePartRequest) (bool, error) {
	return f.next()
}

func (f *flakyParts) UploadSaveBigFilePart(context.Context, *tg.UploadSaveBigFilePartRequest) (bool, error) {
	return f.next()
}

func testRetry(f *flakyParts) (*retryParts, *[]time.Duration) {
	var waits []time.Duration
	r := newRetryParts(f)
	r.sleep = func(ctx context.Context, d time.Duration) error { waits = append(waits, d); return ctx.Err() }
	return r, &waits
}

// The errors from the lesson uploads that failed on 2026-12-15.
var (
	engineClosed = fmt.Errorf("rpcDoRequest: retryUntilAck: engine forcibly closed: %w", context.Canceled)
	mcgetFail    = &tgerr.Error{Code: 500, Message: "RPC_MCGET_FAIL", Type: "RPC_MCGET_FAIL"}
)

func TestRetryPartsRecovers(t *testing.T) {
	f := &flakyParts{errs: []error{engineClosed, mcgetFail, engineClosed}}
	r, waits := testRetry(f)
	ok, err := r.UploadSaveBigFilePart(context.Background(), &tg.UploadSaveBigFilePartRequest{FilePart: 1460})
	if err != nil || !ok || f.calls != 4 {
		t.Fatalf("ok=%v err=%v calls=%d", ok, err, f.calls)
	}
	if want := []time.Duration{time.Second, 2 * time.Second, 4 * time.Second}; fmt.Sprint(*waits) != fmt.Sprint(want) {
		t.Errorf("waits %v, want %v", *waits, want)
	}
}

func TestRetryPartsFloodWait(t *testing.T) {
	f := &flakyParts{errs: []error{&tgerr.Error{Code: 420, Message: "FLOOD_WAIT_7", Type: "FLOOD_WAIT", Argument: 7}}}
	r, waits := testRetry(f)
	if _, err := r.UploadSaveFilePart(context.Background(), &tg.UploadSaveFilePartRequest{}); err != nil {
		t.Fatal(err)
	}
	if len(*waits) != 1 || (*waits)[0] != 7*time.Second {
		t.Errorf("waits %v", *waits)
	}
}

func TestRetryPartsGivesUp(t *testing.T) {
	bad := &tgerr.Error{Code: 400, Message: "FILE_PART_INVALID", Type: "FILE_PART_INVALID"}
	f := &flakyParts{errs: []error{bad}}
	r, _ := testRetry(f)
	if _, err := r.UploadSaveFilePart(context.Background(), &tg.UploadSaveFilePartRequest{}); !errors.Is(err, bad) || f.calls != 1 {
		t.Errorf("400 must not be retried: err=%v calls=%d", err, f.calls)
	}

	errs := make([]error, 20)
	for i := range errs {
		errs[i] = engineClosed
	}
	f = &flakyParts{errs: errs}
	r, waits := testRetry(f)
	if _, err := r.UploadSaveBigFilePart(context.Background(), &tg.UploadSaveBigFilePartRequest{}); err == nil || f.calls != partAttempts {
		t.Errorf("calls=%d err=%v", f.calls, err)
	}
	if last := (*waits)[len(*waits)-1]; last != partMaxPause {
		t.Errorf("backoff not capped: %v", *waits)
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	f = &flakyParts{errs: []error{engineClosed}}
	r, _ = testRetry(f)
	if _, err := r.UploadSaveBigFilePart(ctx, &tg.UploadSaveBigFilePartRequest{}); err == nil || f.calls != 1 {
		t.Errorf("a cancelled call must stop: calls=%d", f.calls)
	}
}
