package main

import (
	"log"
	"net"
)

func handleConnection(conn net.Conn) {
	defer conn.Close()
	log.Println("New connection")
	_, err := conn.Write([]byte("OK\n"))
	if err != nil {
		log.Println("write error:", err)
		return
	}
}

func Server() {
	listener, err := net.Listen("tcp", ":8080")
	if err != nil {
		log.Fatal("listen error:", err)
	}
	defer listener.Close()
	log.Println("Server started")
	for {
		conn, err := listener.Accept()
		if err != nil {
			log.Println("accept error:", err)
			continue
		}

		go handleConnection(conn)
	}
}

func main() {
	Server()
}
