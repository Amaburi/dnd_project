package models

import (
	"strings"
	"testing"
)

func holdPersonOn(source string) ConditionEffect {
	return ConditionEffect{
		Condition: ConditionParalyzed, Source: "Hold Person", SourceID: source,
		DC: 15, SaveAbility: AbilityWisdom, RepeatSave: true, Concentration: true,
	}
}

// An effect is a condition that remembers where it came from and how it ends.
func TestAddingAnEffectAppliesItsCondition(t *testing.T) {
	c := fresh()
	if applied := c.AddEffect(holdPersonOn("wizard")); !applied {
		t.Fatal("the effect did not apply")
	}
	if !c.HasCondition(ConditionParalyzed) {
		t.Error("the condition was not applied")
	}
	if len(c.Effects) != 1 {
		t.Errorf("%d effects recorded, want one", len(c.Effects))
	}

	// Immunity is honoured, and an effect that did not take is not recorded.
	immune := fresh()
	immune.ConditionImmunities = []Condition{ConditionParalyzed}
	if immune.AddEffect(holdPersonOn("wizard")) {
		t.Error("an immune creature was paralysed")
	}
	if len(immune.Effects) != 0 || immune.HasCondition(ConditionParalyzed) {
		t.Error("an effect that did not take was recorded")
	}
}

// Ending one source of a condition must not end another: a creature paralysed
// by two casters is still paralysed when one save succeeds.
func TestEndingAnEffectKeepsAConditionAnotherSourceImposes(t *testing.T) {
	c := fresh()
	c.AddEffect(holdPersonOn("wizard"))
	c.AddEffect(holdPersonOn("cleric"))

	c.EndEffectsFrom("Hold Person", "wizard")
	if !c.HasCondition(ConditionParalyzed) {
		t.Error("ending the wizard's Hold Person ended the cleric's too")
	}

	c.EndEffectsFrom("Hold Person", "cleric")
	if c.HasCondition(ConditionParalyzed) {
		t.Error("the creature is still paralysed with no source left")
	}
}

// A spell that imposes two conditions ends both together.
func TestEndingASpellEndsEveryConditionItImposed(t *testing.T) {
	c := fresh()
	for _, cond := range []Condition{ConditionCharmed, ConditionIncapacitated} {
		c.AddEffect(ConditionEffect{Condition: cond, Source: "Hypnotic Pattern", SourceID: "bard",
			EndsOnDamage: true, SpeedZero: true, Concentration: true})
	}
	c.EndEffectsFrom("Hypnotic Pattern", "bard")
	if c.HasCondition(ConditionCharmed) || c.HasCondition(ConditionIncapacitated) {
		t.Errorf("conditions survived the spell ending: %v", c.Conditions)
	}
}

// Hypnotic Pattern ends if the creature takes any damage -- and damage it is
// immune to is not damage taken.
func TestDamageEndsEffectsThatEndOnDamage(t *testing.T) {
	c := fresh()
	c.AddEffect(ConditionEffect{Condition: ConditionCharmed, Source: "Hypnotic Pattern",
		SourceID: "bard", EndsOnDamage: true})
	held := holdPersonOn("wizard")
	c.AddEffect(held)

	c.Affinities = DamageAffinities{Immunities: []DamageType{DamageFire}}
	c.TakeDamage(10, DamageFire, false)
	if !c.HasCondition(ConditionCharmed) {
		t.Error("fire the creature is immune to woke it from the pattern")
	}

	c.TakeDamage(3, DamageSlashing, false)
	if c.HasCondition(ConditionCharmed) {
		t.Error("taking damage did not end Hypnotic Pattern")
	}
	// Hold Person does not end on damage.
	if !c.HasCondition(ConditionParalyzed) {
		t.Error("damage ended Hold Person, which it should not")
	}
}

// Speed 0 without a condition that says so: Hypnotic Pattern.
func TestASpeedZeroEffectStopsMovement(t *testing.T) {
	c := fresh()
	c.AddEffect(ConditionEffect{Condition: ConditionCharmed, Source: "Hypnotic Pattern",
		SourceID: "bard", SpeedZero: true})
	if ok, _ := c.CanMove(); ok {
		t.Error("a creature at speed 0 moved")
	}
}

