package turn

import (
	"context"
	"strings"
	"testing"

	"github.com/dnd-campaign/manager/internal/domain/dice"
	"github.com/dnd-campaign/manager/internal/domain/models"
	"github.com/dnd-campaign/manager/internal/domain/rules"
)

func (h *harness) dice(faces ...int) { h.service.engine = rules.NewEngine(dice.NewScripted(faces...)) }

func srd(id string) *models.Monster {
	for _, m := range models.SRDMonsters() {
		if m.MonsterID == id {
			copy := m
			copy.CampaignID = "camp1"
			copy.HitPoints = models.HitPoints{Current: 40, Maximum: 40}
			return &copy
		}
	}
	panic(id + " missing")
}

// addFoe puts a second monster into the campaign and the encounter.
func (h *harness) addFoe(m *models.Monster) *models.Combatant {
	h.monsters.monsters = append(h.monsters.monsters, m)
	foe := m.ToCombatant(m.MonsterID)
	foe.Initiative = 5
	foe.StartTurn()
	h.fights.encounter.Combatants = append(h.fights.encounter.Combatants, foe)
	return h.combatant(m.MonsterID)
}

func holdPersonBy(casterID string) models.ConditionEffect {
	return models.ConditionEffect{Condition: models.ConditionParalyzed, Source: "Hold Person", SourceID: casterID,
		DC: 15, SaveAbility: models.AbilityWisdom, RepeatSave: true, Concentration: true}
}

const holdTheOrc = `{"action":"cast_spell","spell":"Hold Person","target":"Orc","slot_level":2,"confidence":"high"}`

// The bug: casting a second concentration spell dropped the first on the sheet
// and left what it imposed in place. The same spell on a new target is the hard
// case -- lifting after the cast would free the new victim too.
func TestRecastingHoldPersonMovesItToTheNewTarget(t *testing.T) {
	h := castingHarness(t, holdTheOrc, "The orc locks rigid; the goblin shudders free.")
	h.characters.character.Spells.Known = append(h.characters.character.Spells.Known, models.Spell{Name: "Hold Person", Level: 2})
	inFight(h)
	h.addFoe(srd("srd_orc"))
	goblinID := h.monsters.monsters[0].MonsterID
	h.combatant(goblinID).AddEffect(holdPersonBy("ch1"))
	h.characters.character.BeginConcentration(models.Concentration{
		Spell: "Hold Person", Condition: models.ConditionParalyzed, Targets: []string{goblinID},
	})
	h.dice(1) // the orc fails

	result, err := h.service.TakeAction(context.Background(), request("I cast hold person on the orc"))
	if err != nil || result.NeedsClarification {
		t.Fatalf("the cast failed: %v %q", err, result.Clarification)
	}
	if h.combatant(goblinID).HasCondition(models.ConditionParalyzed) {
		t.Error("the goblin is still held by a spell the caster has moved on from")
	}
	if !h.combatant("srd_orc").HasCondition(models.ConditionParalyzed) {
		t.Error("the new target was freed along with the old one")
	}
	if len(result.EffectsEnded) == 0 {
		t.Error("the lifted spell was not reported")
	}
}

// A different spell: the old one's effects end, the new one's land.
func TestANewConcentrationSpellLiftsTheOldOnesEffects(t *testing.T) {
	h := castingHarness(t,
		`{"action":"cast_spell","spell":"Hold Person","target":"Goblin","slot_level":2,"confidence":"high"}`,
		"The webs sag as the goblin stiffens.")
	h.characters.character.Spells.Known = append(h.characters.character.Spells.Known, models.Spell{Name: "Hold Person", Level: 2})
	inFight(h)
	goblinID := h.monsters.monsters[0].MonsterID
	h.combatant(goblinID).AddEffect(models.ConditionEffect{Condition: models.ConditionRestrained, Source: "Web",
		SourceID: "ch1", DC: 15, EscapeAbility: models.AbilityStrength, Concentration: true})
	h.characters.character.BeginConcentration(models.Concentration{Spell: "Web", Condition: models.ConditionRestrained})
	h.dice(1)

	if result, err := h.service.TakeAction(context.Background(), request("I cast hold person on the goblin")); err != nil || result.NeedsClarification {
		t.Fatalf("the cast failed: %v %+v", err, result)
	}
	goblin := h.combatant(goblinID)
	if goblin.HasCondition(models.ConditionRestrained) || !goblin.HasCondition(models.ConditionParalyzed) {
		t.Errorf("goblin conditions = %v, want paralysed and no longer webbed", goblin.Conditions)
	}
}

