package rules

import (
	"strings"
	"testing"

	"github.com/dnd-campaign/manager/internal/domain/models"
)

// A caster's spell save DC in these tests: 8 + proficiency 3 + Intelligence 4.
const wizardDC = 15

func humanoid(ac, hp int) *models.Combatant {
	c := dummy(ac, hp)
	c.CreatureType = models.CreatureHumanoid
	return c
}

func fixedSave(modifier int) func(models.Ability) int {
	return func(models.Ability) int { return modifier }
}

// Hold Person holds people. A wolf is not one, and the refusal costs nothing.
func TestHoldPersonAffectsOnlyHumanoids(t *testing.T) {
	c := caster()
	wolf := dummy(13, 11)
	wolf.CreatureType = "beast"
	before := c.Spells.AvailableSlots(2)

	_, err := scripted(1).CastSpellVersusSaveWith(c, def(t, "Hold Person"), 2, wolf, 0, CastOptions{})
	if err == nil || !strings.Contains(err.Error(), "humanoid") {
		t.Fatalf("Hold Person on a beast: err = %v, want a refusal naming humanoids", err)
	}
	if c.Spells.AvailableSlots(2) != before {
		t.Error("a refused cast spent its slot")
	}
	if wolf.HasCondition(models.ConditionParalyzed) {
		t.Error("the wolf is paralysed anyway")
	}

	// A creature of unknown type is not refused: encounters saved before types
	// were recorded have none.
	if _, err := scripted(1).CastSpellVersusSaveWith(c, def(t, "Hold Person"), 2, dummy(13, 11), 0, CastOptions{}); err != nil {
		t.Errorf("a creature of unknown type was refused: %v", err)
	}
}

// A landed spell records who cast it, when, and how it ends.
func TestALandedSpellRecordsHowItEnds(t *testing.T) {
	c := caster()
	target := humanoid(12, 30)
	now := models.TurnStamp{Round: 2, Turn: 1}

	result, err := scripted(1).CastSpellVersusSaveWith(c, def(t, "Hold Person"), 2, target, 0,
		CastOptions{CasterID: "cb-wizard", Now: now})
	if err != nil {
		t.Fatalf("cast: %v", err)
	}
	if !result.ConditionApplied || len(result.Effects) != 1 {
		t.Fatalf("result = %+v, want one effect applied", result)
	}
	if len(target.Effects) != 1 {
		t.Fatalf("target effects = %+v", target.Effects)
	}
	e := target.Effects[0]
	if e.SourceID != "cb-wizard" || e.Source != "Hold Person" || e.DC != wizardDC ||
		e.SaveAbility != models.AbilityWisdom || !e.RepeatSave || !e.Concentration || e.AppliedAt != now {
		t.Errorf("effect = %+v", e)
	}
}

