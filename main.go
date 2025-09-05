// main.go
package main

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"encoding/binary"
	"strconv"
	"bytes"
)

type Field struct {
	Name   string    `json:"name"`
	Offset uint      `json:"offset"`
	Size   uint      `json:"size"`
	Value  uint64    `json:"value"`
}

type Msg struct {
	Dest string        `json:"dest"`
	RegAddress string  `json:"reg_address"`
	VecSize uint       `json:"vec_size"`
	Fields []Field     `json:"fields"`
}

func main() {
	fs := http.FileServer(http.Dir("./front"))
	http.Handle("/", fs)

	http.HandleFunc("/submit", handleFormSubmit)

	port := "3000"
	fmt.Println("Server running at http://localhost:" + port)
	err := http.ListenAndServe(":"+port, nil)
	if err != nil {
		log.Fatal(err)
	}
}

func handleFormSubmit(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Invalid method", http.StatusMethodNotAllowed)
		return
	}

	var msg Msg
	err := json.NewDecoder(r.Body).Decode(&msg)
	if err != nil {
		log.Println("error: ", err)
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}
	defer r.Body.Close()

	fields := msg.Fields

	// logging
	log.Println("Received fields:")
	for _, f := range fields {
		log.Printf("Name: %s | Offset: %d | Size: %d | Value: %d\n", f.Name, f.Offset, f.Size, f.Value)
	}

	bit_vec := uint64(0)

	for _, field := range fields {
		bit_vec = SetBits(bit_vec, field.Value, field.Offset, field.Size)
	}

	reg_address, err := strconv.ParseUint(msg.RegAddress, 0, 64)
	if err != nil {
		log.Printf("Error:", err)
	}

	log.Printf("Reg address: Hex - %s, Decimal - %d", msg.RegAddress, reg_address)
	log.Printf("bit vec: %064b\n", bit_vec)

	// dataBytes, err := json.Marshal(bit_vec)
	// if err != nil {
	// 	http.Error(w, "Failed to encode data", http.StatusInternalServerError)
	// 	return
	// }

	// Send over TCP
	conn, err := net.Dial("tcp", msg.Dest)
	if err != nil {
		log.Println("TCP error:", err)
		http.Error(w, "Failed to connect to TCP server", http.StatusInternalServerError)
		return
	}
	defer conn.Close()

	dataBytes := new(bytes.Buffer)

	binary.Write(dataBytes, binary.BigEndian, reg_address)

	log.Printf("Bit vec size: %d", msg.VecSize)
	
	switch msg.VecSize {
		case 32:
			binary.Write(dataBytes, binary.BigEndian, uint32(bit_vec))
		case 64:
			binary.Write(dataBytes, binary.BigEndian, bit_vec)
		default:
			log.Println("bit vector size not supported")
	}

	_, err = conn.Write(dataBytes.Bytes())
	if err != nil {
		log.Println("Write error:", err)
		http.Error(w, "Failed to send data via TCP", http.StatusInternalServerError)
		return
	}

	io.WriteString(w, "Data sent via TCP to: " + msg.Dest)
}

func SetBits(bits uint64, value uint64, offset uint, bit_length uint) uint64 {
	mask := ((uint64(1) << bit_length) - 1) << offset

	bits &^= mask
	value = (value << offset) & mask

	return bits | value
}
