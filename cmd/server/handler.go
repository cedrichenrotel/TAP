package main

import (
	"bufio"                         // permet de lire du texte
	"fmt"                           // permet d'afficher du texte
	"log"                           // permet gerer les erreurs
	"net"                           // permet de gerer le reseau
	"project/TAP/internal/protocol" // import dossier protocol
	"strings"                       // permet manipuler des srings
)

/* Fonction permet d'ecouter ce que tape le
client une fois connecter au port et de lui
repondre.
*/

func handleClient(conn net.Conn) {

	defer conn.Close()

	addClient(conn, )

	// Supprime la conn une fois fonction terminer
	defer removeClient(conn)

	// RemoteAddr: donne adresse du joueur
	playerAddr := conn.RemoteAddr()
	fmt.Println("New player:", playerAddr)

	// Envois un message de validation si conneceter
	fmt.Fprintln(conn, protocol.OkHello)

	// Ecoute ce player tape
	scanner := bufio.NewScanner(conn)

	/* Scan() : il attend qu'une ligne complète arrive
	(jusqu'au \n), la range de côté, puis renvoie true,
	et scanner.Text() te la donne. Il renvoie false dans deux cas :
		- le joueur s'est déconnecté normalement (Ctrl+C dans nc),
		et scanner.Err() vaut alors nil, donc rien ne s'affiche.
		- il y a eu un vrai problème (connexion coupée brutalement,
		ligne trop longue), et scanner.Err() contient alors l'erreur,
		que tu journalises.
	C'est le facteur qui s'arrête soit parce qu'il n'y a plus de courrier,
	soit parce que la boîte est cassée, et Err() te dit laquelle des deux.*/
	for scanner.Scan() {
		fmt.Println(scanner.Text())

		// Initial l'entree utilisateur dans une var
		words := strings.Fields(scanner.Text())

		if len(words) == 0 {
			continue
		}
		switch strings.ToUpper(words[0]) {
		case "LOOK":
			fmt.Fprintln(conn, protocol.Ok)
		case "CHAT":
			if len(words) < 3 {
				fmt.Fprintln(conn, protocol.ErrInsufficientCountWord)
				continue
			}
			if strings.ToUpper(words[1]) != "GLOBAL" {
				fmt.Fprintln(conn, protocol.ErrUnknownChannel)
				continue
			}
			fmt.Fprintln(conn, protocol.Ok)
			text := strings.Join(words[2:], " ")
			msg := fmt.Sprintf("EVT GLOBAL CHAT %s %s", playerAddr.String(), text)
			broadcast(msg)
		case "QUIT":
			fmt.Fprintln(conn, protocol.OkQuit)
			return
		default:
			fmt.Fprintln(conn, protocol.ErrUnknownCommand)
		}
	}

	err := scanner.Err()
	if err != nil {
		log.Println("read error", playerAddr.String(), err)
	}
}