// Standing up from prone costs half your speed, and you cannot do it at speed 0.
func TestStandingUpCostsHalfYourSpeed(t *testing.T) {
	c := fresh()
	c.Conditions = []Condition{ConditionProne}

	if err := c.StandUp(); err != nil {
		t.Fatalf("StandUp: %v", err)
	}
	if c.HasCondition(ConditionProne) {
		t.Error("still prone after standing")
	}
	if c.MovementRemaining != 15 {
		t.Errorf("movement left = %d, want 15 of 30", c.MovementRemaining)
	}

	if err := c.StandUp(); err == nil {
		t.Error("a creature that is not prone stood up")
	}

	held := fresh()
	held.Conditions = []Condition{ConditionProne, ConditionGrappled}
	if err := held.StandUp(); err == nil {
		t.Error("a grappled creature, speed 0, stood up")
	}

	tired := fresh()
	tired.Conditions = []Condition{ConditionProne}
	tired.MovementRemaining = 10
	if err := tired.StandUp(); err == nil {
		t.Error("a creature with 10 feet left stood up, which costs 15")
	}
}

// A grapple ends if the grappler is incapacitated or gone.
func TestAGrappleEndsWhenTheGrapplerCannotHold(t *testing.T) {
	c := fresh()
	c.AddEffect(ConditionEffect{Condition: ConditionGrappled, Source: GrappleSource,
		SourceID: "orc", EscapeGrapple: true})

	c.SweepEffects(func(sourceID string) bool { return true })
	if !c.HasCondition(ConditionGrappled) {
		t.Fatal("a grapple ended while the grappler could still hold")
	}

	c.SweepEffects(func(sourceID string) bool { return sourceID != "orc" })
	if c.HasCondition(ConditionGrappled) {
		t.Error("the grapple survived the grappler being unable to hold")
	}
}

// The catalogue says how each condition ends, and it matches the spell text.
func TestSpellsDeclareHowTheirEffectsEnd(t *testing.T) {
	get := func(name string) SpellDefinition {
		def, ok := SpellByName(name)
		if !ok {
			t.Fatalf("%s is missing", name)
		}
		return def
	}

	hold := get("Hold Person")
	if !hold.Effect.RepeatSave || !hold.HumanoidOnly {
		t.Errorf("Hold Person: repeat=%v humanoidOnly=%v", hold.Effect.RepeatSave, hold.HumanoidOnly)
	}

	for _, name := range []string{"Web", "Entangle"} {
		if def := get(name); def.Effect.EscapeAbility != AbilityStrength || def.Effect.RepeatSave {
			t.Errorf("%s ends by a Strength check with an action, not a repeat save: %+v", name, def.Effect)
		}
	}

	pattern := get("Hypnotic Pattern")
	if len(pattern.Effect.AlsoImposes) != 1 || pattern.Effect.AlsoImposes[0] != ConditionIncapacitated {
		t.Errorf("Hypnotic Pattern also imposes %v, want incapacitated", pattern.Effect.AlsoImposes)
	}
	if !pattern.Effect.EndsOnDamage || !pattern.Effect.SpeedZero {
		t.Errorf("Hypnotic Pattern: %+v", pattern.Effect)
	}

	ray := get("Ray of Sickness")
	if ray.Effect.HitSaveAbility != AbilityConstitution || !ray.Effect.EndsAtCasterTurnEnd {
		t.Errorf("Ray of Sickness: %+v", ray.Effect)
	}

	charm := get("Charm Person")
	if !charm.Effect.EndsOnDamage || !charm.SaveAdvantageInCombat || !charm.HumanoidOnly || charm.Concentration {
		t.Errorf("Charm Person: %+v humanoid=%v adv=%v conc=%v",
			charm.Effect, charm.HumanoidOnly, charm.SaveAdvantageInCombat, charm.Concentration)
	}

	if !get("Suggestion").Effect.EndsOnDamage {
		t.Error("Suggestion should end when the target is damaged")
	}
	if !get("Fear").Effect.CompelsFlight {
		t.Error("Fear should compel the creature to flee")
	}
}

func TestSpellEffectValidation(t *testing.T) {
	base, _ := SpellByName("Hold Person")
	cases := map[string]func(*SpellDefinition){
		"an invented extra condition": func(s *SpellDefinition) { s.Effect.AlsoImposes = []Condition{"sleepy"} },
		"an invented escape ability":  func(s *SpellDefinition) { s.Effect.EscapeAbility = "luck" },
		"a hit save on a save spell":  func(s *SpellDefinition) { s.Effect.HitSaveAbility = AbilityConstitution },
		"an effect with no condition": func(s *SpellDefinition) { s.Condition = ""; s.Effect.RepeatSave = true },
	}
	for name, mutate := range cases {
		def := base
		def.Effect.AlsoImposes = append([]Condition(nil), base.Effect.AlsoImposes...)
		mutate(&def)
		if err := def.Validate(); err == nil {
			t.Errorf("%s was accepted", name)
		}
	}
}

