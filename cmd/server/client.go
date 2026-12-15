package main

import (
	"fmt"  // permet d'afficher du texte
	"net"  // permet de gerer le reseau
	"sync" // permetde gerer les thread
)

/*fichier contenanat l'annuaire des joueurs proteger par
des mutex */

var clients = make(map[net.Conn]string)
var mu sync.Mutex

// ajout securiseejoueur dans le dict 'var clients'
func addClient(conn net.Conn, name string) bool{
	mu.Lock()
	defer mu.Unlock()
	// Enrgitre dans le dict la conn du player
	for _, playerName := range clients {
		//si playerName est deja dans la liste return false
		if playerName == clients[conn]{
			return false
		}
		clients[conn] = playerName
		}
	return true
}

// securitee pour le cas si de joueur ce deconnecte simultanement
func removeClient(conn net.Conn) {

	mu.Lock()
	delete(clients, conn)
	mu.Unlock()

}

// envoi message pour tous le monde
func broadcast(msg string) {
	mu.Lock()
	for player := range clients {
		fmt.Fprintln(player, msg)
	}
	mu.Unlock()
}
