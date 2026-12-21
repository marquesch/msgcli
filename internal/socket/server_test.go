package socket

import (
	"errors"
	"net"
)

type mockListener struct {
	accepts  int
	accepted int
}

func (l mockListener) Accept() (net.Conn, error) {
	for l.accepted < l.accepts {
		l.accepted++
		return *newMockConn("/tmp/test"), nil
	}
	return *newMockConn("/tmp/test"), errors.New("error accepting connection")
}

func (l mockListener) Close() error   { return nil }
func (l mockListener) Addr() net.Addr { return mockAdrr{filePath: "/tmp/test"} }

func newMockListener(accepts int) mockListener {
	return mockListener{accepts: accepts, accepted: 0}
}

func newMockedServer(accepts int) *Server {
	return &Server{listener: newMockListener(accepts)}
}
