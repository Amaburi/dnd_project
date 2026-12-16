package turn

import (
	"context"
	"github.com/dnd-campaign/manager/internal/domain/models"
	"testing"
)

func TestReputationChangesResolvedDC(t *testing.T) {
	for _, tt := range []struct {
		skill string
		dc    int
	}{{"persuasion", 12}, {"investigation", 13}, {"stealth", 15}} {
		h := newHarness(t, `{"action":"skill_check","skill":"`+tt.skill+`","suggested_dc":15,"confidence":"high"}`, "Done.")
		r := request("test")
		r.World = models.WorldState{Tick: 6, Locals: 80, Archive: true}
		result, err := h.service.TakeAction(context.Background(), r)
		if err != nil || result.Check == nil || result.Check.DC != tt.dc || result.Event.WorldTick != 7 {
			t.Fatalf("%s %v %v", tt.skill, result, err)
		}
	}
}
