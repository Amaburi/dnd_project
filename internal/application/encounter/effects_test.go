package encounter

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/dnd-campaign/manager/internal/domain/dice"
	"github.com/dnd-campaign/manager/internal/domain/models"
	"github.com/dnd-campaign/manager/internal/domain/rules"
)

func (h *harness) goblin() *models.Combatant { return &h.encounters.encounter.Combatants[0] }
func (h *harness) hero() *models.Combatant   { return &h.encounters.encounter.Combatants[1] }

func (h *harness) dice(faces ...int) { h.service.engine = rules.NewEngine(dice.NewScripted(faces...)) }

// Hold Person is saved against again at the end of each of the victim's turns
// -- including the turns it spends paralysed, which are all of them.
func TestAHeldMonsterSavesAtTheEndOfItsTurn(t *testing.T) {
	h := newHarness(t, "unused")
	h.goblin().AddEffect(models.ConditionEffect{Condition: models.ConditionParalyzed, Source: "Hold Person",
		SourceID: "cb-hero", DC: 13, SaveAbility: models.AbilityWisdom, RepeatSave: true, Concentration: true})
	// The goblin's Wisdom save is -1: 20 - 1 = 19 clears 13.
	h.dice(20)

	result, err := h.service.ResolveTurn(context.Background(), "camp1", "e1")
	if err != nil {
		t.Fatalf("ResolveTurn: %v", err)
	}
	if !result.Skipped {
		t.Fatalf("a paralysed goblin acted: %+v", result)
	}
	if result.EndOfTurn == nil || len(result.EndOfTurn.Saves) != 1 || !result.EndOfTurn.Saves[0].Ended {
		t.Fatalf("end of turn = %+v, want one successful save", result.EndOfTurn)
	}
	if save := result.EndOfTurn.Saves[0].Check; save.Modifier != -1 {
		t.Errorf("the save used modifier %d, want the statblock's -1", save.Modifier)
	}
	if h.goblin().HasCondition(models.ConditionParalyzed) {
		t.Error("the goblin is still paralysed after making its save")
	}
	if len(h.stub.Requests) != 0 {
		t.Errorf("%d provider calls for a creature that cannot act", len(h.stub.Requests))
	}
	if !strings.Contains(h.events.appended[0].Narrative.DMInterpretation, "Hold Person") {
		t.Errorf("the log does not record the save: %q", h.events.appended[0].Narrative.DMInterpretation)
	}
}

// A monster knocked prone gets up before it swings, as any DM plays it.
func TestAProneMonsterStandsBeforeActing(t *testing.T) {
	h := newHarness(t, `{"action":"Scimitar","target":"Thistle","rationale":"up and at them"}`, "It scrambles up and slashes.")
	h.goblin().Conditions = []models.Condition{models.ConditionProne}
	h.dice(20, 3)

	result, err := h.service.ResolveTurn(context.Background(), "camp1", "e1")
	if err != nil {
		t.Fatalf("ResolveTurn: %v", err)
	}
	if !result.StoodUp || h.goblin().HasCondition(models.ConditionProne) {
		t.Fatalf("the goblin did not stand: %+v", result)
	}
	// Prone would have imposed disadvantage and rolled two dice.
	if mode := result.Attack.Roll.Mode; mode != models.RollNormal {
		t.Errorf("the attack rolled with %s, as if still prone", mode)
	}
}

// A creature under Fear must Dash away on its turn, and saves only after running.
func TestAFrightenedMonsterFleesInsteadOfAttacking(t *testing.T) {
	h := newHarness(t, "unused")
	h.goblin().AddEffect(models.ConditionEffect{Condition: models.ConditionFrightened, Source: "Fear", SourceID: "cb-hero",
		DC: 13, SaveAbility: models.AbilityWisdom, RepeatSaveWhenFleeing: true, CompelsFlight: true, Concentration: true})
	h.dice(20)

	result, err := h.service.ResolveTurn(context.Background(), "camp1", "e1")
	if err != nil {
		t.Fatalf("ResolveTurn: %v", err)
	}
	if result.Attack != nil || !result.Fleeing || result.Action != "Dash" {
		t.Fatalf("result = %+v, want a Dash away and no attack", result)
	}
	if len(h.stub.Requests) != 0 {
		t.Error("the tactics model was asked what a terrified creature does")
	}
	if result.EndOfTurn == nil || len(result.EndOfTurn.Saves) != 1 || h.goblin().HasCondition(models.ConditionFrightened) {
		t.Errorf("no save after the flight: %+v", result.EndOfTurn)
	}
	// Running from a spell is not leaving the fight.
	if h.goblin().Status != models.CombatantActive {
		t.Errorf("status = %s, want still in the fight", h.goblin().Status)
	}
}

