package socket

import (
	"context"
	"errors"
	"fmt"
	"net"
)

type Server interface {
	Serve(context.Context) chan Connection
}

type UnixServer struct {
	listener    net.Listener
	concurrency int
}

func NewServer(filePath string, concurrency int) (Server, error) {
	l, err := net.Listen("unix", filePath)
	if err != nil {
		return nil, fmt.Errorf("error creating server: %w", err)
	}

	return &UnixServer{listener: l, concurrency: concurrency}, nil
}

func (s *UnixServer) Serve(ctx context.Context) chan Connection {
	chann := make(chan Connection, s.concurrency)
	stop := context.AfterFunc(ctx, func() { fmt.Println("cancelled"); _ = s.listener.Close() })

	go func() {
		defer stop()
		for {
			conn, err := s.listener.Accept()
			if err != nil {
				if errors.Is(err, net.ErrClosed) {
					break
				}
				fmt.Printf("got error while accepting: %s", err.Error())
			}
			chann <- newUnixConnection(conn)
		}
		close(chann)
	}()

	return chann
}
