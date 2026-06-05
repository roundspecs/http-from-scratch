package main

import (
	"fmt"
	"io"
	"log"
	"net"
	"strings"
)

func main() {
	l, err := net.Listen("tcp", ":12345")
	if err != nil {
		log.Fatal("listen error:", err)
	}

	conn, err := l.Accept()
	if err != nil {
		log.Fatal("conn error:", err)
	} else {
		fmt.Println("Connection accepted")
	}
	defer func() {
		conn.Close()
		fmt.Println("Connection closed")
	}()

	for line := range getLineChannel(conn) {
		fmt.Printf("line: %v\n", line)
	}

}

func getLineChannel(f io.Reader) <-chan string {
	ch := make(chan string)
	go func() {
		defer close(ch)
		buf := make([]byte, 8)
		str := ""
		for {
			n, err := f.Read(buf)
			if err == io.EOF {
				if len(str) > 0 {
					ch <- str
				}
				break
			}
			str += string(buf[:n])
			for {
				i := strings.Index(str, "\n")
				if i == -1 {
					break
				}
				ch <- str[:i]
				str = str[i+1:]
			}
		}
	}()
	return ch
}