// Held fast, a frightened creature has nowhere to run and fights on.
func TestAFrightenedMonsterThatCannotMoveDoesNotFlee(t *testing.T) {
	h := newHarness(t, `{"action":"Scimitar","target":"Thistle","rationale":"cornered"}`, "It lashes out.")
	h.goblin().AddEffect(models.ConditionEffect{Condition: models.ConditionFrightened, Source: "Fear", SourceID: "cb-hero",
		DC: 13, SaveAbility: models.AbilityWisdom, RepeatSaveWhenFleeing: true, CompelsFlight: true})
	h.goblin().AddEffect(models.ConditionEffect{Condition: models.ConditionGrappled, Source: models.GrappleSource,
		SourceID: "cb-hero", EscapeGrapple: true})
	h.dice(10)

	result, err := h.service.ResolveTurn(context.Background(), "camp1", "e1")
	if err != nil {
		t.Fatalf("ResolveTurn: %v", err)
	}
	if result.Fleeing || result.Attack == nil {
		t.Errorf("a grappled creature fled, or did nothing: %+v", result)
	}
}

// The tactics model may choose to spend the action tearing free of a web.
func TestAWebbedMonsterCanTearFree(t *testing.T) {
	h := newHarness(t,
		`{"action":"Scimitar","target":"Thistle","escape":true,"rationale":"the web first"}`,
		"The goblin rips through the strands.")
	h.goblin().AddEffect(models.ConditionEffect{Condition: models.ConditionRestrained, Source: "Web", SourceID: "cb-hero",
		DC: 12, EscapeAbility: models.AbilityStrength, Concentration: true})
	// Strength -1: 20 - 1 = 19 against 12.
	h.dice(20)

	result, err := h.service.ResolveTurn(context.Background(), "camp1", "e1")
	if err != nil {
		t.Fatalf("ResolveTurn: %v", err)
	}
	if result.Escape == nil || !result.Escape.Succeeded || result.Attack != nil {
		t.Fatalf("result = %+v, want a successful escape and no attack", result)
	}
	if result.Escape.Check.Modifier != -1 {
		t.Errorf("the check used %d, want the goblin's Strength -1", result.Escape.Check.Modifier)
	}
	if h.goblin().HasCondition(models.ConditionRestrained) {
		t.Error("the goblin is still restrained")
	}
	if !strings.Contains(h.stub.LastPrompt(), "rips") && result.Narration == "" {
		t.Error("the escape was not narrated")
	}
	// The escape offer reached the tactics prompt.
	if !strings.Contains(h.stub.Requests[0].Messages[len(h.stub.Requests[0].Messages)-1].Content, "Web") {
		t.Error("the tactics prompt never told the goblin it could break free")
	}
}

// Escape is only an option for something that is actually held.
func TestAnEscapeWithNothingToEscapeIsAnAttack(t *testing.T) {
	h := newHarness(t, `{"action":"Scimitar","target":"Thistle","escape":true}`, "A swing.")
	h.dice(10)
	result, err := h.service.ResolveTurn(context.Background(), "camp1", "e1")
	if err != nil {
		t.Fatalf("ResolveTurn: %v", err)
	}
	if result.Escape != nil || result.Attack == nil {
		t.Errorf("result = %+v, want the attack", result)
	}
}

