package main

import (
	"fmt"
	"http-from-scratch/internals/request"
	"log"
	"net"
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

	r, err := request.FromReader(conn)
	if err != nil {
		log.Fatal("request error:", err)
	}

	fmt.Printf("r.RequestLine: %v\n", r.RequestLine)
}
