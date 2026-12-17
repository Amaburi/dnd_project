package encounter

import (
	"context"
	"github.com/dnd-campaign/manager/internal/cast"
	"github.com/dnd-campaign/manager/internal/domain/models"
	"testing"
)

func TestAdviserAndFallback(t *testing.T) {
	for _, tc := range []struct {
		enable, reply, want string
		calls               int
	}{
		{"0", "", "Goblin", 0},
		{"1", `{"action":"Tombak perak","target":"Wolf","rationale":"Close threat"}`, "Wolf", 1},
		{"1", `{"action":"Kill","target":"Player"}`, "Goblin", 1},
	} {
		t.Setenv("ASH_COMPANION_AI", tc.enable)
		h := newHarness(t, tc.reply)
		l := cast.Open(&models.SocialLife{Party: []string{"Neris"}}, cast.Residents("demo"))
		self := l.Fighters()[0]
		e := activeEncounter()
		other := e.Combatants[0]
		other.Name = "Wolf"
		other.CombatantID = "wolf"
		e.Combatants = append(e.Combatants, other, self)
		options := choices(&self, e)
		out := &Result{}
		got := h.service.advise(context.Background(), &self, options, cast.Weapon(self.Name, self.Kit), 1, out)
		if got.target.Name != tc.want || h.stub.CallCount() != tc.calls {
			t.Fatalf("want %s, got %s, calls %d", tc.want, got.target.Name, h.stub.CallCount())
		}
	}
}
func TestHealerOwnTurn(t *testing.T) {
	h := newHarness(t)
	l := cast.Open(&models.SocialLife{Party: []string{"Suri", "Neris"}}, cast.Residents("demo"))
	allies := l.Fighters()
	allies[1].HitPoints.Current = 2
	e := h.encounters.encounter
	e.Combatants = append(allies, e.Combatants...)
	out, err := h.service.ResolveTurn(context.Background(), "camp1", "e1")
	if err != nil {
		t.Fatal(err)
	}
	if out.Action != "rawat" || out.Target != "Neris" || e.Combatants[1].HitPoints.Current != 13 || e.CombatState.Turn != 1 || h.stub.CallCount() != 0 {
		t.Fatal(out)
	}
}
