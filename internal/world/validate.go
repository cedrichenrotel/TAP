package world

import (
	"fmt"
)

/*
	Validate vérifie que toutes les références du monde existent :

les sorties pointent vers des salles connues, les spawns vers des PNJ connus
(avec count >= 1), et les objets des salles et des PNJ vers des objets connus.
Elle renvoie nil si tout est correct, sinon une erreur qui nomme la faute.
*/
func Validate(w World) error {
	for id, room := range w.Locations {
		for dir, dest := range room.Exits {
			_, ok := w.Locations[dest]
			if !ok {
				return fmt.Errorf("room %q: exit %q -> unknown room %q", id, dir, dest)
			}
		}
		for _, spawn := range room.Spawns {
			_, ok := w.NPCs[spawn.NpcType]
			if !ok {
				return fmt.Errorf("room %q: unknown npc %q", id, spawn.NpcType)
			}
			if spawn.Count < 1 {
				return fmt.Errorf("room %q: spawns.count %d", id, spawn.Count)
			}
		}
		for _, item := range room.Items {
			_, ok := w.Items[item]
			if !ok {
				return fmt.Errorf("room %q: unknown item %q", id, item)
			}
		}
	}
	for npcID, npc := range w.NPCs {
		for _, item := range npc.Items {
			_, ok := w.Items[item]
			if !ok {
				return fmt.Errorf("npc %q: unknown item %q", npcID, item)
			}
		}
	}
	return nil
}