// A creature that cannot move cannot run away: the retreat is refused and the
// turn is played instead.
func TestARestrainedMonsterCannotRetreat(t *testing.T) {
	h := newHarness(t, `{"action":"Scimitar","target":"Thistle","retreat":true}`, "It thrashes and swings.")
	h.goblin().AddEffect(models.ConditionEffect{Condition: models.ConditionRestrained, Source: "Web", SourceID: "cb-hero",
		DC: 12, EscapeAbility: models.AbilityStrength})
	h.dice(10, 10)

	result, err := h.service.ResolveTurn(context.Background(), "camp1", "e1")
	if err != nil {
		t.Fatalf("ResolveTurn: %v", err)
	}
	if result.Fled || h.goblin().Status == models.CombatantFled {
		t.Error("a webbed goblin fled the fight")
	}
}

// The trip lands on the party: the fighter saves from their own sheet.
func TestABiteRiderIsSavedAgainstFromTheSheet(t *testing.T) {
	h := newHarness(t, `{"action":"Bite","target":"Thistle","rationale":"trip them"}`, "Jaws close and the fighter goes down.")
	wolfish := goblin()
	wolfish.Actions = []models.MonsterAction{{Name: "Bite", AttackBonus: wolfish.Actions[0].AttackBonus,
		DamageDice: "2d4+2", DamageType: models.DamagePiercing, ReachFeet: 5,
		SaveDC: 11, SaveAbility: models.AbilityStrength, SaveCondition: models.ConditionProne}}
	h.service.monsters = &fakeMonsters{monsters: map[string]*models.Monster{"m1": wolfish}}
	// Attack 15 + 4 hits the unarmoured fighter; damage 2, 2;
	// the save rolls 1 and adds the fighter's Strength save.
	h.dice(15, 2, 2, 1)

	result, err := h.service.ResolveTurn(context.Background(), "camp1", "e1")
	if err != nil {
		t.Fatalf("ResolveTurn: %v", err)
	}
	rider := result.Attack.Rider
	if rider == nil || rider.Save == nil || !rider.Applied {
		t.Fatalf("rider = %+v, want a failed save and a trip", rider)
	}
	if want := h.characters.characters["c1"].SavingThrowModifier(models.AbilityStrength); rider.Save.Modifier != want {
		t.Errorf("save modifier %d, want the sheet's %d", rider.Save.Modifier, want)
	}
	if !h.hero().HasCondition(models.ConditionProne) {
		t.Error("the fighter is still standing")
	}
	if !strings.Contains(h.stub.LastPrompt(), "prone") {
		t.Error("the narration was never told about the trip")
	}
}

// Losing concentration lifts that spell's effects and only that spell's.
func TestBrokenConcentrationLiftsOnlyItsOwnSpell(t *testing.T) {
	h := newHarness(t, `{"action":"Scimitar","target":"Thistle","rationale":"nearest"}`, "The blade bites deep.")
	h.characters.characters["c1"].BeginConcentration(models.Concentration{
		Spell: "Web", Condition: models.ConditionRestrained, Targets: []string{"cb-goblin"},
	})
	h.goblin().AddEffect(models.ConditionEffect{Condition: models.ConditionRestrained, Source: "Web", SourceID: "cb-hero",
		DC: 12, EscapeAbility: models.AbilityStrength, Concentration: true})
	h.goblin().AddEffect(models.ConditionEffect{Condition: models.ConditionRestrained, Source: "Entangle", SourceID: "cb-druid",
		DC: 13, EscapeAbility: models.AbilityStrength, Concentration: true})
	// Restrained: disadvantage, so two 20s; a critical's damage; a 1 on the save.
	h.dice(20, 20, 6, 6, 1)

	result, err := h.service.ResolveTurn(context.Background(), "camp1", "e1")
	if err != nil {
		t.Fatalf("ResolveTurn: %v", err)
	}
	if result.Concentration == nil || !result.Concentration.Broken {
		t.Fatalf("concentration held: %+v", result.Concentration)
	}
	if h.goblin().HasEffect(models.ConditionEffect{Condition: models.ConditionRestrained, Source: "Web", SourceID: "cb-hero"}) {
		t.Error("the web survived the concentration that held it")
	}
	if !h.goblin().HasCondition(models.ConditionRestrained) {
		t.Error("the druid's Entangle was lifted along with the web")
	}
}

