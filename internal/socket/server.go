package socket

import (
	"context"
	"errors"
	"fmt"
	"net"
)

type Server struct {
	listener    net.Listener
	concurrency int
}

func (s *Server) Serve(ctx context.Context) chan *Connection {
	chann := make(chan *Connection, s.concurrency)
	stop := context.AfterFunc(ctx, func() { _ = s.listener.Close() })

	go func() error {
		defer stop()
		for {
			conn, err := s.listener.Accept()
			if err != nil {
				if errors.Is(err, net.ErrClosed) && ctx.Err() != nil {
					break
				}
				return fmt.Errorf("error serving: %w", err)
			}
			chann <- newConnection(conn)
		}
		return nil
	}()

	return chann
}

func NewServer(filePath string, concurrency int) (*Server, error) {
	l, err := net.Listen("unix", filePath)
	if err != nil {
		return nil, fmt.Errorf("error creating server: %w", err)
	}

	return &Server{listener: l, concurrency: concurrency}, nil
}
