// Package world décrit le contenu de data/world.json sous forme de structs Go.
package world

import (
	"encoding/json"
	"os"
)

// Player recupere les informations actuelle du joueur
// a voir si deplacer ailleur dans un fichier speciale struct players
type Player struct {
	Login     string
	Ip        string
	Location  string
	Inventory []string
	Health    int
	// QuestDone []string a voir plus tard comment on gere le systeme de quetes
}

// Room est une salle : nom, description, sorties, objets et PNJ présents.
// Exits associe une direction à l'ID d'une salle (ex : "north" → "tavern").
type Room struct {
	Name        string            `json:"name"`
	Description string            `json:"description"`
	Exits       map[string]string `json:"exits"`
	Items       []string          `json:"items"`
	Spawns      []Spawn           `json:"spawns"`
}

// Spawn indique quel type de PNJ apparaît dans une salle, et combien.
type Spawn struct {
	NpcType string `json:"npc_type"`
	Count   int    `json:"count"`
}

// Item est un objet : nom, description, et s'il peut être ramassé.
type Item struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Obtainable  bool   `json:"obtainable"`
}

// NPC est un type de PNJ : nom, description, répliques et stats de combat.
type NPC struct {
	Name        string   `json:"name"`
	Description string   `json:"description"`
	Dialogue    []string `json:"dialogue"`
	Stat        Stat     `json:"stats"`
}

// Stat regroupe les caractéristiques de combat de départ d'un PNJ.
type Stat struct {
	HP int `json:"hp"`
}

// World regroupe tout le monde du jeu : salles, objets et PNJ, chacun rangé par ID.
type World struct {
	Locations map[string]Room `json:"locations"`
	Items     map[string]Item `json:"items"`
	NPCs      map[string]NPC  `json:"npcs"`
	Players   map[string]Player
}

// WorldFile correspond au fichier JSON entier (clé racine "world").
// Il ne sert qu'au chargement : on en extrait ensuite le World.
type WorldFile struct {
	World World `json:"world"`
}

/*
	Load permet de convertir les datas du json en une variable de type World ou

retourne une erreur si la convertion echoue>
la conversion ce fait en trois etape:
1- lire le fichier (.json)sur le disque dur -> os.ReadFile
2- convertir le texte en variable -> json.Unmarshal (remplit WorldFile)
3- retourne la structure et le resultat d'erreur
*/
func Load(path string) (World, error) {
	data, err := os.ReadFile(path)
	var file WorldFile
	if err != nil {
		return World{}, err
	}
	// remplit file et recupere l'erreur
	err = json.Unmarshal(data, &file)
	if err != nil {
		return World{}, err
	}
	return file.World, nil
}
