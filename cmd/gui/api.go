package main

import (
	"bufio"
	"fmt"
	"net"
	"project/TAP/internal/protocol"
	"strings"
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
		factoryChoice(scanner.Text())
		// if scanner.Text() == protocol.OkConnect {
		// 	fyne.Do(func() {
		// 		win.SetContent(components())
		// 	})
		// }
	}
}

// envoie une commande au serveur, utiliser par les boutons

func send(cmd string) {
	fmt.Fprintln(conn, cmd)
}

func factoryChoice(resp string) {
	switch {
	case resp == protocol.OkConnect:
		load_page()
	case strings.Split(resp, " ")[0] == "CHAT":
		channel := strings.Split(resp, " ")[1]
		from := strings.Split(resp, " ")[2]
		msg := strings.Split(resp, " ")[3]
		SaveAndShowMessage(channel, msg, from)
	}
}