// A grappler who drops lets go.
func TestAGrapplerWhoDropsLetsGo(t *testing.T) {
	h := newHarness(t, `{"action":"Scimitar","target":"Thistle","rationale":"break the hold"}`, "The goblin cuts the fighter down.")
	h.characters.characters["c1"].CombatStats.HitPoints.Current = 3
	h.hero().HitPoints.Current = 3
	h.goblin().AddEffect(models.ConditionEffect{Condition: models.ConditionGrappled, Source: models.GrappleSource,
		SourceID: "cb-hero", EscapeGrapple: true})
	h.dice(20, 6, 6)

	result, err := h.service.ResolveTurn(context.Background(), "camp1", "e1")
	if err != nil {
		t.Fatalf("ResolveTurn: %v", err)
	}
	if h.hero().Status != models.CombatantDying {
		t.Fatalf("the fighter is %s, want dying", h.hero().Status)
	}
	if h.goblin().HasCondition(models.ConditionGrappled) {
		t.Error("an unconscious fighter is still holding the goblin")
	}
	if len(result.EffectsEnded) == 0 {
		t.Error("the released grapple was not reported")
	}
}

// Ending a player's turn runs the same end-of-turn rules a monster's does.
func TestAdvancingPastAPlayersTurnEndsWhatItShould(t *testing.T) {
	h := newHarness(t, "unused")
	enc := h.encounters.encounter
	enc.CombatState.Round, enc.CombatState.Turn = 2, 1 // the fighter's turn
	// The fighter cast Ray of Sickness on their turn last round.
	h.goblin().AddEffect(models.ConditionEffect{Condition: models.ConditionPoisoned, Source: "Ray of Sickness",
		SourceID: "cb-hero", EndsAtSourceTurnEnd: true, AppliedAt: models.TurnStamp{Round: 1, Turn: 1}})
	// And the fighter is held by something they save against.
	h.hero().AddEffect(models.ConditionEffect{Condition: models.ConditionParalyzed, Source: "Hold Person",
		SourceID: "cb-goblin", DC: 5, SaveAbility: models.AbilityWisdom, RepeatSave: true})
	h.dice(10)

	result, err := h.service.AdvanceTurn(context.Background(), "camp1", "e1")
	if err != nil {
		t.Fatalf("AdvanceTurn: %v", err)
	}
	if h.goblin().HasCondition(models.ConditionPoisoned) {
		t.Error("the poison outlasted the caster's next turn")
	}
	if h.hero().HasCondition(models.ConditionParalyzed) {
		t.Error("the fighter's end-of-turn save was never rolled")
	}
	if result.EndOfTurn == nil || len(result.EndOfTurn.Saves) != 1 {
		t.Errorf("end of turn = %+v", result.EndOfTurn)
	}
	if enc.CombatState.Round != 3 || enc.CombatState.Turn != 0 || result.NextCombatant != "Goblin" {
		t.Errorf("advanced to round %d turn %d (%q), want the goblin in round 3",
			enc.CombatState.Round, enc.CombatState.Turn, result.NextCombatant)
	}
	if h.encounters.saves == 0 {
		t.Error("the advance was not saved")
	}
	if len(h.events.appended) != 1 {
		t.Errorf("logged %d events, want the turn end recorded once", len(h.events.appended))
	}
}

func TestAdvancingAnInactiveEncounterIsRefused(t *testing.T) {
	h := newHarness(t, "unused")
	h.encounters.encounter.CombatState.Phase = models.PhaseNotStarted
	if _, err := h.service.AdvanceTurn(context.Background(), "camp1", "e1"); err == nil {
		t.Error("an encounter that has not started advanced")
	}
}

