package turn

import (
	"context"
	"github.com/dnd-campaign/manager/internal/cast"
	"github.com/dnd-campaign/manager/internal/domain/models"
	"strings"
	"testing"
)

func (f *fakeNPCs) CreateNPC(_ context.Context, n *models.NPC) error {
	f.npcs[strings.ToLower(n.Name)] = n
	return nil
}
func TestPartyInRealTurn(t *testing.T) {
	h := newHarness(t, stabGoblin, "Serang!")
	h.monsters.monsters[0].HitPoints = models.HitPoints{Current: 200, Maximum: 200}
	h.monsters.monsters[0].ArmorClass = 1
	inFight(h)
	for _, n := range cast.Residents("camp1") {
		h.npcs.npcs[strings.ToLower(n.Name)] = n
	}
	req := request("Attack Goblin")
	req.World.Life = &models.SocialLife{Party: []string{"Kael", "Neris"}}
	result, err := h.service.TakeAction(context.Background(), req)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(result.Narration, "Kael") || !strings.Contains(result.Narration, "Neris") || result.Event.WorldAfter.Life.LastRound == "" {
		t.Fatal(result.Narration)
	}
	if h.monsters.monsters[0].HitPoints.Current != h.fights.encounter.Combatants[1].HitPoints.Current {
		t.Fatal("HP mismatch")
	}
}
