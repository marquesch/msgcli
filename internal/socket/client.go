package socket

import (
	"fmt"
	"net"
)

func Connect(filePath string) (Connection, error) {
	conn, err := net.Dial("unix", filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to %s: %w", filePath, err)
	}

	return newUnixConnection(conn), nil
}