// The wolf's trip is on the bite, and the statblock has to say so in a form a
// roll can read.
func TestTheWolfBiteKnocksProne(t *testing.T) {
	for _, m := range SRDMonsters() {
		if m.MonsterID != "srd_wolf" && m.MonsterID != "srd_dire_wolf" {
			continue
		}
		bite, ok := m.Action("Bite")
		if !ok {
			t.Fatalf("%s has no bite", m.Name)
		}
		if bite.SaveCondition != ConditionProne || bite.SaveAbility != AbilityStrength || bite.SaveDC == 0 {
			t.Errorf("%s bite: save %d %s -> %q", m.Name, bite.SaveDC, bite.SaveAbility, bite.SaveCondition)
		}
		if err := m.Validate(); err != nil {
			t.Errorf("%s no longer validates: %v", m.Name, err)
		}
	}

	// A rider condition with no save to resist it cannot mean anything.
	broken := MonsterAction{Name: "Bite", SaveCondition: ConditionProne}
	if err := broken.ValidateRider(); err == nil || !strings.Contains(err.Error(), "save") {
		t.Errorf("a rider with no save was accepted: %v", err)
	}
}

func encounterOf(ids ...string) *CombatEncounter {
	enc := &CombatEncounter{}
	for _, id := range ids {
		c := fresh()
		c.CombatantID, c.Name = id, id
		enc.Combatants = append(enc.Combatants, *c)
	}
	return enc
}

// A landed spell becomes one effect per condition, each carrying the spell's
// way of ending.
func TestASpellBuildsItsEffects(t *testing.T) {
	pattern, _ := SpellByName("Hypnotic Pattern")
	effects := pattern.EffectsOn("bard", 14, TurnStamp{Round: 2, Turn: 1})
	if len(effects) != 2 {
		t.Fatalf("%d effects, want charmed and incapacitated", len(effects))
	}
	for _, e := range effects {
		if !e.EndsOnDamage || !e.SpeedZero || !e.Concentration || e.DC != 14 ||
			e.SourceID != "bard" || e.Source != "Hypnotic Pattern" || e.AppliedAt.Round != 2 {
			t.Errorf("effect built wrong: %+v", e)
		}
	}

	ray, _ := SpellByName("Ray of Sickness")
	sick := ray.EffectsOn("wizard", 13, TurnStamp{Round: 1})
	if len(sick) != 1 || sick[0].SaveAbility != AbilityConstitution || !sick[0].EndsAtSourceTurnEnd || sick[0].Concentration {
		t.Errorf("Ray of Sickness effect: %+v", sick)
	}

	fire, _ := SpellByName("Fire Bolt")
	if got := fire.EffectsOn("wizard", 13, TurnStamp{}); got != nil {
		t.Errorf("a spell with no condition built effects: %+v", got)
	}
}

// Breaking concentration lifts the spell from everyone it touched and from
// nothing else.
func TestLiftingASpellEndsItsEffectsAcrossTheEncounter(t *testing.T) {
	enc := encounterOf("goblin", "orc", "kobold", "legacy")
	pattern, _ := SpellByName("Hypnotic Pattern")
	for _, e := range pattern.EffectsOn("bard", 14, TurnStamp{Round: 1}) {
		enc.Combatant("goblin").AddEffect(e)
	}
	enc.Combatant("orc").AddEffect(holdPersonOn("wizard"))
	// The kobold is charmed by someone else's spell, and is listed as a target
	// of the bard's anyway: an effect backs it, so it stays.
	enc.Combatant("kobold").AddEffect(ConditionEffect{Condition: ConditionCharmed, Source: "Charm Person", SourceID: "sorcerer"})
	// An encounter saved before effects existed: the condition, no record.
	enc.Combatant("legacy").Conditions = []Condition{ConditionCharmed}

	ended := enc.LiftSpell("bard", Concentration{
		Spell: "Hypnotic Pattern", Condition: ConditionCharmed,
		Targets: []string{"goblin", "kobold", "legacy"},
	})

	goblin := enc.Combatant("goblin")
	if goblin.HasCondition(ConditionCharmed) || goblin.HasCondition(ConditionIncapacitated) || len(goblin.Effects) != 0 {
		t.Errorf("the goblin is still under the pattern: %v %v", goblin.Conditions, goblin.Effects)
	}
	if !enc.Combatant("orc").HasCondition(ConditionParalyzed) {
		t.Error("lifting the bard's spell freed the wizard's victim")
	}
	if !enc.Combatant("kobold").HasCondition(ConditionCharmed) {
		t.Error("lifting the bard's spell ended the sorcerer's charm")
	}
	if enc.Combatant("legacy").HasCondition(ConditionCharmed) {
		t.Error("a condition recorded before effects existed was stranded")
	}
	if len(ended) != 3 {
		t.Errorf("%d endings reported, want the goblin's two and the older record", len(ended))
	}
}

