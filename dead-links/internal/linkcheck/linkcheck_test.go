package linkcheck

import (
	"context"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"sync/atomic"
	"testing"
	"time"
)

// site answers each path as its name says.
func site(t *testing.T) *httptest.Server {
	t.Helper()
	mux := http.NewServeMux()
	mux.HandleFunc("/ok", func(http.ResponseWriter, *http.Request) {})
	mux.HandleFunc("/404", http.NotFound)
	mux.HandleFunc("/410", func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusGone) })
	mux.HandleFunc("/500", func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusInternalServerError) })
	mux.HandleFunc("/slow", func(_ http.ResponseWriter, r *http.Request) {
		select {
		case <-r.Context().Done():
		case <-time.After(3 * time.Second):
		}
	})
	mux.HandleFunc("/moved", func(w http.ResponseWriter, r *http.Request) { http.Redirect(w, r, "/404", http.StatusFound) })
	mux.HandleFunc("/moved-ok", func(w http.ResponseWriter, r *http.Request) { http.Redirect(w, r, "/ok", http.StatusMovedPermanently) })
	mux.HandleFunc("/loop", func(w http.ResponseWriter, r *http.Request) { http.Redirect(w, r, "/loop", http.StatusFound) })
	mux.HandleFunc("/no-head", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodHead {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		if r.Header.Get("Range") != "bytes=0-0" {
			t.Errorf("the GET after a refused HEAD asks for Range %q", r.Header.Get("Range"))
		}
		w.WriteHeader(http.StatusPartialContent)
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return srv
}

func TestCheckVerdicts(t *testing.T) {
	srv := site(t)
	c := New(Options{Timeout: 300 * time.Millisecond})
	cases := []struct {
		path    string
		verdict Verdict
		reason  string
	}{
		{"/ok", Alive, ""},
		{"/404", Dead, ReasonNotFound},
		{"/410", Dead, ReasonGone},
		{"/500", Unknown, ReasonServer},
		{"/slow", Unknown, ReasonTimeout},
		{"/moved", Dead, ReasonNotFound},
		{"/moved-ok", Alive, ""},
		{"/loop", Unknown, ReasonRedirects},
		{"/no-head", Alive, ""},
	}
	for _, tc := range cases {
		t.Run(tc.path, func(t *testing.T) {
			r := c.Check(context.Background(), srv.URL+tc.path)
			if r.Verdict != tc.verdict || r.Reason != tc.reason {
				t.Errorf("%s: verdict %d reason %q, want %d %q", tc.path, r.Verdict, r.Reason, tc.verdict, tc.reason)
			}
		})
	}
}

func TestRefusedConnectionIsDead(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	addr := ln.Addr().String()
	_ = ln.Close()
	r := New(Options{Timeout: 2 * time.Second}).Check(context.Background(), "http://"+addr+"/post/1")
	if r.Verdict != Dead || r.Reason != ReasonRefused {
		t.Errorf("a closed port: verdict %d reason %q, want dead, refused", r.Verdict, r.Reason)
	}
}

func TestErrorsClassified(t *testing.T) {
	wrap := func(err error) error { return &url.Error{Op: "Head", URL: "https://gone.example/", Err: err} }
	cases := []struct {
		name    string
		err     error
		verdict Verdict
	}{
		{"no such host", wrap(&net.DNSError{Err: "no such host", Name: "gone.example", IsNotFound: true}), Dead},
		{"dns timeout", wrap(&net.DNSError{Err: "timeout", Name: "slow.example", IsTimeout: true}), Unknown},
		{"deadline", wrap(context.DeadlineExceeded), Unknown},
		{"other", wrap(errors.New("tls: bad certificate")), Unknown},
	}
	for _, tc := range cases {
		if got := fromError("https://gone.example/", tc.err).Verdict; got != tc.verdict {
			t.Errorf("%s: verdict %d, want %d", tc.name, got, tc.verdict)
		}
	}
}

func TestPerHostLimit(t *testing.T) {
	var now, most atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		n := now.Add(1)
		defer now.Add(-1)
		for m := most.Load(); n > m; m = most.Load() {
			if most.CompareAndSwap(m, n) {
				break
			}
		}
		time.Sleep(30 * time.Millisecond)
	}))
	defer srv.Close()
	addresses := make([]string, 12)
	for i := range addresses {
		addresses[i] = srv.URL + "/post/" + string(rune('a'+i))
	}
	var calls []int
	results := New(Options{Workers: 4, PerHost: 2}).CheckAll(context.Background(), addresses, func(n int) { calls = append(calls, n) })
	if most.Load() > 2 {
		t.Errorf("%d requests at once on one host, want at most 2", most.Load())
	}
	for i, r := range results {
		if r.Verdict != Alive || r.URL != addresses[i] {
			t.Errorf("result %d: %+v", i, r)
		}
	}
	if len(calls) != len(addresses) || calls[len(calls)-1] != len(addresses) {
		t.Errorf("progress calls %v", calls)
	}
}

func TestAnswersKept(t *testing.T) {
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		if r.URL.Path == "/500" {
			w.WriteHeader(http.StatusBadGateway)
		}
	}))
	defer srv.Close()
	c := New(Options{})
	for range 2 {
		c.CheckAll(context.Background(), []string{srv.URL + "/ok", srv.URL + "/500"}, nil)
	}
	if hits.Load() != 3 {
		t.Errorf("%d requests, want 3: an alive answer kept, a could-not-check one asked again", hits.Load())
	}
}

func TestCancelledCallLeavesTheRestUnknown(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	results := New(Options{}).CheckAll(ctx, []string{"http://127.0.0.1:1/a", "http://127.0.0.1:1/b"}, nil)
	for _, r := range results {
		if r.Verdict != Unknown {
			t.Errorf("%s: verdict %d after the call ended, want unknown", r.URL, r.Verdict)
		}
	}
}
