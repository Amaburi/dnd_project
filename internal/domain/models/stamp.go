package models

import "fmt"

func EncounterStamp(e *CombatEncounter) string {
	if e == nil {
		return "none"
	}
	return fmt.Sprintf("%s/%d", e.ID.Hex(), e.Version)
}