func TestAnEncounterSweepEndsGrapplesOfFallenGrapplers(t *testing.T) {
	enc := encounterOf("orc", "hero")
	enc.Combatant("hero").AddEffect(ConditionEffect{
		Condition: ConditionGrappled, Source: GrappleSource, SourceID: "orc", EscapeGrapple: true,
	})

	if ended := enc.SweepEffects(); len(ended) != 0 {
		t.Fatalf("a sweep ended a grapple the orc still holds: %+v", ended)
	}

	enc.Combatant("orc").Conditions = []Condition{ConditionStunned}
	ended := enc.SweepEffects()
	if len(ended) != 1 || enc.Combatant("hero").HasCondition(ConditionGrappled) {
		t.Errorf("a stunned grappler kept hold: ended %+v, conditions %v", ended, enc.Combatant("hero").Conditions)
	}

	// A grappler who is not in the fight at all holds no one either.
	enc.Combatant("hero").AddEffect(ConditionEffect{Condition: ConditionGrappled, Source: GrappleSource, SourceID: "ghost"})
	if enc.SweepEffects(); enc.Combatant("hero").HasCondition(ConditionGrappled) {
		t.Error("a grapple by a creature not in the encounter survived")
	}
}

// Casting the same spell on the same creature again refreshes the effect.
func TestRefreshingAnEffectDoesNotStackIt(t *testing.T) {
	c := fresh()
	c.AddEffect(holdPersonOn("wizard"))
	again := holdPersonOn("wizard")
	again.DC = 17
	c.AddEffect(again)
	if len(c.Effects) != 1 || c.Effects[0].DC != 17 {
		t.Errorf("recasting stacked or did not refresh: %+v", c.Effects)
	}
	c.EndEffectsFrom("hold person", "wizard")
	if c.HasCondition(ConditionParalyzed) {
		t.Error("a refreshed effect needed ending twice")
	}
}

// Saving throws read the creature's own state, as attacks already did.
func TestSaveModeReadsTheCreaturesState(t *testing.T) {
	tired := fresh()
	tired.Exhaustion = 3
	if got := tired.SaveMode(AbilityWisdom); got != RollDisadvantage {
		t.Errorf("exhaustion 3 save mode = %s, want disadvantage", got)
	}

	webbed := fresh()
	webbed.Conditions = []Condition{ConditionRestrained}
	if got := webbed.SaveMode(AbilityDexterity); got != RollDisadvantage {
		t.Errorf("restrained Dexterity save = %s, want disadvantage", got)
	}
	if got := webbed.SaveMode(AbilityWisdom); got != RollNormal {
		t.Errorf("restrained Wisdom save = %s, want normal", got)
	}

	// Dodge grants advantage on Dexterity saves -- lost at speed 0.
	dodging := fresh()
	dodging.Dodging = true
	if got := dodging.SaveMode(AbilityDexterity); got != RollAdvantage {
		t.Errorf("dodging Dexterity save = %s, want advantage", got)
	}
	dodging.Conditions = []Condition{ConditionGrappled}
	if got := dodging.SaveMode(AbilityDexterity); got != RollNormal {
		t.Errorf("a grappled dodger kept the benefit: %s", got)
	}
}

