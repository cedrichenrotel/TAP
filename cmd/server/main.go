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
	"fmt"                        // permet d'afficher du texte
	"log"                        // permet gerer les erreurs
	"net"                        // permet de gerer le reseau
	"project/TAP/internal/world" // structure de world
)

var gameWorld world.World 

func main() {
	var err error
	// ajout data .json dans struct world
	gameWorld, err = world.Load("data/world.json")
	if err != nil {
		log.Fatal(err)
	}

	err = world.Validate(gameWorld)
	if err != nil {
		log.Fatal(err)
	}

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
