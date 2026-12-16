package models

import (
	"reflect"
	"slices"
	"strings"
	"testing"
)

func portRoster() []*NPC {
	return []*NPC{
		{Name: "Lyra", NPCID: "a", Mandate: Relief},
		{Name: "Ranu", NPCID: "b", Mandate: Patrol},
		{Name: "Mira", NPCID: "c", Mandate: Trade},
	}
}
func TestCouncilDeadlockPetitionsAndCoalitions(t *testing.T) {
	roster := portRoster()
	base := WorldState{Tick: 4, Council: &Council{Treasury: 5, Unrest: 2, Hunger: 2, VoteAt: 4}}
	split := base
	split.Govern(CivicTurn{Roster: roster, Proposal: "coronate"})
	if !split.Council.Deadlock || split.Council.Enacted != "" || split.Council.Unrest != 4 {
		t.Fatal(split.Council)
	}
	for _, n := range roster {
		n.Disposition = 30
	}
	voted := base
	voted.Govern(CivicTurn{Roster: roster, Proposal: Relief})
	if voted.Council.Enacted != Relief || voted.Council.Treasury != 3 || voted.Council.Hunger != 0 || voted.Council.Pacts[0].Trust != 1 || voted.Council.Lobby != "" {
		t.Fatal(voted.Council)
	}
	if base.Council.Enacted != "" || base.Council.Treasury != 5 {
		t.Fatal("mutated prior session")
	}
	prior := Council{Treasury: 5, Unrest: 2, Hunger: 4, Enacted: Relief, Pacts: []Pact{{Relief, Patrol, 3}}}
	if b := prior.vote(roster[1]); b.Choice != Relief || b.Reason != "alliance" {
		t.Fatal(b)
	}
	prior.Pacts[0].Trust = -3
	if b := prior.vote(roster[1]); b.Choice != Patrol {
		t.Fatal(b)
	}
}
func TestAutonomyAndQuorum(t *testing.T) {
	roster := portRoster()
	w := WorldState{Tick: 1, Council: &Council{Treasury: 2, Hunger: 9, VoteAt: 4}}
	events, _ := w.Govern(CivicTurn{Roster: roster})
	if len(events) != 1 || events[0].Actor != "Lyra" || w.Council.Hunger != 7 || w.Council.Treasury != 1 {
		t.Fatal(events, w.Council)
	}
	w.Tick = 4
	w.Govern(CivicTurn{Roster: roster, Proposal: Relief})
	if w.Council.Enacted != Trade || w.Council.Treasury != 4 {
		t.Fatal(w.Council)
	}
	roster[1].Status = NPCDead
	roster[2].Status = NPCMissing
	w.Tick = 8
	w.Govern(CivicTurn{Roster: append(roster, roster[0])})
	if len(w.Council.Votes) != 1 || !w.Council.Deadlock {
		t.Fatal(w.Council)
	}
}
func TestNewsIsIndirectAndDoesNotCascade(t *testing.T) {
	w := WorldState{Tick: 1}
	roster := portRoster()
	_, writes := w.Govern(CivicTurn{Roster: roster, Contact: roster[0], Outcome: OutcomeThreatened})
	if len(writes) != 1 || writes[0].Disposition >= 0 || writes[0].TimesMet != 0 || len(writes[0].Memories) != 0 || !strings.Contains(writes[0].SocialContext(), "Lyra") {
		t.Fatal(writes)
	}
	if roster[2].News != nil || roster[1].News != nil {
		t.Fatal("input mutated")
	}
	w.Tick++
	_, writes = w.Govern(CivicTurn{Roster: roster})
	if len(writes) > 0 {
		t.Fatal("unprompted cascade")
	}
}
func TestResidentsSpeakOnceAndCanChangeSides(t *testing.T) {
	n := &NPC{NPCID: "1", Name: "Amir", Disposition: 35, TimesMet: 2}
	w := WorldState{Tick: 6}
	peer, e := w.PublicReaction([]*NPC{n}, nil, nil)
	if peer == nil || e.Kind != "vouch" || w.Locals != 5 || n.PublicStand != "" {
		t.Fatal(e)
	}
	if p, _ := w.PublicReaction([]*NPC{peer}, nil, nil); p != nil {
		t.Fatal("duplicate support")
	}
	peer.Disposition = -40
	if _, e = w.PublicReaction([]*NPC{peer}, nil, nil); e.Kind != "denounce" || w.Locals != 0 {
		t.Fatal(e)
	}
}
func TestFiveHundredCouncilTurns(t *testing.T) {
	a, b := WorldState{}, WorldState{}
	roster := portRoster()
	reverse := slices.Clone(roster)
	slices.Reverse(reverse)
	for i := 0; i < 500; i++ {
		a, _ = a.Advance(WorldFact{})
		b, _ = b.Advance(WorldFact{})
		a.Govern(CivicTurn{Roster: roster})
		b.Govern(CivicTurn{Roster: reverse})
		c := a.Council
		if !reflect.DeepEqual(a, b) || len(a.Recent) > 16 || len(c.Votes) > 3 || len(c.Pacts) > 3 || c.VoteAt <= a.Tick {
			t.Fatal(i, c)
		}
		for _, v := range []int{c.Hunger, c.Unrest, c.Treasury} {
			if v < 0 || v > 10 {
				t.Fatal(i, c)
			}
		}
	}
}
