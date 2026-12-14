package kernel

import (
	"testing"

	"github.com/gotd/td/tg"
	"github.com/gotd/td/tgmock"
)

// newMockClient is kerneltest.NewMockClient, which kernel tests cannot import.
func newMockClient(t *testing.T) (*Client, *tgmock.Mock) {
	t.Helper()
	mock := tgmock.NewRequire(t)
	peers, err := NewPeerCache(nil, "")
	if err != nil {
		t.Fatal(err)
	}
	sends, err := NewSendLog(nil, "")
	if err != nil {
		t.Fatal(err)
	}
	return &Client{
		Peers:   peers,
		Sends:   sends,
		Lookups: NewLookupCap("username lookup", 30, 10),
		TestAPI: tg.NewClient(mock),
	}, mock
}
