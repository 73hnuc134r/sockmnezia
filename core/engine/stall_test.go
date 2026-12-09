package engine

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// D57: a download that stops (before the answer or within it) is CodeStalled; a complete, short, failed or slow
// but moving one proves nothing and passes.
func TestStallCheck(t *testing.T) {
	const idle = 300 * time.Millisecond
	chunk := strings.Repeat("x", 1024)
	hang := make(chan struct{})
	defer close(hang)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		f := w.(http.Flusher)
		switch r.URL.Path {
		case "/full":
			w.Write([]byte(strings.Repeat(chunk, StallBytes/1024)))
		case "/short":
			w.Write([]byte(chunk))
		case "/missing":
			http.NotFound(w, r)
		case "/freeze": // the first 16 KB, then nothing
			w.Header().Set("Content-Length", "131072")
			w.Write([]byte(strings.Repeat(chunk, 16)))
			f.Flush()
			select {
			case <-hang:
			case <-r.Context().Done():
			}
		case "/silent": // no answer at all
			select {
			case <-hang:
			case <-r.Context().Done():
			}
		case "/slow": // moving, but slower than the deadline allows
			w.Header().Set("Content-Length", "131072")
			for range 128 {
				if _, err := w.Write([]byte(chunk)); err != nil {
					return
				}
				f.Flush()
				select {
				case <-time.After(idle / 3):
				case <-r.Context().Done():
					return
				}
			}
		}
	}))
	defer srv.Close()
	for path, want := range map[string]bool{"/full": false, "/short": false, "/missing": false, "/freeze": true, "/silent": true, "/slow": false} {
		ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
		err := stallCheck(ctx, srv.Client(), srv.URL+path, idle)
		cancel()
		if isStalled(err) != want || (!want && err != nil) {
			t.Errorf("%s: %v", path, err)
		}
	}
	if err := stallCheck(context.Background(), http.DefaultClient, "http://127.0.0.1:1/", idle); err != nil {
		t.Errorf("refused: %v", err)
	}
}