// A refused cast must not cost the spell already held.
func TestHoldPersonOnABeastIsRefusedAndDropsNothing(t *testing.T) {
	h := castingHarness(t, `{"action":"cast_spell","spell":"Hold Person","target":"Wolf","slot_level":2,"confidence":"high"}`)
	h.characters.character.Spells.Known = append(h.characters.character.Spells.Known, models.Spell{Name: "Hold Person", Level: 2})
	inFight(h)
	h.addFoe(srd("srd_wolf"))
	goblinID := h.monsters.monsters[0].MonsterID
	h.combatant(goblinID).AddEffect(holdPersonBy("ch1"))
	h.characters.character.BeginConcentration(models.Concentration{Spell: "Hold Person", Condition: models.ConditionParalyzed})
	before := h.characters.character.Spells.AvailableSlots(2)

	result, err := h.service.TakeAction(context.Background(), request("I cast hold person on the wolf"))
	if err != nil {
		t.Fatalf("TakeAction: %v", err)
	}
	if !result.NeedsClarification || !strings.Contains(result.Clarification, "humanoid") {
		t.Fatalf("result = %+v, want a refusal naming humanoids", result.Clarification)
	}
	if !h.combatant(goblinID).HasCondition(models.ConditionParalyzed) {
		t.Error("a refused cast released the goblin")
	}
	if h.characters.character.Spells.AvailableSlots(2) != before || h.combatant("ch1").ActionUsed {
		t.Error("a refused cast spent something")
	}
}

// Encounters saved before creature types existed learn them from the statblock.
func TestAnOldCombatantLearnsWhatItIs(t *testing.T) {
	h := castingHarness(t, `{"action":"cast_spell","spell":"Hold Person","target":"Wolf","slot_level":2,"confidence":"high"}`)
	h.characters.character.Spells.Known = append(h.characters.character.Spells.Known, models.Spell{Name: "Hold Person", Level: 2})
	inFight(h)
	h.addFoe(srd("srd_wolf")).CreatureType = ""

	result, err := h.service.TakeAction(context.Background(), request("I cast hold person on the wolf"))
	if err != nil {
		t.Fatalf("TakeAction: %v", err)
	}
	if !result.NeedsClarification {
		t.Error("Hold Person landed on a wolf whose saved combatant had no type")
	}
}

// Charm Person in a fight is resisted with advantage.
func TestCharmPersonMidFightIsResistedWithAdvantage(t *testing.T) {
	h := castingHarness(t,
		`{"action":"cast_spell","spell":"Charm Person","target":"Goblin","slot_level":1,"confidence":"high"}`,
		"The goblin shakes it off.")
	h.characters.character.Spells.Known = append(h.characters.character.Spells.Known, models.Spell{Name: "Charm Person", Level: 1})
	inFight(h)
	h.dice(2, 19)

	result, err := h.service.TakeAction(context.Background(), request("I charm the goblin"))
	if err != nil || result.NeedsClarification {
		t.Fatalf("the cast failed: %v %+v", err, result)
	}
	if result.Cast.Save.Roll.Mode != models.RollAdvantage {
		t.Errorf("save mode = %s, want advantage in a fight", result.Cast.Save.Roll.Mode)
	}
}

// Knocked down, a character gets up for half their speed and keeps the action.
func TestAProneCharacterStandsUp(t *testing.T) {
	h := inFight(newHarness(t, `{"action":"combat_action","combat_action":"stand_up","confidence":"high"}`, "You scramble up."))
	h.combatant("ch1").Conditions = []models.Condition{models.ConditionProne}

	result, err := h.service.TakeAction(context.Background(), request("I get up"))
	if err != nil || result.NeedsClarification {
		t.Fatalf("standing failed: %v %q", err, result.Clarification)
	}
	actor := h.combatant("ch1")
	if actor.HasCondition(models.ConditionProne) {
		t.Error("still prone")
	}
	if actor.ActionUsed {
		t.Error("standing up spent the action")
	}
	if want := actor.Speed - actor.Speed/2; actor.MovementRemaining != want {
		t.Errorf("movement left = %d, want %d", actor.MovementRemaining, want)
	}
	if h.fights.saves == 0 {
		t.Error("standing up was not saved")
	}
}

// "I get up and stab the goblin" is one sentence, and the stab is not prone.
func TestGettingUpAndAttackingInOneSentence(t *testing.T) {
	h := inFight(newHarness(t,
		`{"action":"attack","target":"Goblin","weapon":"Rapier","stand_up":true,"confidence":"high"}`,
		"Up, and in with the rapier."))
	h.combatant("ch1").Conditions = []models.Condition{models.ConditionProne}
	h.dice(15, 4)

	result, err := h.service.TakeAction(context.Background(), request("I get up and stab the goblin"))
	if err != nil || result.NeedsClarification {
		t.Fatalf("the turn failed: %v %q", err, result.Clarification)
	}
	if !result.StoodUp || h.combatant("ch1").HasCondition(models.ConditionProne) {
		t.Fatal("the character did not get up")
	}
	if mode := result.Attack.Roll.Mode; mode != models.RollNormal {
		t.Errorf("the attack rolled with %s, as though still on the ground", mode)
	}
}

