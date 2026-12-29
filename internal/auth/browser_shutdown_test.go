// SPDX-License-Identifier: Apache-2.0

package auth

import (
	"context"
	"testing"
	"time"

	"github.com/ostendorf-cloud/my-wishes/internal/accountmail"
)

func TestMailDuringDrain(t *testing.T) {
	t.Parallel()
	b := &BrowserAccounts{workers: new(accountmail.Workers)}
	ctx, stop := context.WithCancel(t.Context())
	stop()
	b.RunCleanup(ctx, time.Minute)
	delivered := make(chan struct{})
	if !b.workers.Submit(func(context.Context) { close(delivered) }) {
		t.Fatal("cleanup stopped mail while HTTP was draining")
	}
	b.CloseMail(time.Now().Add(time.Minute))
	if b.workers.Submit(func(context.Context) {}) {
		t.Fatal("accepted after mail shutdown")
	}
	select {
	case <-delivered:
	default:
		t.Fatal("shutdown returned before delivery")
	}
}
