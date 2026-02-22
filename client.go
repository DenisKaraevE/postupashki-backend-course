package main

import (
	"bufio"
	"log"
	"net"
)

func Client() {
	conn, err := net.Dial("tcp", "localhost:8080")
	if err != nil {
		log.Fatal("connection error", err)
	}
	defer conn.Close()

	reader := bufio.NewReader(conn)
	response, err := reader.ReadString('\n')
	if err != nil {
		log.Fatal("read error:", err)
	}

	if response != "OK\n" {
		log.Fatal("unexpected response", response)
	}
}

func main() {
	Client()
}
