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

	buf := make([]byte, 16)

	// Read exactly 16 bytes from the connection
	_, err := io.ReadFull(conn, buf)
	if err != nil {
		log.Printf("Failed to read uint64: %v", err)
		return
	}

	// Decode the bytes into a uint64 (BigEndian)
	data := make([]uint64, 2)
	for i:= 0; i < len(data); i++ {
	 	data[i] = binary.BigEndian.Uint64(buf[i * 8 : (i + 1) * 8])
	}

	fmt.Printf("Received address: 0x%x\n", data[0])
	fmt.Printf("Received uint64: %064b\n", data[1])
}

