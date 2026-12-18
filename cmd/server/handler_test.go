package main

/*
Tests de handler.go.

Principe : chaque test démarre un vrai petit serveur sur un port libre
(127.0.0.1:0), s'y connecte comme le ferait `nc`, envoie des lignes et
vérifie les réponses ligne par ligne.

Lancer les tests :   go test ./cmd/server/
Avec le détail :     go test -v ./cmd/server/
Avec la détection des accès concurrents :   go test -race ./cmd/server/
Un seul test :       go test -v -run TestChatBroadcast ./cmd/server/

LISTE DES TESTS (entrée envoyée -> réponse attendue)

Messages du RFC
  TestRFCMessages           les constantes OK hello / OK connected / OK bye /
                            OK / ERR 201 sont exactement celles du RFC

Connexion (CONNECT)
  TestGreeting              à la connexion -> OK hello proto=1
  TestConnectOK             CONNECT alice -> OK connected
  TestConnectLowercase      connect alice (minuscules) -> OK connected
  TestConnectWrongWordCount CONNECT seul / CONNECT jean pierre -> ERR 407
  TestConnectNameLength     nom de 2 ou 16 caractères -> ERR 202,
                            nom de 3 caractères -> OK connected
  TestConnectNameInUse      2e joueur avec le même nom -> ERR 201
  TestConnectNameInUseCaseInsensitive
                            Alice puis alice -> ERR 201
                            (ÉCHOUE tant que la tâche b n'est pas faite)
  TestConnectNameLengthUnicode
                            "éé" (2 lettres) -> ERR 202,
                            "ééééééééé" (9 lettres, 18 octets) -> OK connected
                            (ÉCHOUE tant que la tâche d n'est pas faite)
  TestConnectTwice          CONNECT alors qu'on est déjà connecté -> ERR 204
  TestNameFreedAfterQuit    après QUIT, un autre joueur peut reprendre le nom

Joueur pas encore identifié
  TestCommandsBeforeConnect LOOK / CHAT / TRUC avant CONNECT -> ERR 203
  TestQuitBeforeConnect     QUIT avant CONNECT -> OK bye + connexion fermée

Lignes et commandes invalides
  TestEmptyLinesIgnored     ligne vide ou que des espaces -> aucune réponse
  TestUnknownCommand        BONJOUR -> ERR 403
  TestNoArgCommandsWithExtraWords
                            LOOK hall / QUIT maintenant -> ERR 409,
                            et la connexion reste ouverte

LOOK et QUIT
  TestLook                  LOOK / look -> OK
  TestQuit                  quit -> OK bye + connexion fermée

CHAT
  TestChatErrors            CHAT / CHAT GLOBAL -> ERR 407,
                            CHAT TRUC salut -> ERR 408
  TestChatWithCommandWords  CHAT LOOK -> ERR 407, CHAT CONNECT bob -> ERR 408,
                            CHAT GLOBAL CONNECT bob -> envoyé comme du texte
                            (le nom ne change pas, QUIT ne déconnecte pas)
  TestChatBroadcast         chat global Salut -> OK, et les 2 joueurs reçoivent
                            EVT GLOBAL CHAT <nom> Salut (casse du message gardée)
  TestChatNotSentToAnonymous un joueur sans CONNECT ne reçoit pas le chat
  TestBroadcastNotBlockedBySlowClient
                            un joueur qui ne lit plus ses messages ne doit pas
                            empêcher un nouveau joueur de se connecter
                            (ÉCHOUE tant que la tâche c n'est pas faite)

Anti-flood
  TestFloodProtection       (EN ATTENTE : tâche e, règle à décider)

Tests EN ATTENTE : ils sont sautés (SKIP) tant que le problème n'est pas
corrigé. Pour les lancer quand même :   TAP_PENDING=1 go test -v ./cmd/server/
*/

import (
	"bufio"
	"fmt"
	"net"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"project/TAP/internal/protocol"
)

// Temps maximum pour attendre une réponse du serveur.
const timeout = 2 * time.Second

// failures garde la liste des tests qui ont échoué, pour le résumé final.
var (
	failures   []string
	failuresMu sync.Mutex
	nbTests    int
)

