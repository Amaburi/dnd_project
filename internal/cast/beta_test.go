package cast

import (
	"encoding/json"
	"github.com/dnd-campaign/manager/internal/domain/models"
	"testing"
)

func TestBetaLongCampaign(t *testing.T) {
	roster := Residents("demo")
	l := ready("Lyra", "Neris")
	var w models.WorldState
	for i := 1; i <= 1000; i++ {
		f := models.WorldFact{Actor: "Iris", NPC: roster[i%len(roster)], Discovery: i == 10}
		if i%2 == 0 {
			f.Outcome = "threatened"
		} else {
			f.Outcome = "helped"
		}
		w, _ = w.Advance(f)
		if n := l.Step(&w, f.NPC, f.Outcome, "demo"); n != nil {
			roster = append(roster, n)
		}
		l.Autonomy(&w, i%5 == 0, i%13 == 0, i%17 == 0)
		w.Life = &l.SocialLife
		if w.Tick != int64(i) || len(w.Recent) > 16 || w.Watch < -100 || w.Watch > 100 || w.Locals < -100 || w.Locals > 100 || w.Archive != (i >= 10) {
			t.Fatal(i)
		}
		for _, s := range l.Squad {
			if s.HP < 0 || s.HP > s.Max {
				t.Fatal(i, s)
			}
		}
		if i%25 == 0 {
			raw, err := json.Marshal(w)
			if err != nil {
				t.Fatal(err)
			}
			var resumed models.WorldState
			if err = json.Unmarshal(raw, &resumed); err != nil || resumed.Tick != w.Tick || resumed.Life == nil {
				t.Fatal(i, err)
			}
			w = resumed
			l = Open(w.Life, roster)
		}
	}
}
