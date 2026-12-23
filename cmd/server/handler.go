package main

import (
	"bufio"                         // permet de lire du texte
	"fmt"                           // permet d'afficher du texte
	"log"                           // permet gerer les erreurs
	"net"                           // permet de gerer le reseau
	"project/TAP/internal/protocol" // import dossier protocol
	"strings"                       // permet manipuler des srings
	"unicode/utf8"                  // permet de gerer les octets
)

// LookRespond stockera les reponses que le joueur recevra quand il tapera LOOK
type LookResponse struct {
	Room    LookRoom `json:"room"`
	Players []string `json:"players"`
	Items   []string `json:"items"`
	NPCs    []string `json:"npcs"`
}

// LookRoom est la fiche de la salle envoyée au joueur.
type LookRoom struct {
	ID          string            `json:"id"`
	Name        string            `json:"name"`
	Description string            `json:"description"`
	Exits       map[string]string `json:"exits"`
}

var notArgcommands = map[string]bool{
	"LOOK":      true,
	"QUIT":      true,
	"WHO":       true,
	"INVENTORY": true,
	"STATUS":    true,
	"QUESTS":    true,
}

/*
Fonction permet d'ecouter ce que tape le
client une fois connecter au port et de lui
repondre.
*/
func handleClient(conn net.Conn) {

	defer conn.Close()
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
	name := ""
	for scanner.Scan() {
		fmt.Println(scanner.Text())

		// Initial l'entree utilisateur dans une var
		words := strings.Fields(scanner.Text())
		// convertis le premier mot en maj.

		if len(words) == 0 {
			continue
		}

		cmd := strings.ToUpper(words[0])
		// bloc le chat si joueur n'est pas connecter
		if name == "" && cmd != "CONNECT" && cmd != "QUIT" {
			fmt.Fprintln(conn, protocol.ErrNotConnected)
			continue
		}
		//securise les commande qui na pas besoins d'argument
		if notArgcommands[cmd] == true && len(words) > 1 {
			fmt.Fprintln(conn, protocol.ErrInvalidCommand)
			continue
		}
		switch cmd {
		case "CONNECT":
			name = handleConnect(conn, words, name)
		case "LOOK":
			handleLook(conn)
		case "CHAT":
			handleChat(conn, words, name)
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

/* fonction permet de connecter des player sans erreur */
func handleConnect(conn net.Conn, words []string, name string) string {

	if name != "" {
		// si deja connecter, on refuse un 2eme CONNECT
		fmt.Fprintln(conn, protocol.ErrAlreadyConnected)
		return name
	}
	if len(words) != 2 {
		fmt.Fprintln(conn, protocol.ErrInsufficientCountWord)
		return name
	}

	// RuneCountInString permet de comter  le bon nombre caractere
	nameLen := utf8.RuneCountInString(words[1])
	if nameLen < 3 || nameLen > 15 {
		fmt.Fprintln(conn, protocol.ErrNameInvalid)
		return name
	}
	if addClient(conn, words[1]) {
		name = words[1]
		fmt.Fprintln(conn, protocol.OkConnect)
	} else {
		fmt.Fprintln(conn, protocol.ErrNameInUse)
		return name
	}
	return name
}

/* fonction qui permet d afficher les discutionsgeneral */
func handleChat(conn net.Conn, words []string, name string) {
	if len(words) < 3 {
		fmt.Fprintln(conn, protocol.ErrInsufficientCountWord)
		return
	}
	if strings.ToUpper(words[1]) != "GLOBAL" {
		fmt.Fprintln(conn, protocol.ErrUnknownChannel)
		return
	}
	fmt.Fprintln(conn, protocol.Ok)
	text := strings.Join(words[2:], " ")
	msg := fmt.Sprintf("EVT GLOBAL CHAT %s %s", name, text)
	broadcast(msg)
}

func handleLook(conn net.Conn) {
	mu.Lock()
	defer mu.Unlock()

	// Slice de string pour stocker les noms des players qui sont dans la meme salle
	players := []string{}
	// Recupere la salle ou est le joueur dans la struct clients
	room := clients[conn].Room
	// Localise la salle ou est le joueur dans le monde
	roomInfo := gameWorld.Locations[room]

	for _, player := range clients {

		if player.Room == room {
			players = append(players, player.Name)
		}
	}
	fmt.Fprintln(conn, roomInfo.Name, players)
}
