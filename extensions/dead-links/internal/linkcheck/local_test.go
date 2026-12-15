package linkcheck

import (
	"context"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"syscall"
	"testing"
)

func TestLocalHosts(t *testing.T) {
	for host, want := range map[string][2]bool{ // loopback, local
		"localhost": {true, true}, "LOCALHOST.": {true, true}, "ui.localhost": {true, true},
		"127.0.0.1": {true, true}, "127.8.0.1": {true, true}, "::1": {true, true}, "0.0.0.0": {true, true},
		"192.168.1.20": {false, true}, "10.0.0.4": {false, true}, "nas": {false, true}, "nas.local": {false, true},
		"example.com": {false, false}, "93.184.215.14": {false, false}, "localhost.example.com": {false, false}, "": {false, false},
	} {
		if got := [2]bool{isLoopback(host), isLocal(host)}; got != want {
			t.Errorf("%q: loopback, local %v, want %v", host, got, want)
		}
	}
}

// In a container, this computer's addresses are not asked: nothing there
// is the owner's page, alive or dead.
func TestContainerDoesNotAskLoopback(t *testing.T) {
	asked := false
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		asked = true
		http.NotFound(w, r)
	}))
	defer srv.Close()
	r := New(Options{Container: true}).Check(context.Background(), srv.URL+"/post")
	if asked || r.Verdict != Unknown || r.Reason != ReasonLocal {
		t.Errorf("asked %v, verdict %d reason %q; want not asked, unknown, local", asked, r.Verdict, r.Reason)
	}
}

// failing is a transport whose every request fails.
type failing struct{ err error }

func (f failing) RoundTrip(*http.Request) (*http.Response, error) { return nil, f.err }

func TestContainerLocalFailureIsNotDead(t *testing.T) {
	refused := &net.OpError{Op: "dial", Err: syscall.ECONNREFUSED}
	noHost := &net.DNSError{Err: "no such host", IsNotFound: true}
	for _, tc := range []struct {
		address   string
		err       error
		container bool
		want      Verdict
	}{
		{"http://nas.local/a", noHost, true, Unknown},
		{"http://192.168.1.20:8188/a", refused, true, Unknown},
		{"http://192.168.1.20:8188/a", refused, false, Dead},
		{"https://gone.example/a", noHost, true, Dead},
		{"https://gone.example/a", refused, true, Dead},
		{"https://gone.example/a", errors.New("tls"), true, Unknown},
	} {
		c := New(Options{Container: tc.container, Transport: failing{tc.err}})
		if r := c.Check(context.Background(), tc.address); r.Verdict != tc.want {
			t.Errorf("%s, container %v, %v: verdict %d, want %d", tc.address, tc.container, tc.err, r.Verdict, tc.want)
		}
	}
}

// Some sites answer HEAD 404 or 410 for a page a GET finds.
func TestNotFoundToHeadAlone(t *testing.T) {
	for _, status := range []int{http.StatusNotFound, http.StatusGone} {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Method == http.MethodHead {
				w.WriteHeader(status)
			}
		}))
		if r := New(Options{}).Check(context.Background(), srv.URL); r.Verdict != Alive {
			t.Errorf("HEAD %d, GET 200: verdict %d, want alive", status, r.Verdict)
		}
		srv.Close()
	}
}
