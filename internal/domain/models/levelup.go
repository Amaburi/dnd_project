package models

import (
	"fmt"
	"strings"
)

// Earning levels.
//
// The experience table has been here since the beginning and nothing ever added
// to it: monsters were worth experience nobody was paid, and a character who
// had earned a level had no way to take it. This is both halves.

// MaxCharacterLevel is the top of the class tables, and the ceiling every
// level-up is checked against.
const MaxCharacterLevel = 20

// AwardXP adds earned experience. Experience is never taken away, so a negative
// award is a mistake at the call site rather than a bookkeeping option.
func (c *Character) AwardXP(amount int) error {
	if amount < 0 {
		return Invalid("experience is earned, not taken away")
	}
	c.BasicInfo.ExperiencePoints += amount
	return nil
}

// PendingLevels is how many levels the character has earned and not yet taken.
//
// Levels are taken one at a time even when two are owed: each one picks a class
// and rolls its hit points.
func (c *Character) PendingLevels() int {
	owed := LevelForXP(c.BasicInfo.ExperiencePoints) - c.BasicInfo.TotalLevel()
	if owed < 0 {
		return 0
	}
	return owed
}

// CanLevelUp reports whether a level is waiting to be taken.
func (c *Character) CanLevelUp() bool { return c.PendingLevels() > 0 }

// LevelUp is the choice a level asks for: which class it goes into, which
// archetype (when one is due), and what the hit die rolled.
type LevelUp struct {
	Class    Class  `json:"class"`
	Subclass string `json:"subclass,omitempty"`

	// HitPointsRolled is the die the player rolled. Zero means they took the
	// PHB's fixed value instead, which is the die's average rounded up.
	HitPointsRolled int `json:"hit_points_rolled,omitempty"`
}

// LevelUpResult is what the level changed, for a player who wants to know.
type LevelUpResult struct {
	Class      Class `json:"class"`
	ClassLevel int   `json:"class_level"`
	TotalLevel int   `json:"total_level"`

	HitPointsGained  int `json:"hit_points_gained"`
	HitPointMaximum  int `json:"hit_point_maximum"`
	ProficiencyBonus int `json:"proficiency_bonus"`

	// Features are what this class level grants, from the progression table.
	Features []string `json:"features,omitempty"`

	// ChooseSubclass reports a level that owes an archetype nobody has chosen,
	// so a client can ask for one. The sheet is legal without it only until
	// ValidateSheet runs.
	ChooseSubclass bool `json:"choose_subclass,omitempty"`

	// LevelsRemaining is how many more levels the experience already earned
	// still owes.
	LevelsRemaining int `json:"levels_remaining"`
}