// A raw Strength check -- tearing free of a web -- is hampered by poison and
// fear exactly as a skill check is.
func TestAbilityChecksReadPoisonAndFear(t *testing.T) {
	c := &Character{Name: "Brakka", Conditions: []Condition{ConditionPoisoned}}
	if got := c.AbilityCheckRollMode(); got != RollDisadvantage {
		t.Errorf("poisoned ability check = %s, want disadvantage", got)
	}
	if got := (&Character{Name: "Brakka"}).AbilityCheckRollMode(); got != RollNormal {
		t.Errorf("an unhampered ability check = %s", got)
	}
}

// Hold Person asks what a creature is, so the combatant has to know.
func TestCreatureTypeReachesTheCombatant(t *testing.T) {
	for _, m := range SRDMonsters() {
		if m.MonsterID != "srd_wolf" {
			continue
		}
		if got := m.ToCombatant("w").CreatureType; got != "beast" {
			t.Errorf("wolf creature type = %q", got)
		}
	}
	hero := &Character{Name: "Hero", CharacterID: "h"}
	if got := hero.ToCombatant("h").CreatureType; got != CreatureHumanoid {
		t.Errorf("a player character is %q, want humanoid", got)
	}
}

// Web and a grapple can be escaped with an action; Hold Person cannot.
func TestOnlySomeEffectsCanBeEscaped(t *testing.T) {
	c := fresh()
	c.AddEffect(holdPersonOn("wizard"))
	if got := c.Escapable(); len(got) != 0 {
		t.Errorf("Hold Person offered an escape: %+v", got)
	}

	c.AddEffect(ConditionEffect{Condition: ConditionGrappled, Source: GrappleSource, SourceID: "orc", EscapeGrapple: true})
	c.AddEffect(ConditionEffect{Condition: ConditionRestrained, Source: "Web", SourceID: "wizard", DC: 14, EscapeAbility: AbilityStrength})
	got := c.Escapable()
	if len(got) != 2 || got[0].Condition != ConditionRestrained {
		t.Errorf("escapable = %+v, want the web first (restrained is the worse), then the grapple", got)
	}
}

func TestAGrappleRiderNeedsAnAttack(t *testing.T) {
	grab := MonsterAction{Name: "Tentacle", GrappleEscapeDC: 13}
	if err := grab.ValidateRider(); err == nil {
		t.Error("a grapple rider on something that is not an attack was accepted")
	}
	grab.AttackBonus = intPointer(5)
	if err := grab.ValidateRider(); err != nil {
		t.Errorf("a grapple rider on an attack was refused: %v", err)
	}
}

func intPointer(n int) *int { return &n }

func TestRiderValidationRefusesWhatCannotMeanAnything(t *testing.T) {
	both := MonsterAction{Name: "Bite", AttackBonus: intPointer(4), GrappleEscapeDC: 12,
		SaveDC: 11, SaveAbility: AbilityStrength, SaveCondition: ConditionProne}
	if err := both.ValidateRider(); err == nil {
		t.Error("two riders on one action were accepted")
	}
	repeats := MonsterAction{Name: "Claw", AttackBonus: intPointer(4), SaveRepeats: true}
	if err := repeats.ValidateRider(); err == nil {
		t.Error("a repeated save with nothing to save against was accepted")
	}
}

// "Until your next turn" and "until the end of your next turn" are a whole turn
// apart, and Sunbeam means the first.
func TestAnEffectCanEndWhenItsSourcesTurnBegins(t *testing.T) {
	enc := encounterOf("wizard", "goblin")
	sunbeam, _ := SpellByName("Sunbeam")
	for _, e := range sunbeam.EffectsOn("wizard", 15, TurnStamp{Round: 1, Turn: 0}) {
		enc.Combatant("goblin").AddEffect(e)
	}
	if !enc.Combatant("goblin").HasCondition(ConditionBlinded) {
		t.Fatal("the goblin was not blinded")
	}

	// Its own turn beginning changes nothing.
	enc.CombatState = CombatState{Round: 1, Turn: 1}
	enc.ExpireAtTurnStart("goblin", enc.CombatState.Stamp())
	if !enc.Combatant("goblin").HasCondition(ConditionBlinded) {
		t.Error("the victim's own turn ended the blindness")
	}

	// The end of the caster's next turn is too late: it ends when that turn
	// begins.
	enc.CombatState = CombatState{Round: 2, Turn: 0}
	ended := enc.ExpireAtTurnStart("wizard", enc.CombatState.Stamp())
	if enc.Combatant("goblin").HasCondition(ConditionBlinded) || len(ended) != 1 {
		t.Errorf("the blindness outlasted the caster's next turn: %+v", ended)
	}
}
