package models

import (
	"strings"
	"testing"
)

func adventurer(level int) *Character {
	c := &Character{
		Name: "Brakka", Type: CharacterPlayer, CharacterID: "ch1",
		BasicInfo: BasicInfo{
			Race: RaceHuman, Subrace: "standard", Background: BackgroundSoldier,
			Classes:          []ClassLevel{{Class: ClassFighter, Subclass: "champion", Level: level}},
			ExperiencePoints: XPForLevel(level),
		},
		AbilityScores: AbilityScores{Strength: 16, Dexterity: 14, Constitution: 16,
			Intelligence: 10, Wisdom: 12, Charisma: 13},
	}
	c.ApplyClassDefaults()
	c.CombatStats.HitPoints = HitPoints{Current: 12, Maximum: c.ExpectedMaxHitPoints()}
	return c
}

// Experience is earned, and it is what says a level is owed.
func TestExperienceDecidesWhenALevelIsOwed(t *testing.T) {
	c := adventurer(1)
	if c.PendingLevels() != 0 {
		t.Errorf("a fresh level 1 owes %d levels", c.PendingLevels())
	}

	if err := c.AwardXP(300); err != nil {
		t.Fatalf("AwardXP: %v", err)
	}
	if c.BasicInfo.ExperiencePoints != 300 || c.PendingLevels() != 1 || !c.CanLevelUp() {
		t.Errorf("300 experience left %d points and %d levels owed",
			c.BasicInfo.ExperiencePoints, c.PendingLevels())
	}

	// Enough for two levels at once is two levels owed, taken one at a time.
	c.AwardXP(600)
	if c.PendingLevels() != 2 {
		t.Errorf("900 experience owes %d levels, want 2", c.PendingLevels())
	}

	if err := c.AwardXP(-10); err == nil {
		t.Error("experience was taken away")
	}
}

// Levelling up is the sheet's arithmetic, not the player's.
func TestLevellingUpRaisesEverythingTheTablesDecide(t *testing.T) {
	c := adventurer(1)
	c.AwardXP(300)
	before := c.CombatStats.HitPoints

	result, err := c.LevelUp(LevelUp{Class: ClassFighter, HitPointsRolled: 7})
	if err != nil {
		t.Fatalf("LevelUp: %v", err)
	}

	// 7 rolled + 3 Constitution.
	if result.HitPointsGained != 10 {
		t.Errorf("gained %d hit points, want 10", result.HitPointsGained)
	}
	if c.CombatStats.HitPoints.Maximum != before.Maximum+10 || c.CombatStats.HitPoints.Current != before.Current+10 {
		t.Errorf("hit points = %+v, want both raised by 10 from %+v", c.CombatStats.HitPoints, before)
	}
	if c.BasicInfo.TotalLevel() != 2 || result.TotalLevel != 2 || result.ClassLevel != 2 {
		t.Errorf("result = %+v", result)
	}
	if c.ProficiencyBonus() != 2 {
		t.Errorf("proficiency bonus = %d", c.ProficiencyBonus())
	}
	// Hit dice follow the class levels.
	if pool := c.CombatStats.HitDice; len(pool) != 1 || pool[0].Die != 10 || pool[0].Total != 2 {
		t.Errorf("hit dice = %+v, want 2d10", pool)
	}
	// Action Surge arrives at fighter 2, and the result says so.
	if len(result.Features) == 0 || !strings.Contains(strings.Join(result.Features, ", "), "Action Surge") {
		t.Errorf("features = %v, want Action Surge", result.Features)
	}
	if c.PendingLevels() != 0 {
		t.Error("the level was not taken")
	}
}

// No roll, no problem: the fixed value is the class die's average.
func TestLevellingUpWithoutARollTakesTheAverage(t *testing.T) {
	c := adventurer(1)
	c.AwardXP(300)
	result, err := c.LevelUp(LevelUp{Class: ClassFighter})
	if err != nil {
		t.Fatalf("LevelUp: %v", err)
	}
	// d10 averages 6 by the PHB's fixed value, plus 3 Constitution.
	if result.HitPointsGained != 9 {
		t.Errorf("gained %d hit points, want 9", result.HitPointsGained)
	}
}

