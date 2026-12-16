package models

import (
	"fmt"
	"sort"
)

// Policy names are the entire vocabulary the intent parser can propose.
// Treasury changes, votes and appointments are never taken from model output.
type Policy string

const (
	Relief Policy = "relief"
	Patrol Policy = "patrol"
	Trade  Policy = "trade"
)

var motions = [...]Policy{Relief, Patrol, Trade}

func (p Policy) Valid() bool { return p == Relief || p == Patrol || p == Trade }

type Ballot struct {
	Name   string `json:"name" bson:"name"`
	Seat   Policy `json:"seat" bson:"seat"`
	Choice Policy `json:"choice" bson:"choice"`
	Reason string `json:"reason" bson:"reason"`
}
type Pact struct {
	A     Policy `json:"a" bson:"a"`
	B     Policy `json:"b" bson:"b"`
	Trust int    `json:"trust" bson:"trust"`
}
type Council struct {
	Pacts []Pact `json:"pacts" bson:"pacts"`

	Treasury int      `json:"treasury" bson:"treasury"`
	Hunger   int      `json:"hunger" bson:"hunger"`
	Unrest   int      `json:"unrest" bson:"unrest"`
	Enacted  Policy   `json:"enacted" bson:"enacted"`
	Lobby    Policy   `json:"lobby" bson:"lobby"`
	VoteAt   int64    `json:"vote_at" bson:"vote_at"`
	Votes    []Ballot `json:"votes" bson:"votes"`
	Chair    string   `json:"chair" bson:"chair"`
	Deadlock bool     `json:"deadlock" bson:"deadlock"`
}
type SocialNews struct {
	Tick    int64              `json:"tick" bson:"tick"`
	Source  string             `json:"source" bson:"source"`
	Outcome InteractionOutcome `json:"outcome" bson:"outcome"`
	Impact  int                `json:"impact" bson:"impact"`
}

func (n *NPC) Seat() Policy {
	if n.Mandate.Valid() {
		return n.Mandate
	}
	// Existing Menara Pasang campaigns predate the mandate field.
	if n.Name == "Lyra" && n.Role == "Penjaga peta" {
		return Relief
	}
	return ""
}
func (n *NPC) SocialContext() string {
	stand := ""
	if n.PublicStand != "" {
		stand = fmt.Sprintf("Your last public position toward the party was %s. ", n.PublicStand)
	}
	if n.News == nil {
		return stand
	}
	return stand + fmt.Sprintf("Second-hand news on turn %d: %q reported %s about the party. You did not witness it.", n.News.Tick, n.News.Source, n.News.Outcome)
}

type CivicTurn struct {
	Roster   []*NPC
	Contact  *NPC
	Outcome  InteractionOutcome
	Proposal Policy
	Actor    string
}

// Pick one active delegate per seat. Stable order makes replay independent of
// database iteration order. Priority goes to the longest-serving incumbent by ID.
func delegates(t CivicTurn) []*NPC {
	seats := map[Policy]*NPC{}
	for _, n := range t.Roster {
		if n == nil || n.NPCID == "" {
			continue
		}
		if t.Contact != nil && t.Contact.NPCID == n.NPCID {
			n = t.Contact
		}
		if ok, _ := n.CanConverse(); !ok || !n.Seat().Valid() {
			continue
		}
		if prev := seats[n.Seat()]; prev == nil || n.NPCID < prev.NPCID {
			seats[n.Seat()] = n
		}
	}
	var all []*NPC
	for _, seat := range motions {
		if n := seats[seat]; n != nil {
			all = append(all, n)
		}
	}
	return all
}
func (c Council) vote(n *NPC) Ballot {
	// A hungry or unstable port can form a coalition across faction lines.
	scores := map[Policy]int{Relief: c.Hunger, Patrol: c.Unrest, Trade: 8 - c.Treasury}
	scores[n.Seat()] += 3
	if c.Lobby.Valid() && n.Disposition >= 0 {
		scores[c.Lobby] += 3 + min(3, n.Disposition/15)
	}
	if n.Disposition <= -10 {
		scores[Patrol] += 3
	}
	// Allies lend support to a previous coalition partner. Opponents resist it.
	alliance := false
	for _, p := range c.Pacts {
		if c.Enacted == "" || c.Enacted == n.Seat() {
			continue
		}
		if (p.A == n.Seat() && p.B == c.Enacted) || (p.B == n.Seat() && p.A == c.Enacted) {
			scores[c.Enacted] += p.Trust
			alliance = p.Trust > 0
		}
	}
	if c.Treasury < 2 {
		scores[Relief] = -100
		scores[Patrol] = -100
	}
	best := n.Seat()
	for _, p := range motions {
		if scores[p] > scores[best] {
			best = p
		}
	}
	reason := "mandate"
	switch {
	case c.Treasury < 2:
		reason = "funds"
	case best == c.Lobby && n.Disposition >= 0:
		reason = "petition"
	case best == Patrol && n.Disposition <= -10:
		reason = "distrust"
	case alliance && best == c.Enacted:
		reason = "alliance"
	case best != n.Seat():
		reason = "pressure"
	}
	return Ballot{n.Name, n.Seat(), best, reason}
}
func bounded(v int) int { return min(10, max(0, v)) }

