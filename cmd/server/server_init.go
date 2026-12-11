package main

import (
	"bufio"   // permet de lire du texte
	"fmt"     // permet d'afficher du texte
	"net"     // permet de gerer le reseau
	"strings" // permet manipuler des srings
	"sync"	// permetde gerer les thread
)

// Variable globale:
// Permet de stocker toute les conn
var clients = make(map[net.Conn]bool)
// verrou qui protege les goroutine(mutex)
var mu sync.Mutex

/* Fonction permet d'ecouter ce que tape le
client une fois connecter au port et de lui
repondre.
*/

func handleClient(conn net.Conn) {
	
	defer conn.Close()
	
	mu.Lock()
	// Enrgitre dans le dict la conn du player
	clients[conn] = true
	mu.Unlock()
	
	// Supprime la conn une fois fonction terminer
	defer delete(clients, conn)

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

func rmoveClient(conn net.Conn){
	
}