// explain donne un numéro et un titre au test. S'il échoue, il affiche
// une explication en français (cause probable, où regarder) et l'ajoute
// au résumé affiché à la fin de go test.
func explain(t *testing.T, title string, msg string) {
	t.Helper()
	failuresMu.Lock()
	nbTests++
	failuresMu.Unlock()
	t.Cleanup(func() {
		if t.Failed() {
			t.Log("\n>>> ÉCHEC TEST " + title + "\n    " + msg)
			failuresMu.Lock()
			failures = append(failures, title)
			failuresMu.Unlock()
		}
	})
}

// TestMain lance tous les tests, puis affiche un résumé lisible.
func TestMain(m *testing.M) {
	code := m.Run()
	fmt.Println("\n========== RÉSUMÉ DES TESTS ==========")
	if len(failures) == 0 {
		fmt.Printf("✅ %d tests lancés, aucun échec\n", nbTests)
	} else {
		for _, title := range failures {
			fmt.Println("❌ FAILED TEST " + title)
		}
		fmt.Printf("%d échec(s) sur %d tests lancés\n", len(failures), nbTests)
	}
	fmt.Println("======================================")
	os.Exit(code)
}

// pending met en attente (SKIP) un test dont la correction n'est pas
// encore codée. Pour lancer quand même les tests en attente et voir
// ce qu'il reste à faire :   TAP_PENDING=1 go test -v ./cmd/server/
// Une fois le problème corrigé, supprime l'appel à pending dans le test.
func pending(t *testing.T, reason string) {
	t.Helper()
	if os.Getenv("TAP_PENDING") == "" {
		t.Skip("EN ATTENTE : " + reason)
	}
}

/* ---------------------------------------------------------------
   Outils de test (helpers)
   --------------------------------------------------------------- */

// startServer démarre un serveur de test et renvoie son adresse.
// Il est arrêté automatiquement à la fin du test (t.Cleanup).
func startServer(t *testing.T) string {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0") // port 0 = port libre au hasard
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { listener.Close() })
	go func() {
		for {
			conn, err := listener.Accept()
			if err != nil {
				return // listener fermé : fin du test
			}
			go handleClient(conn)
		}
	}()
	return listener.Addr().String()
}

// testClient représente un joueur de test (comme une fenêtre nc).
type testClient struct {
	t      *testing.T
	conn   net.Conn
	reader *bufio.Reader
}

// dial connecte un joueur et vérifie le message d'accueil.
func dial(t *testing.T, addr string) *testClient {
	t.Helper()
	conn, err := net.Dial("tcp", addr)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { conn.Close() })
	c := &testClient{t: t, conn: conn, reader: bufio.NewReader(conn)}
	c.expect(protocol.OkHello)
	return c
}

// send envoie une ligne au serveur.
func (c *testClient) send(line string) {
	c.t.Helper()
	if _, err := c.conn.Write([]byte(line + "\n")); err != nil {
		c.t.Fatal(err)
	}
}

// expect lit la prochaine ligne du serveur et la compare à want.
func (c *testClient) expect(want string) {
	c.t.Helper()
	c.conn.SetReadDeadline(time.Now().Add(timeout))
	got, err := c.reader.ReadString('\n')
	if err != nil {
		c.t.Fatalf("attendu %q, mais erreur de lecture : %v", want, err)
	}
	got = strings.TrimRight(got, "\n")
	if got != want {
		c.t.Fatalf("attendu %q, reçu %q", want, got)
	}
}

// expectClosed vérifie que le serveur a fermé la connexion.
func (c *testClient) expectClosed() {
	c.t.Helper()
	c.conn.SetReadDeadline(time.Now().Add(timeout))
	line, err := c.reader.ReadString('\n')
	if err == nil {
		c.t.Fatalf("connexion encore ouverte, reçu %q", line)
	}
}

// connect envoie CONNECT <name> et vérifie OK connected.
func (c *testClient) connect(name string) {
	c.t.Helper()
	c.send("CONNECT " + name)
	c.expect(protocol.OkConnect)
}

/* ---------------------------------------------------------------
   Messages imposés par le RFC (ne doivent jamais changer)
   --------------------------------------------------------------- */

