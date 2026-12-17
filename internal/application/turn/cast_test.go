package turn

import (
	"github.com/dnd-campaign/manager/internal/cast"
	"github.com/dnd-campaign/manager/internal/domain/models"
	"testing"
)

func TestRosterTargets(t *testing.T) {
	people := cast.Residents("test")
	names := promptNames(people, "Aku bertanya kepada TIKA, kemarin di mana?")
	if len(names) != 12 || names[0] != "Tika" {
		t.Fatal(names)
	}
	people[99].Status = models.NPCDead
	for _, name := range promptNames(people, "Tika") {
		if name == "Tika" {
			t.Fatal(names)
		}
	}
}
