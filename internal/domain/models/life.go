package models

// SocialLife is saved with the same revision as the turn that caused it.
type SocialLife struct {
	Chest      int                   `json:"chest" bson:"chest"`
	Requested  int64                 `json:"-" bson:"requested"`
	Partners   map[string]string     `json:"partners,omitempty" bson:"partners,omitempty"`
	Dissent    map[string]int        `json:"dissent,omitempty" bson:"dissent,omitempty"`
	Absent     map[string]int64      `json:"absent,omitempty" bson:"absent,omitempty"`
	Squad      map[string]*Companion `json:"squad,omitempty" bson:"squad,omitempty"`
	Speech     *Remark               `json:"speech,omitempty" bson:"speech,omitempty"`
	LastRound  string                `json:"-" bson:"last_round,omitempty"`
	Milestones map[string][]string   `json:"milestones,omitempty" bson:"milestones,omitempty"`
	Party      []string              `json:"party" bson:"party"`
	Bonds      []Bond                `json:"bonds" bson:"bonds"`
	Log        []string              `json:"log" bson:"log"`
	Arrivals   int                   `json:"arrivals" bson:"arrivals"`
	Exiles     []string              `json:"exiles" bson:"exiles"`
}
type Bond struct {
	A     string `json:"a" bson:"a"`
	B     string `json:"b" bson:"b"`
	Score int    `json:"score" bson:"score"`
	Mood  string `json:"mood" bson:"mood"`
}

type Remark struct {
	Name string `json:"name" bson:"name"`
	Text string `json:"text" bson:"text"`
}
type Companion struct {
	Offhand string         `json:"offhand" bson:"offhand"`
	Charm   string         `json:"charm" bson:"charm"`
	Armor   string         `json:"armor" bson:"armor"`
	HP      int            `json:"hp" bson:"hp"`
	Max     int            `json:"max" bson:"max"`
	AC      int            `json:"ac" bson:"ac"`
	Weapon  string         `json:"weapon" bson:"weapon"`
	Skill   string         `json:"skill" bson:"skill"`
	Order   string         `json:"order" bson:"order"`
	Pack    map[string]int `json:"pack" bson:"pack"`
	Soul    string         `json:"soul" bson:"soul"`
}

func (e *CombatEncounter) HasCompanions() bool {
	for _, c := range e.Combatants {
		if c.SourceType == SourceCompanion {
			return true
		}
	}
	return false
}