// Held fast, a character cannot get up at all -- and nothing is spent trying.
func TestAGrappledCharacterCannotStand(t *testing.T) {
	h := inFight(newHarness(t, `{"action":"attack","target":"Goblin","weapon":"Rapier","stand_up":true,"confidence":"high"}`))
	actor := h.combatant("ch1")
	actor.Conditions = []models.Condition{models.ConditionProne}
	actor.AddEffect(models.ConditionEffect{Condition: models.ConditionGrappled, Source: models.GrappleSource,
		SourceID: h.monsters.monsters[0].MonsterID, DC: 12, EscapeGrapple: true})

	result, err := h.service.TakeAction(context.Background(), request("I get up and stab"))
	if err != nil {
		t.Fatalf("TakeAction: %v", err)
	}
	if !result.NeedsClarification || h.combatant("ch1").ActionUsed {
		t.Errorf("result = %+v, want a refusal that spends nothing", result.Clarification)
	}
}

// A monster's grapple is escaped with the character's action and a check.
func TestEscapingAMonstersGrapple(t *testing.T) {
	h := inFight(newHarness(t, `{"action":"combat_action","combat_action":"escape","confidence":"high"}`, "You twist free."))
	h.combatant("ch1").AddEffect(models.ConditionEffect{Condition: models.ConditionGrappled, Source: models.GrappleSource,
		SourceID: h.monsters.monsters[0].MonsterID, DC: 12, EscapeGrapple: true})
	h.dice(15)

	result, err := h.service.TakeAction(context.Background(), request("I wriggle out of its grip"))
	if err != nil || result.NeedsClarification {
		t.Fatalf("the escape failed: %v %q", err, result.Clarification)
	}
	if result.Escape == nil || !result.Escape.Succeeded {
		t.Fatalf("escape = %+v", result.Escape)
	}
	// The rogue's Acrobatics beats their Athletics, so that is what they use.
	if result.Escape.Check.Skill != models.SkillAcrobatics {
		t.Errorf("escaped with %s, want the better Acrobatics", result.Escape.Check.Skill)
	}
	actor := h.combatant("ch1")
	if actor.HasCondition(models.ConditionGrappled) || !actor.ActionUsed {
		t.Errorf("grappled=%v action=%v, want free and the action spent", actor.HasCondition(models.ConditionGrappled), actor.ActionUsed)
	}
	if !strings.Contains(h.events.appended[0].Narrative.DMInterpretation, "breaks free") {
		t.Errorf("the log does not say what happened: %q", h.events.appended[0].Narrative.DMInterpretation)
	}
}

func TestEscapingWithNothingHoldingYouIsRefused(t *testing.T) {
	h := inFight(newHarness(t, `{"action":"combat_action","combat_action":"escape","confidence":"high"}`))
	result, err := h.service.TakeAction(context.Background(), request("I break free"))
	if err != nil {
		t.Fatalf("TakeAction: %v", err)
	}
	if !result.NeedsClarification || h.combatant("ch1").ActionUsed {
		t.Errorf("result = %+v, want a refusal that spends nothing", result.Clarification)
	}
}

// The wolf's opportunity bite trips a character who runs from it.
func TestAWolfsOpportunityBiteCanTrip(t *testing.T) {
	h := newHarness(t, `{"action":"move","leaving":["Wolf"],"confidence":"high"}`, "Jaws snap at your heels.")
	h.monsters.monsters = []*models.Monster{srd("srd_wolf")}
	inFight(h)
	// Attack 20, damage 2 + 2 doubled, and a 1 on the Strength save.
	h.dice(20, 2, 2, 2, 2, 1)

	result, err := h.service.TakeAction(context.Background(), request("I run from the wolf"))
	if err != nil || result.NeedsClarification {
		t.Fatalf("the move failed: %v %q", err, result.Clarification)
	}
	if len(result.OpportunityAttacks) != 1 || result.OpportunityAttacks[0].Rider == nil {
		t.Fatalf("attacks = %+v, want a bite with its rider", result.OpportunityAttacks)
	}
	if !h.combatant("ch1").HasCondition(models.ConditionProne) {
		t.Error("the fleeing character was not tripped")
	}
}

// Hurting a creature in Hypnotic Pattern wakes it -- in the encounter, where the
// next turn will read it.
func TestDamageWakesACreatureFromHypnoticPattern(t *testing.T) {
	h := inFight(newHarness(t, stabGoblin, "The goblin jolts awake."))
	goblinID := h.monsters.monsters[0].MonsterID
	pattern, _ := models.SpellByName("Hypnotic Pattern")
	for _, e := range pattern.EffectsOn("bard", 14, models.TurnStamp{Round: 1}) {
		h.combatant(goblinID).AddEffect(e)
	}
	h.dice(15, 4)

	result, err := h.service.TakeAction(context.Background(), request("I stab the goblin"))
	if err != nil || result.NeedsClarification {
		t.Fatalf("the attack failed: %v %q", err, result.Clarification)
	}
	if !result.Attack.Hit() {
		t.Fatalf("the attack missed: %s", result.Attack.Summary())
	}
	goblin := h.combatant(goblinID)
	if goblin.HasCondition(models.ConditionCharmed) || goblin.HasCondition(models.ConditionIncapacitated) {
		t.Errorf("the goblin slept through being stabbed: %v", goblin.Conditions)
	}
}
