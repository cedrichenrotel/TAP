package main

import (
	"bufio"   // permet de lire du texte
	"fmt"     // permet d'afficher du texte
	"net"     // permet de gerer le reseau
	"strings" // permet manipuler des srings
	"log" // permet gerer les erreurs
)

/* Fonction permet d'ecouter ce que tape le
client une fois connecter au port et de lui
repondre.
*/

func handleClient(conn net.Conn) {

	defer conn.Close()

	addClient(conn)

	// Supprime la conn une fois fonction terminer
	defer removeClient(conn)

	// RemoteAddr: donne adresse du joueur
	playerAddr := conn.RemoteAddr()
	fmt.Println("New player:", playerAddr)

	// Envois un message de validation si conneceter
	fmt.Fprintln(conn, "OK hello proto=1")

	// Ecoute ce player tape
	scanner := bufio.NewScanner(conn)

	for scanner.Scan() {
		// Affiche ce que l'utilisateur a taper
		fmt.Println(scanner.Text())

		// Initial l'entree utilisateur dans une var
		words := strings.Fields(scanner.Text())

		if len(words) == 0 {
			continue
		}
		switch words[0] {
		case "LOOK":
			fmt.Fprintln(conn, "OK look.")
		case "CHAT":
			if len(words) < 3 {
				fmt.Fprintln(conn, "[ERROR]Insufficient word count: len(words) >= 3.")
				continue
			}
			if words[1] != "GLOBAL" {
				fmt.Fprintln(conn, "[ERROR]Unknown channel.")
				continue
			}
			fmt.Fprintln(conn, "OK chat.")
			text:= strings.Join(words[2:], " ")
			msg := fmt.Sprintf("EVT GLOBAL CHAT %s %s", playerAddr.String(), text)
			broadcast(msg)
		case "QUIT":
			fmt.Fprintln(conn, "OK bye.")
			return
		default:
			fmt.Fprintln(conn, "ERR unknown command.")
		}
	}

	err := scanner.Err()
	if err != nil {
		log.Println("read error", playerAddr.String(), err)
	}
}
