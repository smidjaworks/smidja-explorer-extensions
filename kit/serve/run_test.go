package serve

import (
	"context"
	"io"
	"log/slog"
	"net"
	"net/http"
	"testing"
	"time"
)

// A call under way when the program is told to stop ends before it does.
func TestRunWaitsForACallUnderWay(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	addr := ln.Addr().String()
	_ = ln.Close()
	ctx, stop := context.WithCancel(context.Background())
	defer stop()
	finish, answered := make(chan struct{}), make(chan string, 1)
	srv := &http.Server{Addr: addr, ReadHeaderTimeout: time.Second, Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/slow" {
			stop()
			<-finish
			_, _ = io.WriteString(w, "done")
		}
	})}
	returned := make(chan error, 1)
	go func() { returned <- runUntil(ctx, slog.New(slog.DiscardHandler), srv) }()
	for range 50 {
		if res, err := http.Get("http://" + addr + "/"); err == nil {
			_ = res.Body.Close()
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	go func() {
		res, err := http.Get("http://" + addr + "/slow")
		if err != nil {
			answered <- err.Error()
			return
		}
		defer func() { _ = res.Body.Close() }()
		body, _ := io.ReadAll(res.Body)
		answered <- string(body)
	}()
	<-ctx.Done()
	select {
	case err := <-returned:
		t.Errorf("the program stopped with a call under way: %v", err)
	case <-time.After(200 * time.Millisecond):
	}
	close(finish)
	if got := <-answered; got != "done" {
		t.Errorf("the call under way answered %q, want done", got)
	}
}
