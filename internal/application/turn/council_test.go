package turn

import (
	"context"
	"github.com/dnd-campaign/manager/internal/domain/dice"
	"github.com/dnd-campaign/manager/internal/domain/models"
	"github.com/dnd-campaign/manager/internal/domain/rules"
	"testing"
)

func TestPetitionRequiresSuccessfulPersuasion(t *testing.T) {
	for _, tc := range []struct {
		skill string
		die   int
		want  models.Policy
	}{{"persuasion", 20, models.Trade}, {"persuasion", 1, ""}, {"stealth", 20, ""}} {
		h := newHarness(t, `{"action":"skill_check","skill":"`+tc.skill+`","suggested_dc":15,"proposal":"trade","confidence":"high"}`, "Accepted.")
		n := toblen()
		n.Mandate = models.Trade
		h.npcs.npcs["toblen"] = n
		h.npcs.npcs["other"] = &models.NPC{Name: "Other", NPCID: "other", Mandate: models.Relief, CampaignID: "camp1"}
		h.service.engine = rules.NewEngine(dice.NewScripted(tc.die))
		result, err := h.service.TakeAction(context.Background(), request("I petition the council"))
		if err != nil || result.Event == nil || result.Event.WorldAfter.Council.Lobby != tc.want {
			t.Fatalf("%v %v", tc, err)
		}
	}
}
