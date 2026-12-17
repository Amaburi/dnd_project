package cast

import (
	"github.com/dnd-campaign/manager/internal/domain/models"
	"strings"
	"testing"
)

func TestCompanions(t *testing.T) {
	roster := Residents("demo")
	l := Open(nil, roster)
	for _, n := range roster {
		n.Disposition = 5
	}
	l.Command("/ajak Lyra")
	l.Command("/ajak Neris")
	if len(l.Party) != 1 || l.Party[0] != "Neris" {
		t.Fatal(l)
	}
	l.active["Lyra"].Disposition = 25
	l.Command("/ajak Lyra")
	w := &models.WorldState{Tick: 1}
	l.Step(w, l.active["Lyra"], models.OutcomeHelped, "demo")
	if len(l.Bonds) != 1 || l.Bonds[0].Mood != "Cemburu" {
		t.Fatal(l)
	}
	next := Open(w.Life, roster)
	next.active["Neris"].Disposition = -20
	w.Tick++
	next.Step(w, next.active["Neris"], models.OutcomeBrokePromise, "demo")
	if len(l.Party) != 2 || len(next.Party) != 1 || next.Bonds[0].Mood != "Pengkhianatan" || w.Watch != -5 {
		t.Fatal(next)
	}
	next.active["Neris"].Disposition = 100
	_, reply := next.Command("/ajak Neris")
	if !strings.Contains(reply, "berakhir") {
		t.Fatal(reply)
	}
}
func TestAwayAndVisitors(t *testing.T) {
	roster := Residents("demo")
	w := &models.WorldState{Watch: -1}
	for i := 1; i <= 120; i++ {
		w.Tick = int64(i)
		l := Open(w.Life, roster)
		visitor := l.Step(w, nil, models.OutcomeNone, "demo")
		if visitor != nil {
			if !Visitor(visitor) || visitor.Validate() != nil || visitor.Role != "Pemburu hadiah" {
				t.Fatal(visitor)
			}
			roster = append(roster, visitor)
		}
	}
	if len(roster) != 112 || len(w.Life.Log) != 8 {
		t.Fatal(len(roster))
	}
	moods := map[string]bool{}
	for _, b := range w.Life.Bonds {
		moods[b.Mood] = true
	}
	if !moods["Sahabat"] || !moods["Rival"] {
		t.Fatal(moods)
	}
}
