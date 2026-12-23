package main

import (
	"fmt"     // permet d'afficher du texte
	"log"     // permet gerer les erreurs
	"net"     // permet de gerer le reseau
	"strings" // permet manipuler des srings
	"sync"    // permetde gerer les thread
	"time"    // permet de gerer le temp
)

// structure permet de localiser chaque joueur dans le monde
type Player struct {
	Name string
	Room string
}

var clients = make(map[net.Conn]Player)
var mu sync.Mutex

// ajout securiseejoueur dans le dict 'var clients'
func addClient(conn net.Conn, name string) bool {
	mu.Lock()
	defer mu.Unlock()
	// Enrgitre dans le dict la conn du player
	for _, player := range clients {

		//si playerName est deja dans la liste return false
		if strings.ToLower(player.Name) == strings.ToLower(name) {
			return false
		}
	}
	clients[conn] = Player{Name: name, Room: "start"}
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
			log.Println("write error", clients[player].Name, err)
		}
	}
	mu.Unlock()
}