func TestRFCMessages(t *testing.T) {
	explain(t, "01 : messages imposés par le RFC", `une constante de protocol.go ne correspond plus au texte exact imposé par le RFC. Regarde quelle constante est indiquée au-dessus et corrige son texte dans internal/protocol/protocol.go (majuscules, espaces, pas de point final).`)
	rfc := map[string]string{
		protocol.OkHello:      "OK hello proto=1",
		protocol.OkConnect:    "OK connected",
		protocol.OkQuit:       "OK bye",
		protocol.Ok:           "OK",
		protocol.ErrNameInUse: "ERR 201 NAME_IN_USE",
	}
	for got, want := range rfc {
		if got != want {
			t.Errorf("constante = %q, le RFC impose %q", got, want)
		}
	}
}

/* ---------------------------------------------------------------
   Connexion et identification (CONNECT)
   --------------------------------------------------------------- */

func TestGreeting(t *testing.T) {
	explain(t, "02 : message d'accueil", `le serveur n'envoie pas "OK hello proto=1" dès la connexion. Vérifie le Fprintln(conn, protocol.OkHello) au début de handleClient.`)
	addr := startServer(t)
	dial(t, addr) // dial vérifie déjà "OK hello proto=1"
}

func TestConnectOK(t *testing.T) {
	explain(t, "03 : CONNECT valide", `un CONNECT valide n'est pas accepté. Regarde handleConnect : une vérification refuse un nom correct, ou addClient renvoie false à tort.`)
	addr := startServer(t)
	c := dial(t, addr)
	c.connect("alice_ok")
}

func TestConnectLowercase(t *testing.T) {
	explain(t, "04 : CONNECT en minuscules", `"connect" en minuscules n'est pas reconnu. La commande doit être passée en majuscules (strings.ToUpper) AVANT le test NOT_CONNECTED et le switch.`)
	addr := startServer(t)
	c := dial(t, addr)
	c.send("connect alice_low")
	c.expect(protocol.OkConnect)
}

func TestConnectWrongWordCount(t *testing.T) {
	explain(t, "05 : CONNECT mauvais nombre de mots", `CONNECT sans nom, ou avec un nom contenant un espace, devrait répondre ERR 407. Vérifie le if len(words) != 2 dans handleConnect.`)
	addr := startServer(t)
	c := dial(t, addr)
	c.send("CONNECT") // pas de nom
	c.expect(protocol.ErrInsufficientCountWord)
	c.send("CONNECT jean pierre") // nom avec un espace
	c.expect(protocol.ErrInsufficientCountWord)
}

func TestConnectNameLength(t *testing.T) {
	explain(t, "06 : longueur du nom (3 à 15)", `la règle de longueur du nom (3 à 15 caractères) n'est pas respectée. Vérifie les bornes < 3 et > 15 dans handleConnect.`)
	addr := startServer(t)
	c := dial(t, addr)
	c.send("CONNECT ab") // 2 caractères : trop court
	c.expect(protocol.ErrNameInvalid)
	c.send("CONNECT abcdefghijklmnop") // 16 caractères : trop long
	c.expect(protocol.ErrNameInvalid)
	c.connect("abc") // 3 caractères : limite basse acceptée
}

func TestConnectNameInUse(t *testing.T) {
	explain(t, "07 : nom déjà pris", `deux joueurs ont pu prendre le même nom. addClient doit parcourir l'annuaire et renvoyer false si le nom existe déjà.`)
	addr := startServer(t)
	a := dial(t, addr)
	b := dial(t, addr)
	a.connect("bob_inuse")
	b.send("CONNECT bob_inuse")
	b.expect(protocol.ErrNameInUse)
}

func TestConnectNameInUseCaseInsensitive(t *testing.T) {
	explain(t, "08 : nom insensible à la casse (alice = Alice)", `TÂCHE b : "Carol" et "carol" sont vus comme deux noms différents. Dans addClient (client.go), la comparaison playerName == name tient compte des majuscules : il faut strings.EqualFold(playerName, name).`)
	addr := startServer(t)
	a := dial(t, addr)
	b := dial(t, addr)
	a.connect("Carol_case")
	b.send("CONNECT carol_case")
	b.expect(protocol.ErrNameInUse)
}

