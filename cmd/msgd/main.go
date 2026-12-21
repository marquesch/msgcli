package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"strings"
	"syscall"

	"github.com/marquesch/msgcli/internal/socket"
)

func main() {
	server, err := socket.NewServer("/tmp/msgd", 5)
	if err != nil {
		panic(err)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	chann := server.Serve(ctx)

	done := false

	for !done {
		select {
		case conn := <-chann:
			defer conn.Close()
			payload, err := conn.Receive()
			if err != nil {
				panic(err)
			}
			fmt.Printf("%s <-\n", strings.TrimSpace(string(payload)))
			ackMsg := []byte("ack")
			fmt.Printf("%s ->\n", ackMsg)

			conn.Send([]byte(ackMsg))
		case <-ctx.Done():
			done = true
		}
	}
}
