package socket

import (
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"net"
)

const maxPayloadSize = 10 * 1024 * 1024

type Connection struct {
	conn net.Conn
}

func newConnection(conn net.Conn) *Connection {
	return &Connection{conn: conn}
}

func (c *Connection) Close() error {
	return c.conn.Close()
}

func (c *Connection) Send(payload []byte) error {
	var header [4]byte
	binary.BigEndian.PutUint32(header[:], uint32(len(payload)))

	buf := net.Buffers{header[:], payload}

	_, err := buf.WriteTo(c.conn)
	if err != nil {
		return fmt.Errorf("failed to write to connection: %w", err)
	}
	return nil
}

func (c *Connection) Receive() ([]byte, error) {
	var header [4]byte
	if _, err := io.ReadFull(c.conn, header[:]); err != nil {
		if errors.Is(err, io.EOF) {
			return nil, err
		}
		return nil, fmt.Errorf("failed to read payload size: %w", err)
	}

	length := binary.BigEndian.Uint32(header[:])
	if length > maxPayloadSize {
		return nil, errors.New("payload too big")
	}

	b := make([]byte, length)
	if _, err := io.ReadFull(c.conn, b); err != nil {
		if errors.Is(err, io.EOF) {
			return nil, err
		}
		return nil, fmt.Errorf("failed to read payload : %w", err)
	}

	return b, nil
}
