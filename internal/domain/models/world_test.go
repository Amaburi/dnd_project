package models

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"
)

func social(id string, out InteractionOutcome, before int) WorldFact {
	return WorldFact{Actor: "Nara", Before: before, Outcome: out, NPC: &NPC{NPCID: id, Name: "Lyra", Disposition: clampDisposition(before + out.Impact())}}
}
func TestWorldAvertDeadlineAndIdentity(t *testing.T) {
	w, _ := WorldState{}.Advance(social("lyra", OutcomeThreatened, 0))
	if len(w.Pending) != 1 || w.Pending[0].Due != 4 || w.Locals != -15 {
		t.Fatal(w)
	}
	a, _ := w.Advance(social("other", OutcomeHelped, 0))
	b, _ := a.Advance(social("lyra", OutcomeGenerous, -15))
	if len(b.Pending) != 1 {
		t.Fatal("wrong person or payment erased report")
	}
	c, changes := b.Advance(social("lyra", OutcomeHelped, -10))
	if len(c.Pending) != 0 || c.Watch != 0 || changes[0].Kind != "averted" || changes[0].Origin != 1 {
		t.Fatal(c)
	}
	alt, changes := b.Advance(WorldFact{})
	if len(alt.Pending) != 0 || alt.Watch != -15 || changes[0].Kind != "filed" || alt.Difficulty(SkillPersuasion) != 1 {
		t.Fatal(alt)
	}
	later, _ := alt.Advance(WorldFact{})
	if later.Watch != -15 || len(w.Pending) != 1 || w.Tick != 1 {
		t.Fatal("state alias or repeated settlement")
	}
}
func TestWorldDoesNotExtendDeadline(t *testing.T) {
	w := WorldState{}
	for i := 0; i < 4; i++ {
		w, _ = w.Advance(social("lyra", OutcomeThreatened, -15*i))
	}
	if w.Watch != -15 || len(w.Pending) != 0 {
		t.Fatal(w)
	}
}
func TestWorldNoFabricatedRewards(t *testing.T) {
	w, _ := WorldState{}.Advance(WorldFact{Outcome: OutcomeSavedLife})
	if w.Locals != 0 || w.Watch != 0 {
		t.Fatal(w)
	}
	w, _ = w.Advance(social("lyra", "crown_me", 0))
	if len(w.Recent) > 0 {
		t.Fatal(w)
	}
	w, _ = w.Advance(social("lyra", OutcomeDefended, 0))
	if w.Locals != 20 || w.Watch != 5 || w.Difficulty(SkillPersuasion) != -1 {
		t.Fatal(w)
	}
	f := social("lyra", OutcomeDefended, 20)
	f.NPC.Endorsed = true
	w, _ = w.Advance(f)
	if w.Watch != 5 {
		t.Fatal("duplicate endorsement")
	}
	w, _ = w.Advance(WorldFact{Discovery: true})
	if !w.Archive || w.Difficulty(SkillInvestigation) != -2 || w.Difficulty(SkillStealth) != 0 {
		t.Fatal(w)
	}
	w, changes := w.Advance(WorldFact{Discovery: true})
	if len(changes) != 0 {
		t.Fatal(changes)
	}
}
func TestWorldBoundedReplay(t *testing.T) {
	w := WorldState{}
	for i := 0; i < 500; i++ {
		f := social("witness-private-key", OutcomeAttacked, 0)
		next, _ := w.Advance(f)
		again, _ := w.Advance(f)
		if !reflect.DeepEqual(next, again) || len(next.Recent) > 16 || len(next.Pending) > 3 || next.Watch < -100 || next.Locals < -100 || next.Difficulty(SkillPersuasion) > 3 {
			t.Fatal(next)
		}
		w = next
	}
	if w.Tick != 500 || w.Watch != -100 || w.Locals != -100 {
		t.Fatal(w)
	}
	w, _ = w.Advance(social("witness-private-key", OutcomeThreatened, 0))
	raw, _ := json.Marshal(w)
	if strings.Contains(string(raw), "witness-private-key") {
		t.Fatal("private id leaked")
	}
}