// A death save rolled in a fight has to reach the sheet, or the failures are
// forgotten the moment the encounter ends.
func TestDeathSavesReachTheSheet(t *testing.T) {
	h := newHarness(t, "unused")
	enc := h.encounters.encounter
	enc.CombatState.Turn = 1
	hero := h.hero()
	hero.Status = models.CombatantDying
	hero.HitPoints.Current = 0
	h.characters.characters["c1"].CombatStats.HitPoints.Current = 0
	h.dice(2) // a failure

	result, err := h.service.ResolveTurn(context.Background(), "camp1", "e1")
	if err != nil {
		t.Fatalf("ResolveTurn: %v", err)
	}
	if result.DeathSave == nil || result.DeathSave.Saves.Failures == 0 {
		t.Fatalf("death save = %+v, want a failure", result.DeathSave)
	}
	if len(h.characters.saveWrites) == 0 || h.characters.saveWrites[0].Failures != 1 {
		t.Errorf("death saves written = %+v, want one failure on the sheet", h.characters.saveWrites)
	}
}

// --- experience ------------------------------------------------------------------

// Monsters were worth experience nobody was ever paid.
func TestWinningAFightPaysTheParty(t *testing.T) {
	h := newHarness(t,
		`{"action":"Scimitar","target":"Thistle","rationale":"nearest"}`,
		"The goblin falls to a lucky blow.")
	// The goblin is the last foe and it is already down: the fight ends on
	// this turn.
	h.goblin().Status = models.CombatantDead

	result, err := h.service.ResolveTurn(context.Background(), "camp1", "e1")
	if err != nil {
		t.Fatalf("ResolveTurn: %v", err)
	}
	if result.Outcome != "victory" {
		t.Fatalf("outcome = %q, want victory", result.Outcome)
	}
	if result.XP == nil || result.XP.Total != 50 || result.XP.Share != 50 {
		t.Fatalf("xp = %+v, want the goblin's 50 to the one survivor", result.XP)
	}
	if got := h.characters.xpWrites["c1"]; got != 50 {
		t.Errorf("the sheet was paid %d experience", got)
	}
	if h.encounters.encounter.XPAward == nil {
		t.Error("the encounter does not remember paying out")
	}
	if !strings.Contains(h.events.appended[len(h.events.appended)-1].Narrative.DMInterpretation, "experience") {
		t.Error("the payout was not logged")
	}
}

// Paying twice for the same fight would let a party farm one goblin for ever.
func TestExperienceIsPaidOnceForAFight(t *testing.T) {
	h := newHarness(t, "unused")
	h.goblin().Status = models.CombatantDead
	h.encounters.encounter.CombatState.Turn = 1

	if _, err := h.service.AdvanceTurn(context.Background(), "camp1", "e1"); err != nil {
		t.Fatalf("AdvanceTurn: %v", err)
	}
	paid := h.characters.xpWrites["c1"]
	if paid == 0 {
		t.Fatal("the first advance paid nothing")
	}
	if _, err := h.service.AdvanceTurn(context.Background(), "camp1", "e1"); err != nil && !errors.Is(err, ErrCannotAdvance) {
		t.Fatalf("AdvanceTurn: %v", err)
	}
	if h.characters.xpWrites["c1"] != paid {
		t.Errorf("the party was paid twice: %d then %d", paid, h.characters.xpWrites["c1"])
	}
}

// A creature that ran away was still defeated -- the party is not cheated of
// the experience by a coward.
func TestAFledMonsterStillPaysExperience(t *testing.T) {
	h := newHarness(t, `{"action":"Scimitar","target":"Thistle","rationale":"too hurt","retreat":true}`)

	result, err := h.service.ResolveTurn(context.Background(), "camp1", "e1")
	if err != nil {
		t.Fatalf("ResolveTurn: %v", err)
	}
	if !result.Fled || result.Outcome != "victory" {
		t.Fatalf("result = %+v, want the goblin gone and the fight won", result)
	}
	if result.XP == nil || result.XP.Total != 50 {
		t.Errorf("xp = %+v, want the goblin's 50", result.XP)
	}
}