// A wizard's slots arrive with the level.
func TestLevellingACasterGrantsTheNewSlots(t *testing.T) {
	c := adventurer(1)
	c.BasicInfo.Classes = []ClassLevel{{Class: ClassWizard, Level: 2}}
	c.BasicInfo.ExperiencePoints = XPForLevel(3)
	c.ApplyClassDefaults()
	before := len(c.Spells.Slots)

	if _, err := c.LevelUp(LevelUp{Class: ClassWizard, Subclass: "evocation"}); err != nil {
		t.Fatalf("LevelUp: %v", err)
	}
	if len(c.Spells.Slots) <= before {
		t.Errorf("slots = %+v, want second-level slots at wizard 3", c.Spells.Slots)
	}
	if c.BasicInfo.Classes[0].Subclass != "evocation" {
		t.Error("the chosen archetype was not recorded")
	}
}

// The sheet says when an archetype is due, so a client can ask for one.
func TestALevelThatOwesASubclassSaysSo(t *testing.T) {
	c := adventurer(2)
	c.BasicInfo.Classes[0].Subclass = ""
	c.BasicInfo.ExperiencePoints = XPForLevel(3)

	result, err := c.LevelUp(LevelUp{Class: ClassFighter})
	if err != nil {
		t.Fatalf("LevelUp: %v", err)
	}
	if !result.ChooseSubclass {
		t.Error("fighter 3 did not ask for an archetype")
	}
}

// Levelling without the experience for it is refused.
func TestLevellingWithoutTheExperienceIsRefused(t *testing.T) {
	c := adventurer(1)
	if _, err := c.LevelUp(LevelUp{Class: ClassFighter}); err == nil {
		t.Fatal("a level 1 character with 0 experience levelled")
	}
	if c.BasicInfo.TotalLevel() != 1 {
		t.Error("the refused level was taken anyway")
	}
}

// Twentieth is the top, whatever the experience says.
func TestTwentiethLevelIsTheCeiling(t *testing.T) {
	c := adventurer(20)
	c.BasicInfo.ExperiencePoints = 500000
	if _, err := c.LevelUp(LevelUp{Class: ClassFighter}); err == nil {
		t.Error("a level 20 character took a 21st level")
	}
}

// Multiclassing needs the scores for both classes.
func TestMulticlassingChecksThePrerequisites(t *testing.T) {
	c := adventurer(1)
	c.AwardXP(300)
	c.AbilityScores.Intelligence = 9

	if _, err := c.LevelUp(LevelUp{Class: ClassWizard}); err == nil {
		t.Fatal("a fighter with Intelligence 9 multiclassed into wizard")
	}
	if len(c.BasicInfo.Classes) != 1 {
		t.Error("the refused class was added anyway")
	}

	c.AbilityScores.Intelligence = 13
	result, err := c.LevelUp(LevelUp{Class: ClassWizard, HitPointsRolled: 4})
	if err != nil {
		t.Fatalf("LevelUp: %v", err)
	}
	if result.ClassLevel != 1 || result.TotalLevel != 2 || len(c.BasicInfo.Classes) != 2 {
		t.Errorf("result = %+v, classes = %+v", result, c.BasicInfo.Classes)
	}
	// A second class brings the reduced proficiency set, not the full one.
	if pool := c.CombatStats.HitDice; len(pool) != 2 {
		t.Errorf("hit dice = %+v, want a d10 pool and a d6 pool", pool)
	}
}

// An unknown class is not a class.
func TestLevellingIntoSomethingThatIsNotAClassIsRefused(t *testing.T) {
	c := adventurer(1)
	c.AwardXP(300)
	if _, err := c.LevelUp(LevelUp{Class: Class("bard-barian")}); err == nil {
		t.Error("an invented class was taken")
	}
}

// The party's share of a defeated monster.
func TestExperienceForDefeatedMonstersIsSharedOut(t *testing.T) {
	award := ShareExperience([]int{200, 200, 50}, 3)
	if award.Total != 450 || award.Share != 150 {
		t.Errorf("award = %+v, want 450 shared three ways", award)
	}

	// A remainder is dropped rather than invented.
	if got := ShareExperience([]int{100}, 3); got.Share != 33 || got.Total != 100 {
		t.Errorf("award = %+v, want 33 each of 100", got)
	}
	if got := ShareExperience([]int{100}, 0); got.Total != 100 || got.Share != 0 {
		t.Errorf("award with nobody to share it = %+v", got)
	}
}
