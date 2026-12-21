package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/marquesch/msgcli/internal/socket"
)

func getStdin() string {
	buf := bufio.NewReader(os.Stdin)

	s, err := buf.ReadString('\n')
	if err != nil {
		panic(err)
	}

	return s
}

func main() {
	filePath := "/tmp/msgd"
	conn, err := socket.Connect(filePath)
	if err != nil {
		panic(err)
	}
	defer conn.Close()

	input := strings.TrimSpace(getStdin())
	fmt.Printf("%s ->\n", input)
	err = conn.Send([]byte(input))
	if err != nil {
		panic(err)
	}

	b, err := conn.Receive()
	if err != nil {
		panic(err)
	}
	fmt.Printf("%s <-\n", string(b))
}