// Govern runs after a resolved player action. Returned NPC copies must be
// saved in the same transaction. No extra provider call or random draw.
func (w *WorldState) Govern(t CivicTurn) ([]WorldChange, []*NPC) {
	all := delegates(t)
	if len(all) < 2 && w.Council == nil {
		return nil, nil
	}
	c := Council{Treasury: 5, Hunger: 3, Unrest: 2, VoteAt: w.Tick + 3}
	if w.Council != nil {
		c = *w.Council
	}
	var events []WorldChange
	var updated []*NPC
	record := func(actor, kind, name string) {
		events = append(events, WorldChange{Tick: w.Tick, Actor: actor, Kind: kind, Name: name})
	}
	if t.Proposal.Valid() {
		c.Lobby = t.Proposal
		record(t.Actor, "petition", string(t.Proposal))
	}
	// A public delegate relays significant news to the least recently informed
	// colleague. A second-hand account never propagates as a fresh incident.
	if n := t.Contact; n != nil && n.Seat().Valid() && abs(t.Outcome.Impact()) >= 10 {
		index := -1
		for i, peer := range all {
			if peer.NPCID == n.NPCID {
				continue
			}
			if index < 0 || peer.News == nil || (all[index].News != nil && peer.News.Tick < all[index].News.Tick) {
				index = i
			}
		}
		if index >= 0 {
			peer := *all[index]
			delta := t.Outcome.Impact() / 5
			if peer.Seat() == Patrol && delta < 0 {
				delta *= 2
			}
			before := peer.Disposition
			peer.Disposition = clampDisposition(before + delta)
			peer.News = &SocialNews{w.Tick, n.Name, t.Outcome, peer.Disposition - before}
			all[index] = &peer
			updated = append(updated, &peer)
			record(n.Name, "relay", peer.Name)
		}
	}
	if w.Tick%2 == 0 {
		c.Hunger++
		c.Unrest++
	}
	if len(w.Pending) > 0 {
		c.Unrest++
	}
	if c.Enacted == Trade && w.Tick%2 == 0 {
		c.Treasury++
	}
	// Delegates act between votes. Choose a single response by need and cost.
	if len(all) > 0 && w.Tick < c.VoteAt {
		type option struct {
			n     *NPC
			score int
		}
		var choices []option
		for _, n := range all {
			score := map[Policy]int{Relief: c.Hunger, Patrol: c.Unrest, Trade: 8 - c.Treasury}[n.Seat()]
			if n.Seat() != Trade && c.Treasury < 1 {
				continue
			}
			if n.Disposition >= 20 {
				score++
			}
			if score >= 6 {
				choices = append(choices, option{n, score})
			}
		}
		sort.SliceStable(choices, func(i, j int) bool { return choices[i].score > choices[j].score })
		if len(choices) > 0 {
			n := choices[0].n
			switch n.Seat() {
			case Relief:
				c.Hunger -= 2
				c.Treasury--
			case Patrol:
				c.Unrest -= 2
				c.Treasury--
			case Trade:
				c.Treasury += 2
				c.Unrest++
			}
			record(n.Name, "initiative", string(n.Seat()))
		}
	}
	if w.Tick >= c.VoteAt {
		c.VoteAt = w.Tick + 4
		c.Votes = nil
		c.Chair = ""
		c.Enacted = ""
		c.Deadlock = true
		tally := map[Policy]int{}
		for _, n := range all {
			b := c.vote(n)
			c.Votes = append(c.Votes, b)
			tally[b.Choice]++
		}
		for _, b := range c.Votes {
			if tally[b.Choice] < 2 {
				continue
			}
			c.Enacted = b.Choice
			c.Deadlock = false
			c.Chair = b.Name
			for _, v := range c.Votes {
				if v.Seat == c.Enacted && v.Choice == c.Enacted {
					c.Chair = v.Name
				}
			}
			break
		}
		var pacts []Pact
		for i, a := range c.Votes {
			for _, b := range c.Votes[i+1:] {
				trust := 0
				for _, p := range c.Pacts {
					if p.A == a.Seat && p.B == b.Seat {
						trust = p.Trust
					}
				}
				if a.Choice == b.Choice {
					trust++
				} else {
					trust--
				}
				pacts = append(pacts, Pact{a.Seat, b.Seat, max(-3, min(3, trust))})
			}
		}
		c.Pacts = pacts
		switch c.Enacted {
		case Relief:
			c.Treasury -= 2
			c.Hunger -= 4
			c.Unrest--
		case Patrol:
			c.Treasury -= 2
			c.Unrest -= 4
			c.Hunger++
		case Trade:
			c.Treasury += 3
			c.Unrest += 2
		default:
			c.Unrest++
			record("", "deadlock", "")
		}
		if c.Enacted != "" {
			record(c.Chair, "enacted", string(c.Enacted))
		}
		c.Lobby = ""
	}
	c.Hunger = bounded(c.Hunger)
	c.Unrest = bounded(c.Unrest)
	c.Treasury = bounded(c.Treasury)
	w.Council = &c
	w.Recent = append(w.Recent, events...)
	if len(w.Recent) > 16 {
		w.Recent = w.Recent[len(w.Recent)-16:]
	}
	return events, updated
}

