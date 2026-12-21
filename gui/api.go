package main

// import (
// 	"log"
// 	"net"
// 	"fmt"
// 	"bufio"
// )

// func server_request(login string) bool {
// 	// fmt.Println("lets go")
// 	conn, err := net.Dial("tcp", "localhost:4242")
// 	if err != nil {
// 		log.Fatal(err)
// 		return false
// 	}
// 	defer conn.Close()
// 	// fmt.Println(conn)

// 	go func() {
// 		for cmd := range make(chan string, 16) {
// 			fmt.Fprintf(conn, "%s\n", cmd)
// 		}
// 	}()

// 	go func() {
// 		sc := bufio.NewScanner(conn)
// 		for sc.Scan() {
// 			fmt.Println("reçu:", sc.Text())
// 		}
// 		// log.Println("connexion fermée")
// 	}()

// 	fmt.Fprintf(conn, "cmd1\n")
// 	// check avec le serveur si c'est ok
// 	return true
// }