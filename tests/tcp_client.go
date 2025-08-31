package main

import (
	"encoding/binary"
	"fmt"
	"io"
	"log"
	"net"
)

func main() {
	ln, err := net.Listen("tcp", ":9000")
	if err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
	defer ln.Close()
	fmt.Println("Server listening on :9000")

	for {
		conn, err := ln.Accept()
		if err != nil {
			log.Printf("Connection error: %v", err)
			continue
		}
		go handleConnection(conn)
	}
}

func handleConnection(conn net.Conn) {
	defer conn.Close()

	buf := make([]byte, 8)

	// Read exactly 8 bytes from the connection
	_, err := io.ReadFull(conn, buf)
	if err != nil {
		log.Printf("Failed to read uint64: %v", err)
		return
	}

	// Decode the bytes into a uint64 (BigEndian)
	value := binary.BigEndian.Uint64(buf)

	fmt.Printf("Received uint64: %064\n", value)
}

