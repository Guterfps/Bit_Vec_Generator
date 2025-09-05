package main

import (
	"encoding/binary"
	"fmt"
	"io"
	"log"
	"net"
)

func main() {
	ln, err := net.Listen("tcp", ":8000")
	if err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
	defer ln.Close()
	fmt.Println("Server listening on :8000")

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

	buf := make([]byte, 12) // 8 bytes for address + 4 bytes for value

	// Read exactly 12 bytes from the connection
	_, err := io.ReadFull(conn, buf)
	if err != nil {
		log.Printf("Failed to read message: %v", err)
		return
	}

	// Decode 64-bit address (first 8 bytes)
	address := binary.BigEndian.Uint64(buf[0:8])

	// Decode 32-bit value (next 4 bytes)
	value := binary.BigEndian.Uint32(buf[8:12])

	fmt.Printf("Received address: 0x%x\n", address)
	fmt.Printf("Received uint32:  %032b\n", value)
}
