package models

import (
	"fmt"
	"slices"
	"strings"
)

// WorldState is owned by the campaign, not by the current session or narrator.
// Only committed player turns tick the clock. An old campaign starts at zero.
type WorldState struct {
	ElapsedMinutes int64         `json:"elapsed_minutes" bson:"elapsed_minutes"`
	Life           *SocialLife   `json:"life,omitempty" bson:"life,omitempty"`
	Council        *Council      `json:"council,omitempty" bson:"council,omitempty"`
	Tick           int64         `json:"tick" bson:"tick"`
	Locals         int           `json:"locals" bson:"locals"`
	Watch          int           `json:"watch" bson:"watch"`
	Archive        bool          `json:"archive" bson:"archive"`
	Pending        []WorldReport `json:"pending" bson:"pending"`
	Recent         []WorldChange `json:"recent" bson:"recent"`
}
type WorldReport struct {
	Witness string             `json:"-" bson:"witness"`
	Name    string             `json:"name" bson:"name"`
	From    int64              `json:"from" bson:"from"`
	Due     int64              `json:"due" bson:"due"`
	Cause   InteractionOutcome `json:"cause" bson:"cause"`
}
type WorldChange struct {
	Tick   int64  `json:"tick" bson:"tick"`
	Origin int64  `json:"origin,omitempty" bson:"origin,omitempty"`
	Actor  string `json:"actor" bson:"actor"`
	Name   string `json:"name,omitempty" bson:"name,omitempty"`
	Kind   string `json:"kind" bson:"kind"`
	Locals int    `json:"locals" bson:"locals"`
	Watch  int    `json:"watch" bson:"watch"`
}

// WorldFact comes from resolved mechanics, never player text or narration.
type WorldFact struct {
	Actor     string
	NPC       *NPC
	Before    int
	Outcome   InteractionOutcome
	Discovery bool
}

func clampStanding(v int) int { return max(-100, min(100, v)) }

// Advance is pure. The returned change list is also stored on the original
// story event, independent of the bounded feed and narrative compaction.
func (w WorldState) Advance(f WorldFact) (WorldState, []WorldChange) {
	w.Tick++
	reports := w.Pending
	w.Pending = []WorldReport{}
	w.Recent = slices.Clone(w.Recent)
	var changes []WorldChange
	add := func(kind, name string, origin int64, locals, watch int) {
		l, g := clampStanding(w.Locals+locals), clampStanding(w.Watch+watch)
		changes = append(changes, WorldChange{Tick: w.Tick, Origin: origin, Actor: f.Actor, Kind: kind, Name: name, Locals: l - w.Locals, Watch: g - w.Watch})
		w.Locals, w.Watch = l, g
	}
	var id, name string
	if f.NPC != nil {
		id = f.NPC.NPCID
		name = f.NPC.Name
	}
	impact := f.Outcome.Impact()
	// A promise kept on the deadline still counts. Paying alone cannot
	// erase a complaint. Repeating the offence never postpones the deadline.
	reported := false
	for _, r := range reports {
		same := id != "" && id == r.Witness
		if same {
			reported = true
		}
		switch {
		case same && impact >= 10 && w.Tick <= r.Due:
			add("averted", r.Name, r.From, 0, 0)
		case w.Tick >= r.Due:
			add("filed", r.Name, r.From, 0, -15)
		default:
			w.Pending = append(w.Pending, r)
		}
	}
	if id != "" && impact != 0 {
		// Use the effective change at the disposition cap.
		delta := f.NPC.Disposition - f.Before
		if delta != 0 {
			add(string(f.Outcome), name, 0, delta, 0)
		}
		if impact <= -15 && !reported {
			w.Pending = append(w.Pending, WorldReport{Witness: id, Name: name, From: w.Tick, Due: w.Tick + 3, Cause: f.Outcome})
			add("pending", name, w.Tick, 0, 0)
		}
		if impact >= 15 && delta >= 15 && !f.NPC.Endorsed {
			add("endorsement", name, 0, 0, 5)
		}
	}
	// First genuine hidden discovery opens a permanent research benefit.
	if f.Discovery && !w.Archive {
		w.Archive = true
		add("archive", "", 0, 0, 0)
	}
	w.Recent = append(w.Recent, changes...)
	if n := len(w.Recent); n > 16 {
		w.Recent = slices.Clone(w.Recent[n-16:])
	}
	return w, changes
}

// Positive values raise difficulty. These apply to ordinary skill checks only.
func (w WorldState) Difficulty(skill Skill) int {
	pressure := 0
	if c := w.Council; c != nil {
		if c.Hunger >= 7 {
			pressure++
		}
		if c.Unrest >= 7 {
			pressure++
		}
		if c.Enacted == Relief {
			pressure--
		}
		if skill == SkillStealth && c.Enacted == Patrol {
			return 2
		}
	}
	switch skill {
	case SkillPersuasion:
		return max(-3, min(3, pressure-(w.Locals/20)-w.Watch/15))
	case SkillInvestigation:
		if w.Archive {
			return -2
		}
	}
	return 0
}
func (w WorldState) Context() string {
	if w.Tick == 0 {
		return ""
	}
	parts := []string{fmt.Sprintf("World turn %d. Community %+d, watch %+d. Archive access %t.", w.Tick, w.Locals, w.Watch, w.Archive)}
	for _, r := range w.Pending {
		parts = append(parts, fmt.Sprintf("Report due on turn %d (%s).", r.Due, r.Cause))
	}
	if c := w.Council; c != nil {
		parts = append(parts, fmt.Sprintf("Council policy %q, petition %q, vote on turn %d. Treasury %d, hunger %d, unrest %d of 10. Only a recorded vote changes policy.", c.Enacted, c.Lobby, c.VoteAt, c.Treasury, c.Hunger, c.Unrest))
	}
	return strings.Join(parts, " ")
}
