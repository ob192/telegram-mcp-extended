// Per-part retries for uploads.

package kernel

import (
	"context"
	"errors"
	"time"

	"github.com/gotd/td/telegram/uploader"
	"github.com/gotd/td/tg"
	"github.com/gotd/td/tgerr"
)

const (
	partAttempts  = 8
	partBackoff   = time.Second
	partMaxPause  = 15 * time.Second
	partFloodWait = time.Minute
)

// retryParts resends a file part that failed. Telegram drops a connection
// now and then (or answers RPC_MCGET_FAIL); gotd reconnects, but the part
// in flight fails with "engine forcibly closed", and without a retry one
// such part ends a 2 GB upload. A part is keyed by file id and index, so
// sending it again is safe.
type retryParts struct {
	api   uploader.Client
	sleep func(context.Context, time.Duration) error
}

func newRetryParts(api uploader.Client) *retryParts {
	return &retryParts{api: api, sleep: sleepCtx}
}

func (r *retryParts) UploadSaveFilePart(ctx context.Context, req *tg.UploadSaveFilePartRequest) (bool, error) {
	return r.do(ctx, func() (bool, error) { return r.api.UploadSaveFilePart(ctx, req) })
}

func (r *retryParts) UploadSaveBigFilePart(ctx context.Context, req *tg.UploadSaveBigFilePartRequest) (bool, error) {
	return r.do(ctx, func() (bool, error) { return r.api.UploadSaveBigFilePart(ctx, req) })
}

func (r *retryParts) do(ctx context.Context, call func() (bool, error)) (bool, error) {
	pause := partBackoff
	var err error
	for attempt := 1; ; attempt++ {
		var ok bool
		if ok, err = call(); err == nil {
			return ok, nil
		}
		wait, retry := partRetryable(err)
		if !retry || attempt == partAttempts || ctx.Err() != nil {
			return false, err
		}
		if wait == 0 {
			wait = pause
			pause = min(pause*2, partMaxPause)
		}
		if serr := r.sleep(ctx, wait); serr != nil {
			return false, err
		}
	}
}

// partRetryable says whether a failed part is worth sending again, and how
// long Telegram asked to wait first (0: use the backoff).
func partRetryable(err error) (time.Duration, bool) {
	if d, ok := tgerr.AsFloodWait(err); ok {
		return d, d <= partFloodWait
	}
	var rpcErr *tgerr.Error
	if errors.As(err, &rpcErr) {
		// 4xx is a bad request (wrong part, file too big): sending it again
		// gives the same answer. 5xx and -503 are Telegram's own trouble.
		return 0, rpcErr.Code >= 500 || rpcErr.Code < 0
	}
	// Transport errors: a dropped connection, a request never acknowledged.
	return 0, true
}

func sleepCtx(ctx context.Context, d time.Duration) error {
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-t.C:
		return nil
	}
}
