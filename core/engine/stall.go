package engine

import (
	"context"
	"errors"
	"io"
	"net/http"
	"time"
)

// Stall check (D57). Filters in some networks let a connection to a foreign server through and then stop it
// after the first few kilobytes (often 16–20 KB), so a tiny request (the exit-IP check) succeeds while pages
// and downloads hang. After the exit-IP check passes, a test downloads StallBytes through the same path; when
// the data stops coming for StallIdle the result is CodeStalled instead of a time. Anything else that goes
// wrong with the download (an error status, a refused connection, a slow but moving transfer) proves nothing
// about the path and passes.

const (
	// DefaultStallURL returns StallBytes of data (any https URL returning at least that much will do).
	DefaultStallURL = "https://speed.cloudflare.com/__down?bytes=131072"
	StallBytes      = 128 << 10
	StallIdle       = 7 * time.Second
	stallMax        = 30 * time.Second
)

var errStalled = errors.New("data stopped after the first kilobytes; the connection is likely throttled")

// stallCheck downloads StallBytes from url with client; it returns CodeStalled only when the transfer stopped.
func stallCheck(ctx context.Context, client *http.Client, url string, idle time.Duration) error {
	// Ends a little before the caller's deadline, so a slow but moving download passes and the caller still
	// has time to keep the result.
	end := time.Now().Add(stallMax)
	if dl, ok := ctx.Deadline(); ok && dl.Add(-2*time.Second).Before(end) {
		end = dl.Add(-2 * time.Second)
	}
	ctx, cancel := context.WithDeadline(ctx, end)
	defer cancel()
	ctx, stop := context.WithCancelCause(ctx)
	defer stop(nil)
	progress := make(chan struct{}, 1)
	go func() { // cancels the request when nothing arrives for idle (before the answer or within it)
		t := time.NewTimer(idle)
		defer t.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-progress:
				t.Reset(idle)
			case <-t.C:
				stop(errStalled)
				return
			}
		}
	}()
	stalled := func() error {
		if errors.Is(context.Cause(ctx), errStalled) {
			return newErr(CodeStalled, errStalled)
		}
		return nil // cancelled by the caller, or slow but moving until the end
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil
	}
	resp, err := client.Do(req)
	if err != nil {
		return stalled()
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil
	}
	buf := make([]byte, 16<<10)
	var got int64
	for got < StallBytes {
		n, err := resp.Body.Read(buf)
		got += int64(n)
		if n > 0 {
			select {
			case progress <- struct{}{}:
			default:
			}
		}
		if err == io.EOF {
			return nil // a shorter answer than asked: nothing to judge
		}
		if err != nil {
			return stalled()
		}
	}
	return nil
}

func (e *Engine) stallURL() string {
	if u := e.st.Options.StallURL; u != "" {
		return u
	}
	return DefaultStallURL
}

func isStalled(err error) bool {
	var e *Error
	return errors.As(err, &e) && e.Code == CodeStalled
}
