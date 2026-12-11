/*
	Ce fichier est le serveur du jeu, il a pour but:
		- Ouvrir la connection sur le port 4242 de l'ordinateur
		- Attendre que des joueurs ce connecte
		- Ecoute ce que chaque joueur tape (ex: LOOK)
		- Repondre à chaque joueur (ex: OK, ERROR)
*/

package main

// import bibliotheque natif de go
import (
	"bufio"   // permet de lire du texte
	"fmt"     // permet d'afficher du texte
	"log"     // permet gerer les erreurs
	"net"     // permet de gerer le reseau
	"strings" // permet manipuler des srings
)

func main() {

	listener, err := net.Listen("tcp", ":4242")
	if err != nil {
		log.Fatal(err)
	}
	defer listener.Close()
	fmt.Println("port:", listener.Addr())
	for {
		conn, err := listener.Accept()
		if err != nil {
			log.Println(err)
			continue
		}
		go handleClient(conn)
	}
}

/* Fonction permet d'ecouter ce que tape le
client une fois connecter au port et de lui
repondre.
*/

func handleClient(conn net.Conn) {

	defer conn.Close()

	// RemoteAddr: donne adresse du joueur
	fmt.Println("New player:", conn.RemoteAddr())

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
			fmt.Fprintln(conn, "OK look")
		case "QUIT":
			fmt.Fprintln(conn, "OK bye") 
			return
		default:
			fmt.Fprintln(conn, "ERR unknown command")
		}
	}

}
