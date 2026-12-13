package models

import "testing"

// The table stopped at third level, so a level 7 wizard's best spells were
// unresolvable and fell through to narration.
func TestTheTableReachesNinthLevel(t *testing.T) {
	counts := map[int]int{}
	for _, def := range SpellTable {
		counts[def.Level]++
	}
	for level := 4; level <= 9; level++ {
		if counts[level] == 0 {
			t.Errorf("no spells of level %d", level)
		}
	}
}

// Damage, and how it grows with the slot. Wrong numbers here are invisible, so
// they are pinned.
func TestHighLevelDamageAndUpcasting(t *testing.T) {
	cases := []struct {
		name       string
		slot       int
		dice       string
		half       bool
		damageType DamageType
	}{
		{"Blight", 4, "8d8", true, DamageNecrotic},
		{"Blight", 6, "10d8", true, DamageNecrotic},
		{"Cone of Cold", 5, "8d8", true, DamageCold},
		{"Cone of Cold", 7, "10d8", true, DamageCold},
		{"Cloudkill", 5, "5d8", true, DamagePoison},
		{"Insect Plague", 5, "4d10", true, DamagePiercing},
		{"Circle of Death", 6, "8d6", true, DamageNecrotic},
		{"Circle of Death", 8, "12d6", true, DamageNecrotic},
		// Disintegrate is the one that does not halve: dust or nothing.
		{"Disintegrate", 6, "10d6+40", false, DamageForce},
		{"Disintegrate", 7, "13d6+40", false, DamageForce},
		{"Sunbeam", 6, "6d8", true, DamageRadiant},
		{"Finger of Death", 7, "7d8+30", true, DamageNecrotic},
		{"Fire Storm", 7, "7d10", true, DamageFire},
		{"Sunburst", 8, "12d6", true, DamageRadiant},
		{"Incendiary Cloud", 8, "10d8", true, DamageFire},
	}
	for _, c := range cases {
		def := spell(t, c.name)
		if got := def.DamageAt(c.slot, 10).String(); got != c.dice {
			t.Errorf("%s at slot %d deals %s, want %s", c.name, c.slot, got, c.dice)
		}
		if def.HalfOnSave != c.half {
			t.Errorf("%s halves on a save = %v, want %v", c.name, def.HalfOnSave, c.half)
		}
		if def.DamageType != c.damageType {
			t.Errorf("%s deals %s damage", c.name, def.DamageType)
		}
	}
}

// Heal restores a flat 70, and ten more for every level above sixth.
func TestHealRestoresAFlatSeventy(t *testing.T) {
	def := spell(t, "Heal")
	if got := def.HealingAt(6).String(); got != "70" {
		t.Errorf("Heal restores %s, want 70", got)
	}
	if got := def.HealingAt(8).String(); got != "90" {
		t.Errorf("Heal at eighth restores %s, want 90", got)
	}
	if def.AddsAbilityModifier {
		t.Error("Heal adds the caster's modifier, which it does not")
	}
}

// Hold Monster holds anything except the undead, and the victim saves again at
// the end of each of its turns.
func TestHoldMonsterHoldsAnythingButTheUndead(t *testing.T) {
	def := spell(t, "Hold Monster")
	if def.HumanoidOnly {
		t.Error("Hold Monster is limited to humanoids")
	}
	if len(def.ExcludesTypes) != 1 || def.ExcludesTypes[0] != "undead" {
		t.Errorf("excludes %v, want undead", def.ExcludesTypes)
	}
	if !def.Effect.RepeatSave || def.Condition != ConditionParalyzed || !def.Concentration {
		t.Errorf("Hold Monster = %+v", def)
	}
}

// Two spells that blind, and they end differently: Sunbeam until the caster's
// next turn, Sunburst on a save the victim repeats.
func TestTheBlindingSpellsEndDifferently(t *testing.T) {
	// "Blinded until your next turn" -- its beginning, not its end.
	sunbeam := spell(t, "Sunbeam")
	if sunbeam.Condition != ConditionBlinded || !sunbeam.Effect.EndsAtCasterTurnStart ||
		sunbeam.Effect.EndsAtCasterTurnEnd || sunbeam.Effect.RepeatSave {
		t.Errorf("Sunbeam = %+v", sunbeam.Effect)
	}
	sunburst := spell(t, "Sunburst")
	if sunburst.Condition != ConditionBlinded || !sunburst.Effect.RepeatSave || sunburst.Effect.EndsAtCasterTurnEnd {
		t.Errorf("Sunburst = %+v", sunburst.Effect)
	}
}

// Black tentacles restrain, and a creature tears free with Strength or
// Dexterity -- whichever serves it better.
func TestBlackTentaclesAreEscapedWithEitherArmOrAnkle(t *testing.T) {
	def := spell(t, "Evard's Black Tentacles")
	if def.Condition != ConditionRestrained || !def.Concentration {
		t.Errorf("Evard's Black Tentacles = %+v", def)
	}
	if def.Effect.EscapeAbility != AbilityStrength || def.Effect.EscapeAbilityAlt != AbilityDexterity {
		t.Errorf("escape = %s or %s", def.Effect.EscapeAbility, def.Effect.EscapeAbilityAlt)
	}
	effects := def.EffectsOn("wizard", 16, TurnStamp{Round: 1})
	if len(effects) != 1 || effects[0].EscapeAbilityAlt != AbilityDexterity || effects[0].DC != 16 {
		t.Errorf("effect built = %+v", effects)
	}
}

// Greater Invisibility is the condition, not a description of one.
func TestGreaterInvisibilityAppliesTheCondition(t *testing.T) {
	def := spell(t, "Greater Invisibility")
	if def.Condition != ConditionInvisible || !def.Concentration || def.Resolution != SpellResolutionAuto {
		t.Errorf("Greater Invisibility = %+v", def)
	}
}

// Slots exist for every level the table now reaches, or the spells could never
// be cast.
func TestAFullCasterHasSlotsForNinthLevelSpells(t *testing.T) {
	c := &Character{
		BasicInfo:     BasicInfo{Race: RaceHuman, Subrace: "standard", Classes: []ClassLevel{{Class: ClassWizard, Subclass: "evocation", Level: 17}}},
		AbilityScores: AbilityScores{Intelligence: 20},
	}
	c.ApplyClassDefaults()
	for level := 4; level <= 9; level++ {
		if c.Spells.AvailableSlots(level) < 1 {
			t.Errorf("a wizard 17 has no level %d slots", level)
		}
	}
}