func TestConnectTwice(t *testing.T) {
	explain(t, "09 : double CONNECT", `un joueur déjà connecté a pu refaire CONNECT. Le if name != "" doit être la PREMIÈRE vérification de handleConnect et répondre ERR 204.`)
	addr := startServer(t)
	c := dial(t, addr)
	c.connect("dave_twice")
	c.send("CONNECT dave_other")
	c.expect(protocol.ErrAlreadyConnected)
}

func TestNameFreedAfterQuit(t *testing.T) {
	explain(t, "10 : nom libéré après QUIT", `le nom d'un joueur parti n'a pas été libéré. Vérifie que handleClient appelle bien defer removeClient(conn), et que removeClient fait delete(clients, conn).`)
	addr := startServer(t)
	a := dial(t, addr)
	a.connect("erin_free")
	a.send("QUIT")
	a.expect(protocol.OkQuit)
	a.expectClosed()

	// le nom doit être libéré : un autre joueur peut le reprendre
	b := dial(t, addr)
	b.send("CONNECT erin_free")
	b.expect(protocol.OkConnect)
}

// Tâche d : la longueur du nom doit compter des CARACTÈRES, pas des octets.
// "é" prend 2 octets en UTF-8 : len("éé") vaut 4, alors qu'il n'y a que 2 lettres.
func TestConnectNameLengthUnicode(t *testing.T) {
	explain(t, "11 : longueur du nom avec accents (UTF-8)", `TÂCHE d : la longueur du nom compte des OCTETS et non des caractères. len("éé") vaut 4 car "é" prend 2 octets en UTF-8. Dans handleConnect, remplace len(words[1]) par utf8.RuneCountInString(words[1]) (import "unicode/utf8").`)
	addr := startServer(t)
	a := dial(t, addr)
	a.send("CONNECT éé") // 2 caractères (4 octets) : trop court
	a.expect(protocol.ErrNameInvalid)
	a.connect("ééééééééé") // 9 caractères (18 octets) : doit être accepté
}

/* ---------------------------------------------------------------
   Joueur pas encore identifié
   --------------------------------------------------------------- */

func TestCommandsBeforeConnect(t *testing.T) {
	explain(t, "12 : commandes avant CONNECT", `un joueur non identifié a pu utiliser une commande. Le if name == "" && cmd != "CONNECT" && cmd != "QUIT" doit être placé AVANT le switch.`)
	addr := startServer(t)
	c := dial(t, addr)
	for _, line := range []string{"LOOK", "CHAT GLOBAL coucou", "TRUC"} {
		c.send(line)
		c.expect(protocol.ErrNotConnected)
	}
}

func TestQuitBeforeConnect(t *testing.T) {
	explain(t, "13 : QUIT avant CONNECT", `QUIT est refusé avant CONNECT, ou ne ferme pas la connexion. QUIT doit être autorisé dans le test NOT_CONNECTED, et son case doit faire return.`)
	addr := startServer(t)
	c := dial(t, addr)
	c.send("QUIT")
	c.expect(protocol.OkQuit)
	c.expectClosed()
}

/* ---------------------------------------------------------------
   Lignes et commandes invalides
   --------------------------------------------------------------- */

func TestEmptyLinesIgnored(t *testing.T) {
	explain(t, "14 : lignes vides ignorées", `une ligne vide (ou faite d'espaces) a reçu une réponse ou a fait planter le serveur. Le if len(words) == 0 { continue } doit être placé AVANT toute lecture de words[0].`)
	addr := startServer(t)
	c := dial(t, addr)
	c.connect("frank_empty")
	c.send("")    // ligne vide
	c.send("   ") // que des espaces
	c.send("LOOK")
	c.expect(protocol.Ok) // la 1re réponse reçue est celle de LOOK
}

func TestUnknownCommand(t *testing.T) {
	explain(t, "15 : commande inconnue", `une commande inconnue ne reçoit pas ERR 403. Vérifie le default: du switch.`)
	addr := startServer(t)
	c := dial(t, addr)
	c.connect("gina_unknown")
	c.send("BONJOUR")
	c.expect(protocol.ErrUnknownCommand)
}

