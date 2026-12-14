package main

import (
	"net"  // permet de gerer le reseau
	"sync" // permetde gerer les thread
	"fmt"     // permet d'afficher du texte
)

// Variable globale:
// Permet de stocker toute les conn
var clients = make(map[net.Conn]bool)
// verrou qui protege les goroutine(mutex)
var mu sync.Mutex

// ajout securiseejoueur dans le dict 'var clients'
func addClient(conn net.Conn) {
	mu.Lock()
	// Enrgitre dans le dict la conn du player
	clients[conn] = true
	mu.Unlock()
}

// securitee pour le cas si de joueur ce deconnecte simultanement
func removeClient(conn net.Conn) {

	mu.Lock()
	delete(clients, conn)
	mu.Unlock()

}

func broadcast(msg string) {
	mu.Lock()
	for player := range clients{
		fmt.Fprintln(player, msg)
	}
	mu.Unlock()
}
