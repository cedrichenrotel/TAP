package world

/*
Tests de world.go (Load et Validate).

Principe : on teste Load sur le vrai fichier data/world.json et sur des
fichiers cassés, puis Validate sur de petits mondes fabriqués dans le code
(on casse exprès une référence et on vérifie que l'erreur arrive).

Lancer les tests :   go test ./internal/world/
Avec le détail :     go test -v ./internal/world/
Un seul test :       go test -v -run TestValidateBadExit ./internal/world/

LISTE DES TESTS (situation -> résultat attendu)

Load
  TestLoadRealFile          data/world.json -> chargé sans erreur
  TestLoadMissingFile       fichier absent -> erreur
  TestLoadBrokenJSON        JSON mal écrit (virgule manquante) -> erreur
  TestLoadWrongType         "hp": "beaucoup" (texte au lieu d'un nombre) -> erreur

Contenu imposé par le sujet
  TestWorldSize             au moins 8 salles, 3 PNJ, 4 objets,
                            dont au moins 2 ramassables (obtainable)

Validate : sorties
  TestValidateOK            petit monde correct -> nil
  TestValidateBadExit       sortie vers une salle inconnue -> erreur
  TestValidateErrorMessage  le message nomme la salle, la direction et la
                            salle inconnue
  TestValidateRealWorld     le vrai monde -> nil

Validate : objets et PNJ
  TestValidateBadRoomItem   objet de salle absent de "items" -> erreur
                            (EN ATTENTE : boucle sur room.Items)
  TestValidateBadSpawn      npc_type absent de "npcs" -> erreur
                            (EN ATTENTE : boucle sur room.Spawns)
  TestValidateBadNPCItem    objet porté par un PNJ absent de "items" -> erreur
                            (EN ATTENTE : boucle sur w.NPCs)

Tests EN ATTENTE : ils sont sautés (SKIP) tant que la vérification n'est
pas codée. Pour les lancer quand même :
    TAP_PENDING=1 go test -v ./internal/world/
Une fois la boucle écrite, supprime l'appel à pending dans le test.
*/

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

// Chemin du vrai monde, relatif au dossier internal/world (où go test se lance).
const realWorld = "../../data/world.json"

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

// pending met en attente (SKIP) un test dont la vérification n'est pas
// encore codée. Pour le lancer quand même :
// TAP_PENDING=1 go test -v ./internal/world/
func pending(t *testing.T, reason string) {
	t.Helper()
	if os.Getenv("TAP_PENDING") == "" {
		t.Skip("EN ATTENTE : " + reason)
	}
}

/* ---------------------------------------------------------------
   Outils de test (helpers)
   --------------------------------------------------------------- */

// writeTemp écrit content dans un fichier temporaire et renvoie son chemin.
// Le fichier est supprimé automatiquement à la fin du test (t.TempDir).
func writeTemp(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "world.json")
	err := os.WriteFile(path, []byte(content), 0644)
	if err != nil {
		t.Fatal(err)
	}
	return path
}

// smallWorld renvoie un petit monde correct : 2 salles reliées,
// 1 objet dans la salle "a", 1 PNJ dans la salle "b" qui porte 1 objet.
// Chaque test le casse à un endroit précis.
func smallWorld() World {
	return World{
		Locations: map[string]Room{
			"a": {
				Exits: map[string]string{"north": "b"},
				Items: []string{"cle"},
			},
			"b": {
				Exits:  map[string]string{"south": "a"},
				Spawns: []Spawn{{NpcType: "garde", Count: 1}},
			},
		},
		Items: map[string]Item{
			"cle":  {Name: "clé", Obtainable: true},
			"epee": {Name: "épée", Obtainable: true},
		},
		NPCs: map[string]NPC{
			"garde": {Name: "garde", Items: []string{"epee"}},
		},
	}
}

/* ---------------------------------------------------------------
   Load
   --------------------------------------------------------------- */

func TestLoadRealFile(t *testing.T) {
	explain(t, "01 : chargement du vrai monde", `Load n'arrive pas à lire data/world.json. Lis l'erreur au-dessus : soit le fichier est introuvable (chemin), soit le JSON est mal écrit (accolade, virgule, guillemet), soit une valeur n'a pas le bon type par rapport aux structs de world.go.`)
	_, err := Load(realWorld)
	if err != nil {
		t.Fatalf("Load a échoué : %v", err)
	}
}

func TestLoadMissingFile(t *testing.T) {
	explain(t, "02 : fichier absent", `Load devrait renvoyer l'erreur de os.ReadFile quand le fichier n'existe pas. Vérifie le premier if err != nil de Load.`)
	_, err := Load("fichier_qui_n_existe_pas.json")
	if err == nil {
		t.Fatal("fichier absent, mais aucune erreur reçue")
	}
}

func TestLoadBrokenJSON(t *testing.T) {
	explain(t, "03 : JSON mal écrit", `Load devrait renvoyer l'erreur de json.Unmarshal quand le JSON est cassé. Vérifie le deuxième if err != nil de Load.`)
	path := writeTemp(t, `{ "world": { "locations": {} "items": {} } }`) // virgule manquante
	_, err := Load(path)
	if err == nil {
		t.Fatal("JSON cassé, mais aucune erreur reçue")
	}
}

func TestLoadWrongType(t *testing.T) {
	explain(t, "04 : mauvais type de valeur", `"hp" contient du texte alors que le champ HP est un int : json.Unmarshal doit refuser. Vérifie que HP est bien de type int dans la struct Stat.`)
	path := writeTemp(t, `{ "world": { "npcs": { "x": { "stats": { "hp": "beaucoup" } } } } }`)
	_, err := Load(path)
	if err == nil {
		t.Fatal("hp en texte, mais aucune erreur reçue")
	}
}