// A known resident can publicly back or denounce the party on a later turn.
// Choose one eligible NPC rather than multiplying a single encounter by town size.
func (w *WorldState) PublicReaction(roster []*NPC, contact *NPC, updated []*NPC) (*NPC, WorldChange) {
	var best *NPC
	for _, n := range roster {
		if n == nil || n.NPCID == "" || n.TimesMet == 0 || contact != nil && n.NPCID == contact.NPCID {
			continue
		}
		if ok, _ := n.CanConverse(); !ok {
			continue
		}
		if n.Attitude() == AttitudeIndifferent || n.Attitude() == n.PublicStand {
			continue
		}
		if len(updated) > 0 && updated[0].NPCID == n.NPCID {
			continue
		}
		if best == nil || abs(n.Disposition) > abs(best.Disposition) || abs(n.Disposition) == abs(best.Disposition) && n.NPCID < best.NPCID {
			best = n
		}
	}
	if best == nil {
		return nil, WorldChange{}
	}
	n := *best
	n.PublicStand = n.Attitude()
	e := WorldChange{Tick: w.Tick, Actor: n.Name, Kind: "vouch"}
	shift := 5
	if n.PublicStand == AttitudeHostile {
		shift = -5
		e.Kind = "denounce"
	}
	e.Locals = clampStanding(w.Locals+shift) - w.Locals
	w.Locals += e.Locals
	w.Recent = append(w.Recent, e)
	if len(w.Recent) > 16 {
		w.Recent = w.Recent[len(w.Recent)-16:]
	}
	return &n, e
}
