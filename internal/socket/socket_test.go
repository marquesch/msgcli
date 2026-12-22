package socket

import (
	"encoding/binary"
	"errors"
	"io"
	"net"
	"slices"
	"testing"
	"time"
)

type mockAdrr struct {
	filePath string
}

func (a mockAdrr) Network() string { return "unix" }
func (a mockAdrr) String() string  { return a.filePath }

func newMockAddr(filePath string) mockAdrr {
	return mockAdrr{filePath: filePath}
}

type mockNetConn struct {
	addr            net.Addr
	bufferedRead    *[]byte
	lastSentPayload *[]byte
	readErr         error
}

func (c *mockNetConn) appendLenHeader(length int) {
	var header [4]byte
	binary.BigEndian.PutUint32(header[:], uint32(length))
	*c.bufferedRead = header[:]
}

func (c *mockNetConn) appendToBufferedRead(b []byte) {
	var header [4]byte
	binary.BigEndian.PutUint32(header[:], uint32(len(b)))
	*c.bufferedRead = slices.Concat(header[:], b, *c.bufferedRead)
}
func (c mockNetConn) Read(b []byte) (int, error) {
	if c.readErr != nil {
		return 0, c.readErr
	}

	n := copy(b, *c.bufferedRead)
	*c.bufferedRead = (*c.bufferedRead)[n:]
	return n, nil
}
func (c mockNetConn) Write(b []byte) (int, error) {
	*c.lastSentPayload = b
	return 1, nil
}
func (c mockNetConn) Close() error                       { return nil }
func (c mockNetConn) LocalAddr() net.Addr                { return c.addr }
func (c mockNetConn) RemoteAddr() net.Addr               { return c.addr }
func (c mockNetConn) SetDeadline(t time.Time) error      { return nil }
func (c mockNetConn) SetReadDeadline(t time.Time) error  { return nil }
func (c mockNetConn) SetWriteDeadline(t time.Time) error { return nil }

func newMockConn(filePath string) *mockNetConn {
	return &mockNetConn{addr: newMockAddr(filePath), bufferedRead: new([]byte), lastSentPayload: new([]byte)}
}

func mockedConn() *mockNetConn {
	return newMockConn("/tmp/test")
}

func TestConnectionReceive(t *testing.T) {
	payload := []byte("payload")
	conn := mockedConn()
	conn.appendToBufferedRead(payload)

	c := newUnixConnection(conn)
	b, _ := c.Receive()
	if !slices.Equal(b, payload) {
		t.Errorf("expected 'payload', got '%s'", string(b))
	}
}

func TestConnectionReceiveLargePayload(t *testing.T) {
	conn := mockedConn()
	conn.appendLenHeader(maxPayloadSize + 1)

	c := newUnixConnection(conn)
	_, err := c.Receive()

	if err.Error() != "payload too big" {
		t.Errorf("expected error 'payload too big', got %s", err.Error())
	}
}

func TestConnectionReceiveEOF(t *testing.T) {
	conn := mockedConn()
	conn.readErr = io.EOF

	c := newUnixConnection(conn)
	_, err := c.Receive()

	if !errors.Is(err, io.EOF) {
		t.Errorf("Expected EOF, got %s", err.Error())
	}
}

func TestConnectionSend(t *testing.T) {
	conn := mockedConn()
	payload := []byte("payload")

	c := newUnixConnection(conn)
	_ = c.Send(payload)

	if !slices.Equal(*conn.lastSentPayload, payload) {
		t.Errorf("expected connection to have written 'payload', got %s", string(*conn.lastSentPayload))
	}
}
