package world

/*ce fichier permet de ranger data/world dans des structures */
// structure destinee pour les salles(nom, description, sorties, objets, PNJ présents))
type Room struct {
	Name        string            `json:"name"`
	Description string            `json:"description"`
	Exits       map[string]string `json:"exits"`
	Items       []string          `json:"items"`
	Spawns      []Spawn           `json:"spawns"`
}

// structure destinee aux PNJ dans une salle (quel PNJ, combien)
type Spawn struct {
	NpcType string `json:"npc_type"`
	Count   int    `json:"count"`
}

// structure destinee a un objet (nom, description, ramassable ou non)
type Item struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Obtainable  bool   `json:"obtainable"`
}

// structure destinee aux PNJ (nom, description, phrases de dialogue, stats)
type Ncps struct{
	Name        string `json:"name"`
	Description string `json:"description"`
	Dialogue    []string `json:"dialogue"`
	Stats       Stats `json:"dialogue"`
}
