package main

import (
	"context"
	"log/slog"
	"net"
	"net/http"
	"testing"
	"time"
)

// Cancel only once Serve is accepting connections. Shutdown must close
// the listener to unblock Accept, just as it would with a TCP socket.
type cancelListener struct {
	cancel context.CancelFunc
	closed chan struct{}
}

func (l *cancelListener) Addr() net.Addr { return &net.TCPAddr{} }
func (l *cancelListener) Accept() (net.Conn, error) {
	l.cancel()
	<-l.closed
	return nil, net.ErrClosed
}
func (l *cancelListener) Close() error {
	close(l.closed)
	return nil
}

func TestServeCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	listener := &cancelListener{cancel: cancel, closed: make(chan struct{})}
	done := make(chan error, 1)
	go func() { done <- serve(ctx, &http.Server{}, listener, slog.New(slog.DiscardHandler)) }()
	select {
	case err := <-done:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(shutdownTimeout + time.Second):
		t.Fatal("server did not stop after cancellation")
	}
}