func TestNoArgCommandsWithExtraWords(t *testing.T) {
	explain(t, "16 : mots en trop (LOOK hall)", `une commande sans argument (LOOK, QUIT...) suivie de mots en trop n'a pas été refusée, ou QUIT avec un mot en trop a fermé la connexion. Vérifie la map notArgcommands et le if notArgcommands[cmd] && len(words) > 1 placé AVANT le switch.`)
	addr := startServer(t)
	c := dial(t, addr)
	c.connect("hugo_extra")
	for _, line := range []string{"LOOK hall", "look hall", "QUIT maintenant"} {
		c.send(line)
		c.expect(protocol.ErrInvalidCommand)
	}
	// QUIT avec un mot en trop ne doit PAS fermer la connexion
	c.send("LOOK")
	c.expect(protocol.Ok)
}

/* ---------------------------------------------------------------
   LOOK et QUIT
   --------------------------------------------------------------- */

func TestLook(t *testing.T) {
	explain(t, "17 : LOOK", `LOOK ne répond pas OK. Vérifie le case "LOOK" du switch.`)
	addr := startServer(t)
	c := dial(t, addr)
	c.connect("ines_look")
	c.send("LOOK")
	c.expect(protocol.Ok)
	c.send("look")
	c.expect(protocol.Ok)
}

func TestQuit(t *testing.T) {
	explain(t, "18 : QUIT", `QUIT ne répond pas "OK bye" ou ne ferme pas la connexion. Le case "QUIT" doit envoyer protocol.OkQuit puis faire return (le defer conn.Close() ferme alors la connexion).`)
	addr := startServer(t)
	c := dial(t, addr)
	c.connect("jules_quit")
	c.send("quit")
	c.expect(protocol.OkQuit)
	c.expectClosed()
}

/* ---------------------------------------------------------------
   CHAT
   --------------------------------------------------------------- */

func TestChatErrors(t *testing.T) {
	explain(t, "19 : erreurs de CHAT", `une erreur de CHAT n'a pas le bon code. Dans handleChat : moins de 3 mots -> ERR 407 ; canal différent de GLOBAL -> ERR 408.`)
	addr := startServer(t)
	c := dial(t, addr)
	c.connect("kim_chaterr")
	c.send("CHAT")
	c.expect(protocol.ErrInsufficientCountWord)
	c.send("CHAT GLOBAL") // pas de message
	c.expect(protocol.ErrInsufficientCountWord)
	c.send("CHAT TRUC salut") // canal inconnu
	c.expect(protocol.ErrUnknownChannel)
}

// Des noms de commandes placés DANS un CHAT ne doivent jamais être exécutés.
func TestChatWithCommandWords(t *testing.T) {
	explain(t, "20 : commandes dans un CHAT", `un mot de commande placé dans un CHAT a été exécuté ou mal traité. Le switch ne doit regarder que words[0] ; dans handleChat, tout ce qui suit le canal est du texte (strings.Join(words[2:], " ")).`)
	addr := startServer(t)
	c := dial(t, addr)
	c.connect("omar_cmdword")

	// commande à la place du canal
	c.send("CHAT LOOK") // seulement 2 mots
	c.expect(protocol.ErrInsufficientCountWord)
	c.send("CHAT CONNECT bob") // CONNECT n'est pas un canal
	c.expect(protocol.ErrUnknownChannel)
	c.send("CHAT QUIT now") // QUIT n'est pas un canal
	c.expect(protocol.ErrUnknownChannel)

	// commande dans le message : c'est du texte, rien n'est exécuté
	c.send("CHAT GLOBAL CONNECT bob")
	c.expect(protocol.Ok)
	c.expect("EVT GLOBAL CHAT omar_cmdword CONNECT bob") // le nom n'a pas changé
	c.send("CHAT GLOBAL QUIT")
	c.expect(protocol.Ok)
	c.expect("EVT GLOBAL CHAT omar_cmdword QUIT")

	// le joueur est toujours connecté, avec le même nom
	c.send("LOOK")
	c.expect(protocol.Ok)
	c.send("CONNECT bob")
	c.expect(protocol.ErrAlreadyConnected)
}

