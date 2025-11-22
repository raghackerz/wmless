package main

import (
	"log"
	"net"
	"wmouseless/shared"
)

func ListenForConnection() {
	listener, err := net.Listen("tcp", "127.0.0.1:"+shared.GetPort())
	if err != nil {
		log.Fatalf("Failed to create socket: %v", err)
	}
	log.Println("Daemon started and listening for commands")
	for {
		conn, err := listener.Accept()
		if err != nil {
			log.Printf("Error accepting connection: %v", err)
			continue
		}
		log.Println("Command received")
		switchMode(GridMode)
		response := "OK"
		_, err = conn.Write([]byte(response))
		if err != nil {
			log.Printf("Error sending response to client: %v", err)
		}
		conn.Close()
	}
}
