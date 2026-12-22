package main

import (
 	"project/TAP/internal/protocol"
	"net"
	"fmt"
 	"bufio"
	"fyne.io/fyne/v2"
)

var conn net.Conn

func connectServer(addr string) error {
	var err error
	conn, err = net.Dial("tcp", addr)
	return err
}

// lira en go routine les reponse du serveur
// si le protocol de connection a reussi on passe a la page suivante

func readLoop() {
	scanner := bufio.NewScanner(conn)
	for scanner.Scan() {
		fmt.Println("reçu:", scanner.Text())
		if scanner.Text() == protocol.OkConnect{
			fyne.Do(func() {
				win.SetContent(components())
			})
		}
	}
}

// envoie une commande au serveur, utiliser par les boutons

func send(cmd string) {
    fmt.Fprintln(conn, cmd)
}