func TestHypnoticPatternIncapacitatesAndRoots(t *testing.T) {
	c := caster()
	target := dummy(12, 30)

	if _, err := scripted(1).CastSpellVersusSaveWith(c, def(t, "Hypnotic Pattern"), 3, target, 0, CastOptions{CasterID: "bard"}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	if ok, _ := target.CanAct(); ok {
		t.Error("a creature in the pattern can act")
	}
	if ok, _ := target.CanMove(); ok {
		t.Error("a creature in the pattern can move")
	}

	// Immune to charm, it is not caught at all -- the incapacitation is only
	// "while charmed by this spell".
	immune := dummy(12, 30)
	immune.ConditionImmunities = []models.Condition{models.ConditionCharmed}
	if _, err := scripted(1).CastSpellVersusSaveWith(c, def(t, "Hypnotic Pattern"), 3, immune, 0, CastOptions{CasterID: "bard"}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	if immune.HasCondition(models.ConditionIncapacitated) || len(immune.Effects) != 0 {
		t.Errorf("a creature immune to charm was caught: %v %+v", immune.Conditions, immune.Effects)
	}
}

// Ray of Sickness: the hit deals damage, and a failed Constitution save on top
// of it poisons.
func TestRayOfSicknessPoisonsOnlyOnAFailedSave(t *testing.T) {
	// Attack 15 hits AC 10; damage 4 + 4; the save rolls 2 - 5.
	c := caster()
	target := dummy(10, 40)
	result, err := scripted(15, 4, 4, 2).CastSpellWith(c, def(t, "Ray of Sickness"), 1, target,
		CastOptions{CasterID: "cb-wizard", TargetSave: fixedSave(-5), Now: models.TurnStamp{Round: 1}})
	if err != nil {
		t.Fatalf("cast: %v", err)
	}
	if result.Hits != 1 || result.HitSave == nil || result.HitSave.Succeeded() {
		t.Fatalf("result = %+v, want a hit and a failed save", result)
	}
	if !target.HasCondition(models.ConditionPoisoned) || !target.Effects[0].EndsAtSourceTurnEnd {
		t.Errorf("the target is not poisoned until the caster's turn ends: %+v", target.Effects)
	}
	if facts := result.Facts(); facts["save_ability"] != "constitution" || facts["condition"] != "poisoned" {
		t.Errorf("facts do not report the save on the hit: %v", facts)
	}

	// The same hit with a made save: damage, no poison.
	c = caster()
	saved := dummy(10, 40)
	result, err = scripted(15, 4, 4, 20).CastSpellWith(c, def(t, "Ray of Sickness"), 1, saved,
		CastOptions{TargetSave: fixedSave(0)})
	if err != nil {
		t.Fatalf("cast: %v", err)
	}
	if result.Damage == nil || result.Damage.Dealt != 8 || saved.HasCondition(models.ConditionPoisoned) {
		t.Errorf("a made save still poisoned, or the damage was lost: %+v", result)
	}

	// Without the target's save the cast cannot be resolved, and is refused
	// before anything is spent.
	c = caster()
	before := c.Spells.AvailableSlots(1)
	if _, err := scripted(15).CastSpellWith(c, def(t, "Ray of Sickness"), 1, dummy(10, 40), CastOptions{}); err == nil {
		t.Error("Ray of Sickness resolved with no saving throw for its target")
	}
	if c.Spells.AvailableSlots(1) != before {
		t.Error("the refused cast spent a slot")
	}
}

// Charm Person is easier to resist when you are being fought.
func TestCharmPersonIsResistedWithAdvantageInAFight(t *testing.T) {
	c := caster()
	result, err := scripted(3, 18).CastSpellVersusSaveWith(c, def(t, "Charm Person"), 1, humanoid(10, 20), 0,
		CastOptions{InCombat: true})
	if err != nil {
		t.Fatalf("cast: %v", err)
	}
	if result.Save.Roll.Mode != models.RollAdvantage || !result.Save.Succeeded() {
		t.Errorf("save in a fight = %+v, want advantage keeping the 18", result.Save.Roll)
	}

	c = caster()
	calm, err := scripted(3, 18).CastSpellVersusSaveWith(c, def(t, "Charm Person"), 1, humanoid(10, 20), 0, CastOptions{})
	if err != nil {
		t.Fatalf("cast: %v", err)
	}
	if calm.Save.Roll.Mode != models.RollNormal || calm.Save.Succeeded() {
		t.Errorf("save out of a fight = %+v, want a single 3", calm.Save.Roll)
	}
}

// --- getting free --------------------------------------------------------------

func TestAGrappleRecordsItsGrappler(t *testing.T) {
	target := dummy(12, 30)
	if _, err := scripted(15, 5).Grapple(fighterSheet(), "cb-brakka", target, models.SizeMedium, 2, 1); err != nil {
		t.Fatalf("Grapple: %v", err)
	}
	if len(target.Effects) != 1 || target.Effects[0].SourceID != "cb-brakka" || !target.Effects[0].EscapeGrapple {
		t.Errorf("effects = %+v, want a grapple held by cb-brakka", target.Effects)
	}
}

func grappledBy(holder string, dc int) (*models.Combatant, models.ConditionEffect) {
	c := dummy(12, 30)
	effect := models.ConditionEffect{Condition: models.ConditionGrappled, Source: models.GrappleSource,
		SourceID: holder, DC: dc, EscapeGrapple: true}
	c.AddEffect(effect)
	return c, effect
}

// Escaping a character's grapple is a contest, and the creature uses the better
// of Athletics and Acrobatics.
func TestEscapingAGrappleIsAContestAgainstTheGrappler(t *testing.T) {
	who := Escapee{Athletics: 2, Acrobatics: 5}
	holder := &Holder{Name: "Brakka", Athletics: 7}

	// 15 + 5 = 20 against 10 + 7 = 17.
	c, effect := grappledBy("cb-brakka", 0)
	result, err := scripted(15, 10).Escape(c, effect, who, holder)
	if err != nil {
		t.Fatalf("Escape: %v", err)
	}
	if !result.Succeeded || c.HasCondition(models.ConditionGrappled) || result.Check.Skill != models.SkillAcrobatics {
		t.Errorf("result = %+v, want an Acrobatics escape", result)
	}

	// A tie is the status quo: still held.
	c, effect = grappledBy("cb-brakka", 0)
	result, err = scripted(12, 10).Escape(c, effect, who, holder)
	if err != nil {
		t.Fatalf("Escape: %v", err)
	}
	if result.Succeeded || !c.HasCondition(models.ConditionGrappled) {
		t.Errorf("a tied escape broke free: %+v", result)
	}

	// With no grappler to contest, the escape cannot be resolved.
	c, effect = grappledBy("cb-brakka", 0)
	if _, err := scripted(20).Escape(c, effect, who, nil); err == nil {
		t.Error("a contested escape resolved with no grappler")
	}
}

// A monster that grapples prints an escape DC, and that is a plain check.
func TestEscapingAMonstersGrappleIsACheckAgainstItsDC(t *testing.T) {
	c, effect := grappledBy("cb-crocodile", 13)
	result, err := scripted(10).Escape(c, effect, Escapee{Athletics: 3}, nil)
	if err != nil {
		t.Fatalf("Escape: %v", err)
	}
	if !result.Succeeded || c.HasCondition(models.ConditionGrappled) {
		t.Errorf("13 against DC 13 did not escape: %+v", result)
	}
}

// Web and Entangle are broken with a Strength check against the caster's DC.
func TestBreakingFreeOfAWebIsAStrengthCheck(t *testing.T) {
	web := func() (*models.Combatant, models.ConditionEffect) {
		c := dummy(12, 30)
		e := models.ConditionEffect{Condition: models.ConditionRestrained, Source: "Web", SourceID: "cb-wizard",
			DC: 15, EscapeAbility: models.AbilityStrength}
		c.AddEffect(e)
		return c, e
	}
	strong := Escapee{Ability: func(a models.Ability) int {
		if a == models.AbilityStrength {
			return 4
		}
		return 0
	}}

	c, effect := web()
	result, err := scripted(11).Escape(c, effect, strong, nil)
	if err != nil {
		t.Fatalf("Escape: %v", err)
	}
	if !result.Succeeded || c.HasCondition(models.ConditionRestrained) || result.Check.Ability != models.AbilityStrength {
		t.Errorf("11 + 4 against DC 15 did not break free: %+v", result)
	}

	c, effect = web()
	if result, _ = scripted(10).Escape(c, effect, strong, nil); result.Succeeded || !c.HasCondition(models.ConditionRestrained) {
		t.Errorf("14 against DC 15 broke free: %+v", result)
	}

	// Poison and fear hamper the check.
	c, effect = web()
	hampered := strong
	hampered.Mode = models.RollDisadvantage
	if result, _ = scripted(18, 2).Escape(c, effect, hampered, nil); result.Succeeded {
		t.Errorf("a poisoned creature kept the higher die: %+v", result.Check.Roll)
	}
}

func TestOnlyAnEscapableEffectCanBeEscaped(t *testing.T) {
	c := dummy(12, 30)
	hold := models.ConditionEffect{Condition: models.ConditionParalyzed, Source: "Hold Person", SourceID: "w",
		DC: 15, SaveAbility: models.AbilityWisdom, RepeatSave: true}
	c.AddEffect(hold)
	if _, err := scripted(20).Escape(c, hold, Escapee{}, nil); err == nil {
		t.Error("Hold Person was escaped with an action")
	}

	// And a creature that cannot act cannot spend an action getting free.
	stunned, effect := grappledBy("cb-crocodile", 10)
	stunned.Conditions = append(stunned.Conditions, models.ConditionStunned)
	if _, err := scripted(20).Escape(stunned, effect, Escapee{Athletics: 10}, nil); err == nil {
		t.Error("a stunned creature escaped")
	}

	// An effect the creature is not under is not there to escape.
	free := dummy(12, 30)
	if _, err := scripted(20).Escape(free, effect, Escapee{Athletics: 10}, nil); err == nil {
		t.Error("a creature escaped a grapple it was not in")
	}
}

// --- the end of a turn -----------------------------------------------------------

func fightOf(stamp models.TurnStamp, combatants ...*models.Combatant) *models.CombatEncounter {
	enc := &models.CombatEncounter{CombatState: models.CombatState{Phase: models.PhaseActive, Round: stamp.Round, Turn: stamp.Turn}}
	for _, c := range combatants {
		enc.Combatants = append(enc.Combatants, *c)
	}
	return enc
}

func named(id string) *models.Combatant {
	c := dummy(12, 30)
	c.CombatantID, c.Name = id, id
	return c
}

func noSave(*models.Combatant, models.Ability) (int, bool) { return 0, true }

func TestHoldPersonRepeatsItsSaveAtTheEndOfEachTurn(t *testing.T) {
	held := func() *models.CombatEncounter {
		goblin := named("goblin")
		goblin.AddEffect(models.ConditionEffect{Condition: models.ConditionParalyzed, Source: "Hold Person",
			SourceID: "wizard", DC: 15, SaveAbility: models.AbilityWisdom, RepeatSave: true, Concentration: true})
		return fightOf(models.TurnStamp{Round: 2, Turn: 0}, goblin, named("wizard"))
	}

	enc := held()
	result := scripted(14).EndTurnEffects(enc, enc.Combatant("goblin"), false, noSave)
	if len(result.Saves) != 1 || result.Saves[0].Ended || !enc.Combatant("goblin").HasCondition(models.ConditionParalyzed) {
		t.Errorf("a failed repeat save freed the goblin: %+v", result)
	}

	enc = held()
	result = scripted(15).EndTurnEffects(enc, enc.Combatant("goblin"), false, noSave)
	if len(result.Saves) != 1 || !result.Saves[0].Ended || enc.Combatant("goblin").HasCondition(models.ConditionParalyzed) {
		t.Errorf("a made repeat save did not free the goblin: %+v", result)
	}
	if len(result.Ended) != 1 {
		t.Errorf("ended = %+v, want the one effect", result.Ended)
	}

	// The save comes at the end of the victim's own turn, not anyone else's.
	enc = held()
	if result = scripted(20).EndTurnEffects(enc, enc.Combatant("wizard"), false, noSave); len(result.Saves) != 0 {
		t.Errorf("the goblin saved at the end of the wizard's turn: %+v", result)
	}
}

// A creature whose save modifier cannot be found does not roll against 0.
func TestARepeatSaveWithNoModifierIsNotRolled(t *testing.T) {
	goblin := named("goblin")
	goblin.AddEffect(models.ConditionEffect{Condition: models.ConditionParalyzed, Source: "Hold Person",
		SourceID: "wizard", DC: 15, SaveAbility: models.AbilityWisdom, RepeatSave: true})
	enc := fightOf(models.TurnStamp{Round: 2}, goblin)
	unknown := func(*models.Combatant, models.Ability) (int, bool) { return 0, false }
	if result := scripted(20).EndTurnEffects(enc, enc.Combatant("goblin"), false, unknown); len(result.Saves) != 0 {
		t.Errorf("a save was rolled with no modifier: %+v", result)
	}
}

// Hypnotic Pattern has no repeat save: it lasts until something hurts you.
func TestHypnoticPatternOffersNoSaveAtTheEndOfTheTurn(t *testing.T) {
	c := caster()
	ogre := named("ogre")
	if _, err := scripted(1).CastSpellVersusSaveWith(c, def(t, "Hypnotic Pattern"), 3, ogre, 0, CastOptions{CasterID: "bard"}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	enc := fightOf(models.TurnStamp{Round: 1}, ogre)
	if result := scripted(20).EndTurnEffects(enc, enc.Combatant("ogre"), false, noSave); len(result.Saves) != 0 {
		t.Errorf("the pattern offered a save: %+v", result)
	}
}

// Fear saves only once the creature has spent its turn running.
func TestFearSavesOnlyAfterATurnSpentFleeing(t *testing.T) {
	scared := func() *models.CombatEncounter {
		orc := named("orc")
		orc.AddEffect(models.ConditionEffect{Condition: models.ConditionFrightened, Source: "Fear", SourceID: "bard",
			DC: 15, SaveAbility: models.AbilityWisdom, RepeatSaveWhenFleeing: true, CompelsFlight: true})
		return fightOf(models.TurnStamp{Round: 1}, orc)
	}
	enc := scared()
	if result := scripted(20).EndTurnEffects(enc, enc.Combatant("orc"), false, noSave); len(result.Saves) != 0 {
		t.Errorf("a creature that did not flee saved against Fear: %+v", result)
	}
	enc = scared()
	result := scripted(20).EndTurnEffects(enc, enc.Combatant("orc"), true, noSave)
	if len(result.Saves) != 1 || enc.Combatant("orc").HasCondition(models.ConditionFrightened) {
		t.Errorf("a creature that fled did not shake off Fear: %+v", result)
	}
}

// "Until the end of your next turn" is the caster's next turn, not this one.
func TestRayOfSicknessEndsAtTheEndOfTheCastersNextTurn(t *testing.T) {
	sick := func(stamp models.TurnStamp) *models.CombatEncounter {
		goblin := named("goblin")
		goblin.AddEffect(models.ConditionEffect{Condition: models.ConditionPoisoned, Source: "Ray of Sickness",
			SourceID: "wizard", EndsAtSourceTurnEnd: true, AppliedAt: models.TurnStamp{Round: 1, Turn: 0}})
		return fightOf(stamp, named("wizard"), goblin)
	}

	// The turn it was cast on ends: still poisoned.
	enc := sick(models.TurnStamp{Round: 1, Turn: 0})
	scripted(20).EndTurnEffects(enc, enc.Combatant("wizard"), false, noSave)
	if !enc.Combatant("goblin").HasCondition(models.ConditionPoisoned) {
		t.Fatal("the poison ended with the turn it was cast on")
	}

	// The goblin's own turn ends: still poisoned.
	enc = sick(models.TurnStamp{Round: 1, Turn: 1})
	scripted(20).EndTurnEffects(enc, enc.Combatant("goblin"), false, noSave)
	if !enc.Combatant("goblin").HasCondition(models.ConditionPoisoned) {
		t.Fatal("the poison ended with the victim's turn")
	}

	// The wizard's next turn ends: over.
	enc = sick(models.TurnStamp{Round: 2, Turn: 0})
	result := scripted(20).EndTurnEffects(enc, enc.Combatant("wizard"), false, noSave)
	if enc.Combatant("goblin").HasCondition(models.ConditionPoisoned) || len(result.Ended) != 1 {
		t.Errorf("the poison outlasted the caster's next turn: %+v", result)
	}
}

// A caster who dies never takes that next turn; the poison still ends when it
// would have.
func TestAnEffectOutlivesNoTurnItsDeadSourceWillNeverTake(t *testing.T) {
	goblin := named("goblin")
	goblin.AddEffect(models.ConditionEffect{Condition: models.ConditionPoisoned, Source: "Ray of Sickness",
		SourceID: "wizard", EndsAtSourceTurnEnd: true, AppliedAt: models.TurnStamp{Round: 1, Turn: 0}})
	wizard := named("wizard")
	wizard.Status = models.CombatantDead
	enc := fightOf(models.TurnStamp{Round: 2, Turn: 1}, wizard, goblin)

	scripted(20).EndTurnEffects(enc, enc.Combatant("goblin"), false, noSave)
	if enc.Combatant("goblin").HasCondition(models.ConditionPoisoned) {
		t.Error("a dead caster's Ray of Sickness lasted for ever")
	}
}

// --- riders ----------------------------------------------------------------------

func wolfBite() models.MonsterAction {
	return models.MonsterAction{Name: "Bite", AttackBonus: intPtr(4), DamageDice: "2d4+2",
		DamageType: models.DamagePiercing, ReachFeet: 5,
		SaveDC: 11, SaveAbility: models.AbilityStrength, SaveCondition: models.ConditionProne}
}

func TestAWolfBiteTripsOnAFailedSave(t *testing.T) {
	wolf := named("wolf")
	// Attack 15 hits AC 12; damage 2 + 2 + 2; Strength save 5 + 0 against 11.
	target := named("hero")
	result, err := scripted(15, 2, 2, 5).MonsterAttackWith(wolf, wolfBite(), target,
		MonsterAttackOptions{TargetSave: fixedSave(0)})
	if err != nil {
		t.Fatalf("MonsterAttackWith: %v", err)
	}
	if result.Rider == nil || !result.Rider.Applied || !target.HasCondition(models.ConditionProne) {
		t.Fatalf("result = %+v, want the hero knocked prone", result)
	}
	if !strings.Contains(result.Summary(), "prone") || result.Facts()["rider"] == "none" {
		t.Errorf("the trip is missing from what narration sees: %q / %q", result.Summary(), result.Facts()["rider"])
	}

	// A made save: bitten, standing.
	standing := named("hero")
	result, err = scripted(15, 2, 2, 11).MonsterAttackWith(wolf, wolfBite(), standing,
		MonsterAttackOptions{TargetSave: fixedSave(0)})
	if err != nil {
		t.Fatalf("MonsterAttackWith: %v", err)
	}
	if standing.HasCondition(models.ConditionProne) || result.Rider == nil || result.Rider.Applied {
		t.Errorf("a made save still tripped: %+v", result.Rider)
	}

	// A miss rolls no save at all.
	missed := named("hero")
	result, err = scripted(1).MonsterAttackWith(wolf, wolfBite(), missed, MonsterAttackOptions{TargetSave: fixedSave(0)})
	if err != nil {
		t.Fatalf("MonsterAttackWith: %v", err)
	}
	if result.Rider != nil || missed.HasCondition(models.ConditionProne) {
		t.Errorf("a miss tripped the target: %+v", result.Rider)
	}
	if result.Facts()["rider"] != "none" {
		t.Errorf("rider fact on a miss = %q", result.Facts()["rider"])
	}
}

// Resolving the bite needs the target's Strength save. Without one it is
// refused before a die is rolled, rather than tripping against a modifier of 0.
func TestARiderWithoutTheTargetsSaveIsRefused(t *testing.T) {
	target := named("hero")
	if _, err := scripted(15, 2, 2, 5).MonsterAttackWith(named("wolf"), wolfBite(), target, MonsterAttackOptions{}); err == nil {
		t.Fatal("the bite resolved with no saving throw for its target")
	}
	if target.HitPoints.Current != 30 {
		t.Error("the refused attack dealt damage")
	}
}

func TestAGrappleRiderGrapplesOnAHit(t *testing.T) {
	bite := models.MonsterAction{Name: "Bite", AttackBonus: intPtr(4), DamageDice: "1d10+2",
		DamageType: models.DamagePiercing, ReachFeet: 5, GrappleEscapeDC: 12}
	target := named("hero")
	result, err := scripted(15, 3).MonsterAttackWith(named("crocodile"), bite, target, MonsterAttackOptions{})
	if err != nil {
		t.Fatalf("MonsterAttackWith: %v", err)
	}
	if !target.HasCondition(models.ConditionGrappled) || result.Rider == nil || !result.Rider.Applied {
		t.Fatalf("result = %+v, want the hero grappled", result)
	}
	e := target.Effects[0]
	if e.SourceID != "crocodile" || e.DC != 12 || !e.EscapeGrapple {
		t.Errorf("grapple effect = %+v", e)
	}
}

// The opportunity bite trips as well as the ordinary one.
func TestAnOpportunityBiteCarriesItsRider(t *testing.T) {
	var wolf *models.Monster
	for _, m := range models.SRDMonsters() {
		if m.MonsterID == "srd_wolf" {
			m := m
			wolf = &m
		}
	}
	reactor := wolf.ToCombatant("wolf")
	reactor.StartTurn()
	target := named("hero")
	result, err := scripted(15, 2, 2, 1).MonsterOpportunityAttackWith(&reactor, wolf, target,
		MonsterAttackOptions{TargetSave: fixedSave(0)})
	if err != nil {
		t.Fatalf("MonsterOpportunityAttackWith: %v", err)
	}
	if !target.HasCondition(models.ConditionProne) || result.Rider == nil {
		t.Errorf("the opportunity bite did not trip: %+v", result)
	}
}

// Hold Monster holds anything but the undead, and the refusal costs nothing.
func TestHoldMonsterHasNoEffectOnTheUndead(t *testing.T) {
	c := caster()
	c.BasicInfo.Classes = []models.ClassLevel{{Class: models.ClassWizard, Subclass: "evocation", Level: 9}}
	c.ApplyClassDefaults()
	skeleton := dummy(13, 13)
	skeleton.CreatureType = "undead"
	before := c.Spells.AvailableSlots(5)

	_, err := scripted(1).CastSpellVersusSaveWith(c, def(t, "Hold Monster"), 5, skeleton, 0, CastOptions{})
	if err == nil || !strings.Contains(err.Error(), "undead") {
		t.Fatalf("err = %v, want a refusal naming the undead", err)
	}
	if c.Spells.AvailableSlots(5) != before || skeleton.HasCondition(models.ConditionParalyzed) {
		t.Error("the refused cast spent a slot or held the skeleton anyway")
	}

	// A living creature is held as any other.
	if _, err := scripted(1).CastSpellVersusSaveWith(c, def(t, "Hold Monster"), 5, dummy(13, 30), 0, CastOptions{}); err != nil {
		t.Errorf("Hold Monster on a living creature: %v", err)
	}
}

// Black tentacles are escaped with Strength or Dexterity, whichever is better.
func TestEscapingWithTheBetterOfTwoAbilities(t *testing.T) {
	c := dummy(12, 30)
	effect := models.ConditionEffect{
		Condition: models.ConditionRestrained, Source: "Evard's Black Tentacles", SourceID: "cb-wizard",
		DC: 15, EscapeAbility: models.AbilityStrength, EscapeAbilityAlt: models.AbilityDexterity,
	}
	c.AddEffect(effect)

	nimble := Escapee{Ability: func(a models.Ability) int {
		if a == models.AbilityDexterity {
			return 5
		}
		return -1
	}}
	result, err := scripted(11).Escape(c, effect, nimble, nil)
	if err != nil {
		t.Fatalf("Escape: %v", err)
	}
	if !result.Succeeded || result.Check.Ability != models.AbilityDexterity {
		t.Errorf("escaped with %s (%+v), want Dexterity", result.Check.Ability, result)
	}
}