/* ---------------------------------------------------------------
   Contenu imposé par le sujet
   --------------------------------------------------------------- */

func TestWorldSize(t *testing.T) {
	explain(t, "05 : taille minimale du monde", `le sujet impose au moins 8 salles, 3 PNJ, 4 objets dont 2 ramassables. Complète data/world.json (ou vérifie les étiquettes json:"..." de world.go : une étiquette mal recopiée donne une map vide).`)
	w, err := Load(realWorld)
	if err != nil {
		t.Fatalf("Load a échoué : %v", err)
	}
	if len(w.Locations) < 8 {
		t.Errorf("%d salles, il en faut au moins 8", len(w.Locations))
	}
	if len(w.NPCs) < 3 {
		t.Errorf("%d PNJ, il en faut au moins 3", len(w.NPCs))
	}
	if len(w.Items) < 4 {
		t.Errorf("%d objets, il en faut au moins 4", len(w.Items))
	}
	obtainable := 0
	for _, item := range w.Items {
		if item.Obtainable {
			obtainable++
		}
	}
	if obtainable < 2 {
		t.Errorf("%d objets ramassables, il en faut au moins 2", obtainable)
	}
}

/* ---------------------------------------------------------------
   Validate : sorties
   --------------------------------------------------------------- */

func TestValidateOK(t *testing.T) {
	explain(t, "06 : petit monde correct", `Validate renvoie une erreur alors que le monde est correct. Vérifie que tu cherches bien dest dans w.Locations (et pas dans room), et que tu finis par return nil.`)
	err := Validate(smallWorld())
	if err != nil {
		t.Fatalf("monde correct, mais erreur reçue : %v", err)
	}
}

func TestValidateBadExit(t *testing.T) {
	explain(t, "07 : sortie vers une salle inconnue", `Validate n'a pas vu la sortie cassée. Vérifie la boucle sur room.Exits : _, ok := w.Locations[dest], puis if !ok { return fmt.Errorf(...) }.`)
	w := smallWorld()
	w.Locations["a"] = Room{Exits: map[string]string{"north": "inconnue"}}
	err := Validate(w)
	if err == nil {
		t.Fatal("sortie cassée, mais aucune erreur reçue")
	}
}

func TestValidateErrorMessage(t *testing.T) {
	explain(t, "08 : message d'erreur clair", `le message d'erreur doit permettre de trouver la faute dans le JSON : il doit contenir l'ID de la salle, la direction et la salle inconnue. Vérifie l'ordre des valeurs après le texte dans fmt.Errorf.`)
	w := smallWorld()
	w.Locations["a"] = Room{Exits: map[string]string{"north": "inconnue"}}
	err := Validate(w)
	if err == nil {
		t.Fatal("sortie cassée, mais aucune erreur reçue")
	}
	msg := err.Error()
	for _, want := range []string{"a", "north", "inconnue"} {
		if !strings.Contains(msg, want) {
			t.Errorf("le message %q ne contient pas %q", msg, want)
		}
	}
}

func TestValidateRealWorld(t *testing.T) {
	explain(t, "09 : le vrai monde est valide", `data/world.json contient une référence cassée. L'erreur au-dessus dit laquelle : corrige l'ID dans le JSON (c'est la clé qui compte, pas le "name").`)
	w, err := Load(realWorld)
	if err != nil {
		t.Fatalf("Load a échoué : %v", err)
	}
	err = Validate(w)
	if err != nil {
		t.Fatalf("le vrai monde est invalide : %v", err)
	}
}

/* ---------------------------------------------------------------
   Validate : objets et PNJ (EN ATTENTE)
   --------------------------------------------------------------- */

func TestValidateBadRoomItem(t *testing.T) {
	explain(t, "10 : objet de salle inconnu", `Validate n'a pas vu un objet de salle absent de "items". Ajoute une boucle sur room.Items et cherche chaque ID dans w.Items.`)
	pending(t, "boucle sur room.Items pas encore écrite")
	w := smallWorld()
	w.Locations["a"] = Room{
		Exits: map[string]string{"north": "b"},
		Items: []string{"objet_inconnu"},
	}
	err := Validate(w)
	if err == nil {
		t.Fatal("objet inconnu dans une salle, mais aucune erreur reçue")
	}
}

func TestValidateBadSpawn(t *testing.T) {
	explain(t, "11 : PNJ de salle inconnu", `Validate n'a pas vu un npc_type absent de "npcs". Ajoute une boucle sur room.Spawns et cherche chaque spawn.NpcType dans w.NPCs.`)
	pending(t, "boucle sur room.Spawns pas encore écrite")
	w := smallWorld()
	w.Locations["b"] = Room{
		Exits:  map[string]string{"south": "a"},
		Spawns: []Spawn{{NpcType: "pnj_inconnu", Count: 1}},
	}
	err := Validate(w)
	if err == nil {
		t.Fatal("PNJ inconnu dans une salle, mais aucune erreur reçue")
	}
}

func TestValidateBadNPCItem(t *testing.T) {
	explain(t, "12 : objet porté par un PNJ inconnu", `Validate n'a pas vu un objet de PNJ absent de "items". Ajoute une boucle sur w.NPCs, puis sur npc.Items, et cherche chaque ID dans w.Items.`)
	pending(t, "boucle sur w.NPCs pas encore écrite")
	w := smallWorld()
	w.NPCs["garde"] = NPC{Name: "garde", Items: []string{"objet_inconnu"}}
	err := Validate(w)
	if err == nil {
		t.Fatal("objet inconnu porté par un PNJ, mais aucune erreur reçue")
	}
}