func TestChatBroadcast(t *testing.T) {
	explain(t, "21 : diffusion du chat", `le message n'est pas arrivé (ou pas au bon format) chez tous les joueurs. Format attendu : "EVT GLOBAL CHAT <nom> <message>" sans ":", envoyé avec broadcast, et le message garde sa casse d'origine (pas de ToUpper sur le texte).`)
	addr := startServer(t)
	a := dial(t, addr)
	b := dial(t, addr)
	a.connect("lea_chat")
	b.connect("max_chat")

	a.send("chat global Salut tout le monde")
	a.expect(protocol.Ok)
	// les deux joueurs reçoivent l'event, message avec sa casse d'origine
	a.expect("EVT GLOBAL CHAT lea_chat Salut tout le monde")
	b.expect("EVT GLOBAL CHAT lea_chat Salut tout le monde")
}

// Tâche e : protection contre le flood (trop de commandes en peu de temps).
// Le test sera écrit quand la règle sera décidée : seuil (combien de
// commandes par seconde ?), réponse (quel code ERR ?), sanction (avertir,
// ignorer, déconnecter ?) et log de l'abus (exigé par le sujet).
func TestFloodProtection(t *testing.T) {
	explain(t, "22 : anti-flood", `TÂCHE e : protection anti-flood à définir.`)
	pending(t, "tâche e, anti-flood : règle à décider avant d'écrire le test")
	t.Skip("règle anti-flood pas encore décidée")
}

func TestChatNotSentToAnonymous(t *testing.T) {
	explain(t, "23 : chat caché aux anonymes", `un joueur qui n'a pas fait CONNECT a reçu le chat. Seuls les joueurs identifiés doivent être dans la map clients : addClient ne doit être appelé que dans handleConnect, pas au début de handleClient.`)
	addr := startServer(t)
	a := dial(t, addr)
	anon := dial(t, addr) // ne fait jamais CONNECT
	a.connect("nina_anon")

	a.send("CHAT GLOBAL secret")
	a.expect(protocol.Ok)
	a.expect("EVT GLOBAL CHAT nina_anon secret")

	// le joueur anonyme ne doit rien avoir reçu : sa prochaine ligne
	// doit être la réponse à SA commande, pas l'event du chat
	anon.send("LOOK")
	anon.expect(protocol.ErrNotConnected)
}

// Tâche c : un joueur qui ne lit plus ses messages ne doit pas geler le serveur.
// Ce test est volontairement le DERNIER du fichier : tant que le bug existe,
// le serveur gelé continue d'envoyer des messages après la fin du test,
// ce qui perturberait les tests suivants.
// Scénario : "slow" se connecte puis ne lit plus rien. "talker" envoie
// beaucoup de gros messages : le tampon réseau de "slow" finit par être plein,
// et broadcast attend devant lui EN TENANT LE VERROU. Un nouveau joueur
// doit pourtant pouvoir se connecter (addClient a besoin du verrou).
func TestBroadcastNotBlockedBySlowClient(t *testing.T) {
	explain(t, "24 : saturation du chat (joueur lent)", `TÂCHE c : un joueur qui ne lit plus ses messages a GELÉ tout le serveur. broadcast écrit vers chaque joueur EN TENANT LE VERROU mu : quand le tampon réseau du joueur lent est plein, Fprintln attend pour toujours, et plus personne ne peut prendre le verrou (ici addClient du nouveau joueur). Solution : un délai maximum d'écriture (conn.SetWriteDeadline) dans broadcast.`)
	addr := startServer(t)
	slow := dial(t, addr)
	slow.connect("slow_reader") // à partir d'ici, slow ne lit plus jamais

	talker := dial(t, addr)
	talker.connect("talker")

	// talker lit ses propres messages en continu, pour ne pas se bloquer lui-même
	go func() {
		buf := make([]byte, 64*1024)
		for {
			if _, err := talker.conn.Read(buf); err != nil {
				return
			}
		}
	}()

	// talker envoie environ 20 Mo de messages
	done := make(chan struct{})
	go func() {
		defer close(done)
		line := []byte("CHAT GLOBAL " + strings.Repeat("x", 4000) + "\n")
		for i := 0; i < 5000; i++ {
			talker.conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
			if _, err := talker.conn.Write(line); err != nil {
				return
			}
		}
	}()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
	}

	// le serveur doit encore répondre à un nouveau joueur
	newcomer := dial(t, addr)
	newcomer.connect("newcomer")
}
