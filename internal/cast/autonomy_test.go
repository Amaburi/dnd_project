package cast

import (
	"github.com/dnd-campaign/manager/internal/domain/models"
	"testing"
)

func TestAutonomousDecisions(t *testing.T) {
	l := ready("Lyra", "Neris")
	w := models.WorldState{Tick: 2}
	l.Squad["Lyra"].Pack["Perban"] = 0
	l.Autonomy(&w, false, false, false)
	if l.Squad["Lyra"].Pack["Perban"] != 1 || l.Squad["Lyra"].Pack["Emas"] != 3 {
		t.Fatal("restock")
	}
	l.Chest = 7
	l.Command("/bagi")
	if l.Chest != 1 || l.Squad["Neris"].Pack["Emas"] != 8 {
		t.Fatal("loot")
	}
	for i := 3; i <= 15; i++ {
		w.Tick = int64(i)
		l.Autonomy(&w, false, false, false)
	}
	if l.Partners["Lyra"] != "Neris" || l.Partners["Neris"] != "Lyra" {
		t.Fatal("bond", l.Bonds)
	}
	l.Autonomy(&w, true, true, false)
	l.Autonomy(&w, true, true, false)
	if len(l.Party) != 2 {
		t.Fatal("left in combat")
	}
	w.Watch = -40
	l.Autonomy(&w, false, false, false)
	if !l.Away("Lyra") || len(l.Party) != 1 {
		t.Fatal("dissent")
	}
	w.Tick += 5
	l.Autonomy(&w, false, false, false)
	if !l.Away("Lyra") {
		t.Fatal("returned too early")
	}
	w.Watch = 0
	l.Autonomy(&w, false, false, false)
	if l.Away("Lyra") || len(l.Party) != 1 {
		t.Fatal("return should require invitation")
	}
}
