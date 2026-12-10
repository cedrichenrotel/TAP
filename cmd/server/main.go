package main

// import natif de go
import (
	"bufio"
	"ftm"
	"log"
	"net"
)

func main() {
	listener, err := net.Listen("tcp", ":4242")
	if err != nil{
		log.Fatal(err)
	}
	defer listener.Close()
}