// A fight lost pays nothing.
func TestALostFightPaysNothing(t *testing.T) {
	h := newHarness(t, `{"action":"Scimitar","target":"Thistle","rationale":"finish them"}`, "The fighter falls.")
	h.hero().Status = models.CombatantDying
	h.hero().HitPoints.Current = 0
	h.characters.characters["c1"].CombatStats.HitPoints.Current = 0

	result, err := h.service.ResolveTurn(context.Background(), "camp1", "e1")
	if err != nil {
		t.Fatalf("ResolveTurn: %v", err)
	}
	if result.Outcome != "defeat" {
		t.Fatalf("outcome = %q, want defeat", result.Outcome)
	}
	if result.XP != nil || len(h.characters.xpWrites) != 0 {
		t.Errorf("a lost fight paid out: %+v", result.XP)
	}
}

// The part a table stops the game for: who just earned a level.
func TestThePayoutNamesWhoCanLevelUp(t *testing.T) {
	h := newHarness(t, "unused")
	h.goblin().Status = models.CombatantDead
	h.encounters.encounter.CombatState.Turn = 1
	// The fixture fighter is level 3: one goblin short of fourth.
	h.characters.characters["c1"].BasicInfo.ExperiencePoints = models.XPForLevel(4) - 50

	result, err := h.service.AdvanceTurn(context.Background(), "camp1", "e1")
	if err != nil {
		t.Fatalf("AdvanceTurn: %v", err)
	}
	if result.XP == nil || len(result.XP.ReadyToLevel) != 1 || result.XP.ReadyToLevel[0] != "Thistle" {
		t.Fatalf("xp = %+v, want Thistle ready to level", result.XP)
	}
	if !strings.Contains(result.XP.Summary(), "level up") {
		t.Errorf("summary = %q", result.XP.Summary())
	}
}

// A fight the party talked their way out of is still a fight they won.
func TestEndingAFightByHandPaysForIt(t *testing.T) {
	h := newHarness(t, "unused")

	ended, err := h.service.EndEncounter(context.Background(), "camp1", "e1", "victory")
	if err != nil {
		t.Fatalf("EndEncounter: %v", err)
	}
	if ended.XP == nil || ended.XP.Total != 50 {
		t.Fatalf("xp = %+v, want the goblin's 50", ended.XP)
	}
	if h.characters.xpWrites["c1"] != 50 {
		t.Errorf("the party was paid %d", h.characters.xpWrites["c1"])
	}
	if h.encounters.encounter.CombatState.Phase != models.PhaseEnded {
		t.Error("the encounter is still running")
	}

	// Ending it again pays nothing: the award is the record that it was paid.
	again, err := h.service.EndEncounter(context.Background(), "camp1", "e1", "victory")
	if err != nil {
		t.Fatalf("EndEncounter: %v", err)
	}
	if again.XP != nil || h.characters.xpWrites["c1"] != 50 {
		t.Errorf("a second ending paid again: %+v, total %d", again.XP, h.characters.xpWrites["c1"])
	}
}

// Ending in defeat pays nobody, however it was ended.
func TestEndingAFightInDefeatPaysNothing(t *testing.T) {
	h := newHarness(t, "unused")
	ended, err := h.service.EndEncounter(context.Background(), "camp1", "e1", "defeat")
	if err != nil {
		t.Fatalf("EndEncounter: %v", err)
	}
	if ended.XP != nil || len(h.characters.xpWrites) != 0 {
		t.Error("a lost fight paid out")
	}
}

// Sunbeam's blindness runs out as the caster's next turn begins, not at its end.
func TestBlindnessEndsWhenTheCastersTurnBegins(t *testing.T) {
	h := newHarness(t, "unused")
	enc := h.encounters.encounter
	// The goblin acts first, then the fighter: the fighter cast last round.
	sunbeam, _ := models.SpellByName("Sunbeam")
	for _, e := range sunbeam.EffectsOn("cb-hero", 14, models.TurnStamp{Round: 1, Turn: 1}) {
		h.goblin().AddEffect(e)
	}
	enc.CombatState.Round, enc.CombatState.Turn = 2, 0 // the goblin's turn

	if _, err := h.service.AdvanceTurn(context.Background(), "camp1", "e1"); err != nil {
		t.Fatalf("AdvanceTurn: %v", err)
	}
	if h.goblin().HasCondition(models.ConditionBlinded) {
		t.Error("the goblin is still blind after the caster's turn came round")
	}
}
