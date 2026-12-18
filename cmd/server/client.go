package main

import (
	"fmt"     // permet d'afficher du texte
	"log"     // permet gerer les erreurs
	"net"     // permet de gerer le reseau
	"strings" // permet manipuler des srings
	"sync"    // permetde gerer les thread
	"time"    // permet de gerer le temp
)

/*fichier contenanat l'annuaire des joueurs proteger par
des mutex */

var clients = make(map[net.Conn]string)
var mu sync.Mutex

// ajout securiseejoueur dans le dict 'var clients'
func addClient(conn net.Conn, name string) bool {
	mu.Lock()
	defer mu.Unlock()
	// Enrgitre dans le dict la conn du player
	for _, playerName := range clients {

		//si playerName est deja dans la liste return false
		if strings.ToLower(playerName) == strings.ToLower(name) {
			return false
		}
	}
	clients[conn] = name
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
		player.SetWriteDeadline(time.Now().Add(time.Second))
		_, err := fmt.Fprintln(player, msg)
		if err != nil {
			log.Println("write error", clients[player], err)
		}
	}
	mu.Unlock()
}