// LevelUp takes one earned level.
//
// Everything a table decides is derived rather than typed in: hit points from
// the class die and Constitution (plus a hill dwarf's per-level bonus), hit
// dice pools, spell slots, and the proficiencies a class grants -- in full for
// a first class and reduced for a later one, which is what ApplyClassDefaults
// already knows.
func (c *Character) LevelUp(choice LevelUp) (LevelUpResult, error) {
	definition, known := choice.Class.Definition()
	if !known {
		return LevelUpResult{}, Invalid("%q is not a class", choice.Class)
	}
	if !c.CanLevelUp() {
		needed, more := XPToNextLevel(c.BasicInfo.ExperiencePoints)
		if !more {
			return LevelUpResult{}, Invalid("%s is level 20; there is no level above it", c.Name)
		}
		return LevelUpResult{}, Invalid("%s needs %d more experience to level up", c.Name, needed)
	}
	if c.BasicInfo.TotalLevel() >= MaxCharacterLevel {
		return LevelUpResult{}, Invalid("%s is level %d; there is no level above it", c.Name, MaxCharacterLevel)
	}

	// A class the character does not already have is a multiclass, and both
	// the old and the new class have prerequisites to meet.
	existing := -1
	for i, cl := range c.BasicInfo.Classes {
		if cl.Class == choice.Class {
			existing = i
			break
		}
	}
	if existing < 0 && len(c.BasicInfo.Classes) > 0 {
		if !choice.Class.MeetsMulticlassPrerequisites(c.AbilityScores) {
			return LevelUpResult{}, Invalid("%s does not meet the ability requirements to multiclass into %s",
				c.Name, choice.Class)
		}
		first := c.BasicInfo.Classes[0].Class
		if !first.MeetsMulticlassPrerequisites(c.AbilityScores) {
			return LevelUpResult{}, Invalid("%s does not meet the ability requirements of their own %s levels to multiclass",
				c.Name, first)
		}
	}

	// Hit points first, while the old level is still what they were rolled
	// against: the roll is the player's, the arithmetic is the sheet's.
	gained := c.hitPointsForLevel(choice)

	if existing >= 0 {
		c.BasicInfo.Classes[existing].Level++
		if choice.Subclass != "" {
			c.BasicInfo.Classes[existing].Subclass = choice.Subclass
		}
	} else {
		c.BasicInfo.Classes = append(c.BasicInfo.Classes,
			ClassLevel{Class: choice.Class, Subclass: choice.Subclass, Level: 1})
		existing = len(c.BasicInfo.Classes) - 1
	}

	c.CombatStats.HitPoints.Maximum += gained
	c.CombatStats.HitPoints.Current += gained

	// Hit dice, slots and the proficiencies the new class grants.
	c.ApplyClassDefaults()

	classLevel := c.BasicInfo.Classes[existing].Level
	return LevelUpResult{
		Class:            choice.Class,
		ClassLevel:       classLevel,
		TotalLevel:       c.BasicInfo.TotalLevel(),
		HitPointsGained:  gained,
		HitPointMaximum:  c.CombatStats.HitPoints.Maximum,
		ProficiencyBonus: c.ProficiencyBonus(),
		Features:         FeaturesAtLevel(choice.Class, classLevel),
		ChooseSubclass: c.BasicInfo.Classes[existing].Subclass == "" &&
			definition.SubclassLevel > 0 && classLevel >= definition.SubclassLevel,
		LevelsRemaining: c.PendingLevels(),
	}, nil
}

// hitPointsForLevel is what one level adds: the die rolled or its fixed value,
// the Constitution modifier, and any per-level racial bonus. A level always
// gives at least one hit point, however punishing the Constitution.
func (c *Character) hitPointsForLevel(choice LevelUp) int {
	die := choice.Class.HitDie()
	rolled := choice.HitPointsRolled
	switch {
	case rolled < 1:
		rolled = die/2 + 1 // the PHB's fixed value
	case rolled > die:
		rolled = die
	}

	gained := rolled + c.AbilityModifier(AbilityConstitution) +
		c.BasicInfo.Race.BonusHitPointsPerLevel(c.BasicInfo.Subrace)
	if gained < 1 {
		gained = 1
	}
	return gained
}

// XPAward is experience earned by a party and what each member takes from it.
type XPAward struct {
	// Total is what the defeated creatures were worth together.
	Total int `json:"total"`

	// Share is what each character receives. A remainder is dropped rather
	// than handed to whoever is listed first.
	Share int `json:"share"`

	Defeated   []string `json:"defeated,omitempty"`
	Recipients []string `json:"recipients,omitempty"`

	// ReadyToLevel names whoever the payout has just earned a level, which is
	// the part a table actually stops the game for.
	ReadyToLevel []string `json:"ready_to_level,omitempty"`
}

// Summary is the sentence a log entry uses.
func (a XPAward) Summary() string {
	if a.Total == 0 {
		return "no experience was earned"
	}
	text := fmt.Sprintf("%d experience is shared out, %d each", a.Total, a.Share)
	if len(a.ReadyToLevel) > 0 {
		text += fmt.Sprintf("; %s can level up", strings.Join(a.ReadyToLevel, " and "))
	}
	return text
}

// ShareExperience divides what the defeated were worth among the party.
func ShareExperience(worth []int, recipients int) XPAward {
	award := XPAward{}
	for _, xp := range worth {
		award.Total += xp
	}
	if recipients > 0 {
		award.Share = award.Total / recipients
	}
	return award
}
