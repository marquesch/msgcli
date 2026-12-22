package socket

import (
	"context"
	"net"
	"testing"
)

type mockListener struct {
	connections chan net.Conn
	closed      chan struct{}
}

func (l *mockListener) Accept() (net.Conn, error) {
	select {
	case <-l.closed:
		return mockNetConn{}, net.ErrClosed
	case conn := <-l.connections:
		return conn, nil
	}
}

func (l *mockListener) Close() error {
	close(l.closed)
	return nil
}
func (l *mockListener) Addr() net.Addr { return mockAdrr{filePath: "/tmp/test"} }

func newMockListener(connAmount int) *mockListener {
	chann := make(chan net.Conn, connAmount)
	for range connAmount {
		chann <- newMockConn("/tmp/test")
	}
	return &mockListener{connections: chann, closed: make(chan struct{})}
}

func newMockedServer(listener net.Listener) *UnixServer {
	return &UnixServer{listener: listener, concurrency: 1}
}

func TestServerServe(t *testing.T) {
	l := newMockListener(1)
	s := newMockedServer(l)
	c := s.Serve(context.Background())

	_, ok := <-c
	if !ok {
		t.Error("expected to successfully get connection")
	}

	close(l.closed)
}

func TestServerServeClosedListener(t *testing.T) {
	l := newMockListener(0)
	s := newMockedServer(l)
	c := s.Serve(context.Background())
	close(l.closed)

	_, ok := <-c
	if ok {
		t.Error("expected closed channel")
	}
}

func TestServerServeCancelledContext(t *testing.T) {
	l := newMockListener(0)
	s := newMockedServer(l)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	c := s.Serve(ctx)

	_, ok := <-c
	if ok {
		t.Error("expected closed channel")
	}
}

func TestServerServeCancelContextWhileServing(t *testing.T) {
	l := newMockListener(0)
	s := newMockedServer(l)
	ctx, cancel := context.WithCancel(context.Background())

	c := s.Serve(ctx)
	cancel()

	_, ok := <-c
	if ok {
		t.Error("expected closed channel")
	}
}
