/*
	Ce fichier est le serveur du jeu, il a pour but:
		- Ouvrir la connection sur le port 4242 de l'ordinateur
		- Attendre que des joueurs ce connecte
		- Ecoute ce que chaque joueur tape (ex: LOOK)
		- Repondre à chaque joueur (ex: OK, ERROR)
*/

package main

// import natif de go
import (
	//"bufio"
	"fmt"
	"log"
	"net"
)

func main() {
	listener, err := net.Listen("tcp", ":4242")
	if err != nil{
		log.Fatal(err)
	}
	defer listener.Close()
	fmt.Println("port:", listener.Addr())
}