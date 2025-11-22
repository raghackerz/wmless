package main

import (
	"log"
	"net"
	"wmouseless/shared"
)

func main() {
	conn, err := net.Dial("tcp", "127.0.0.1:"+shared.GetPort())
	if err != nil {
		log.Fatal(err)
		return
	}
	defer conn.Close()
	buffer := make([]byte, 1024)
	n, err := conn.Read(buffer)
	if err != nil {
		log.Fatal(err)
	}
	if string(buffer[:n]) != "OK" {
		log.Fatal("Unexpected response from server: ", string(buffer[:n]))
	}
}
