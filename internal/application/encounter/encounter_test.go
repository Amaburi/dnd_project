package encounter

import (
	"context"
	"strings"
	"testing"

	"github.com/dnd-campaign/manager/internal/domain/dice"
	"github.com/dnd-campaign/manager/internal/domain/models"
	"github.com/dnd-campaign/manager/internal/domain/rules"
	"github.com/dnd-campaign/manager/internal/infrastructure/ai"
)

// --- fakes -------------------------------------------------------------------

type fakeEncounters struct {
	encounter *models.CombatEncounter
	saves     int
}

func (f *fakeEncounters) GetEncounterByEncounterID(_ context.Context, _, _ string) (*models.CombatEncounter, error) {
	return f.encounter, nil
}

func (f *fakeEncounters) SaveEncounterState(_ context.Context, _ string, e *models.CombatEncounter) error {
	f.saves++
	f.encounter = e
	return nil
}

type fakeMonsters struct{ monsters map[string]*models.Monster }

func (f *fakeMonsters) GetMonsterByMonsterID(_ context.Context, _, monsterID string) (*models.Monster, error) {
	return f.monsters[monsterID], nil
}

func (f *fakeMonsters) UpdateHitPoints(_ context.Context, _, _ string, _ models.HitPoints) error {
	return nil
}

type fakeCharacters struct {
	characters  map[string]*models.Character
	hpWrites    []models.HitPoints
	saveWrites  []models.DeathSaves
	xpWrites    map[string]int
	spellWrites []models.Spells
}

func (f *fakeCharacters) UpdateSpellSlots(_ context.Context, _ string, spells models.Spells) error {
	f.spellWrites = append(f.spellWrites, spells)
	return nil
}

func (f *fakeCharacters) GetCharacterByCharacterID(_ context.Context, _, id string) (*models.Character, error) {
	return f.characters[id], nil
}

func (f *fakeCharacters) UpdateExperience(_ context.Context, characterID string, xp int) error {
	if f.xpWrites == nil {
		f.xpWrites = map[string]int{}
	}
	f.xpWrites[characterID] = xp
	return nil
}

func (f *fakeCharacters) UpdateVitals(_ context.Context, _, _ string, hp models.HitPoints, saves models.DeathSaves) error {
	f.saveWrites = append(f.saveWrites, saves)
	return f.updateHitPoints(hp)
}

func (f *fakeCharacters) updateHitPoints(hp models.HitPoints) error {
	f.hpWrites = append(f.hpWrites, hp)
	return nil
}

type fakeEvents struct{ appended []*models.StoryEvent }

func (f *fakeEvents) AppendEvent(_ context.Context, e *models.StoryEvent) error {
	f.appended = append(f.appended, e)
	return nil
}

// --- fixtures ----------------------------------------------------------------

func goblin() *models.Monster {
	bonus := 4
	return &models.Monster{
		MonsterID: "m1", CampaignID: "camp1", Name: "Goblin",
		Size: "Small", Type: "humanoid", ArmorClass: 15,
		HitPoints: models.HitPoints{Current: 7, Maximum: 7},
		HitDice:   "2d6",
		Speeds:    models.Speeds{Walk: 30},
		AbilityScores: models.AbilityScores{
			Strength: 8, Dexterity: 14, Constitution: 10,
			Intelligence: 10, Wisdom: 8, Charisma: 8,
		},
		ChallengeRating: 0.25,
		Actions: []models.MonsterAction{{
			Name: "Scimitar", AttackBonus: &bonus,
			DamageDice: "1d6+2", DamageType: models.DamageSlashing,
		}},
	}
}

func fighter() *models.Character {
	c := &models.Character{
		CharacterID: "c1", Name: "Thistle", Type: models.CharacterPlayer,
		BasicInfo: models.BasicInfo{
			Race: models.RaceHuman, Subrace: "standard", Background: models.BackgroundSoldier,
			Classes: []models.ClassLevel{{Class: models.ClassFighter, Subclass: "champion", Level: 3}},
		},
		AbilityScores: models.AbilityScores{
			Strength: 16, Dexterity: 14, Constitution: 14,
			Intelligence: 10, Wisdom: 12, Charisma: 10,
		},
	}
	c.ApplyClassDefaults()
	c.CombatStats.HitPoints = models.HitPoints{Current: 28, Maximum: 28}
	return c
}

func activeEncounter() *models.CombatEncounter {
	monster := goblin().ToCombatant("cb-goblin")
	monster.Initiative = 20
	hero := fighter().ToCombatant("cb-hero")
	hero.Initiative = 10

	return &models.CombatEncounter{
		EncounterID: "e1", CampaignID: "camp1", SessionID: "s1",
		Combatants: []models.Combatant{monster, hero},
		CombatState: models.CombatState{
			Phase: models.PhaseActive, Round: 1, Turn: 0,
		},
	}
}

type harness struct {
	service    *Service
	encounters *fakeEncounters
	characters *fakeCharacters
	events     *fakeEvents
	stub       *ai.StubClient
}

func newHarness(t *testing.T, replies ...string) *harness {
	t.Helper()

	narrator, stub := ai.NewStubService(replies...)
	encounters := &fakeEncounters{encounter: activeEncounter()}
	monsters := &fakeMonsters{monsters: map[string]*models.Monster{"m1": goblin()}}
	characters := &fakeCharacters{characters: map[string]*models.Character{"c1": fighter()}}
	events := &fakeEvents{}

	service := NewService(encounters, monsters, characters, events, narrator,
		rules.NewEngine(dice.NewSeeded(99)))
	return &harness{service: service, encounters: encounters,
		characters: characters, events: events, stub: stub}
}

// --- tests -------------------------------------------------------------------

// The gap this closes: nothing ever resolved a monster's turn. You could track
// whose turn it was and never play it, so every fight was one-sided.
func TestAMonsterTakesItsTurn(t *testing.T) {
	h := newHarness(t,
		`{"action":"Scimitar","target":"Thistle","rationale":"nearest"}`,
		"The goblin darts in, scimitar first.")

	result, err := h.service.ResolveTurn(context.Background(), "camp1", "e1")
	if err != nil {
		t.Fatalf("ResolveTurn: %v", err)
	}
	if result.Attack == nil {
		t.Fatal("the monster made no attack")
	}
	if result.Actor != "Goblin" || result.Target != "Thistle" {
		t.Errorf("%s attacked %s, want Goblin attacking Thistle", result.Actor, result.Target)
	}
	if result.Narration == "" {
		t.Error("the turn produced no narration")
	}
	if h.encounters.saves == 0 {
		t.Error("the encounter was never saved")
	}
	if len(h.events.appended) != 1 {
		t.Errorf("logged %d events, want one", len(h.events.appended))
	}
}

// Damage to a player character has to reach the character sheet, or the party
// heals itself by leaving the encounter.
func TestDamageToACharacterIsPersisted(t *testing.T) {
	// A natural 20 hits whatever the AC, then the damage die.
	h := newHarness(t,
		`{"action":"Scimitar","target":"Thistle","rationale":"nearest"}`,
		"The blade bites.")
	h.service.engine = rules.NewEngine(dice.NewScripted(20, 6))

	result, err := h.service.ResolveTurn(context.Background(), "camp1", "e1")
	if err != nil {
		t.Fatalf("ResolveTurn: %v", err)
	}
	if !result.Attack.Hit() {
		t.Fatalf("a natural 20 missed: %s", result.Attack.Summary())
	}
	if len(h.characters.hpWrites) != 1 {
		t.Fatalf("wrote hit points %d times, want once", len(h.characters.hpWrites))
	}
	if h.characters.hpWrites[0].Current >= 28 {
		t.Errorf("the character is still at %d hit points", h.characters.hpWrites[0].Current)
	}
}

// The turn must advance, or calling twice replays the same goblin for ever.
func TestTheTurnAdvances(t *testing.T) {
	h := newHarness(t,
		`{"action":"Scimitar","target":"Thistle","rationale":"nearest"}`,
		"A swing.")

	result, err := h.service.ResolveTurn(context.Background(), "camp1", "e1")
	if err != nil {
		t.Fatalf("ResolveTurn: %v", err)
	}
	if result.NextCombatant != "Thistle" {
		t.Errorf("next up is %q, want Thistle", result.NextCombatant)
	}
	if h.encounters.encounter.CombatState.Turn != 1 {
		t.Errorf("turn index = %d, want 1", h.encounters.encounter.CombatState.Turn)
	}
}

// A player's turn is theirs to take. Resolving it automatically would play the
// game for them.
func TestAPlayersTurnIsNotResolvedAutomatically(t *testing.T) {
	h := newHarness(t, "unused")
	h.encounters.encounter.CombatState.Turn = 1 // the fighter

	result, err := h.service.ResolveTurn(context.Background(), "camp1", "e1")
	if err != nil {
		t.Fatalf("ResolveTurn: %v", err)
	}
	if !result.AwaitingPlayer {
		t.Error("a player's turn should be reported as awaiting them")
	}
	if result.Attack != nil {
		t.Error("the service played the player's turn for them")
	}
	if len(h.stub.Requests) != 0 {
		t.Errorf("the provider was called %d times for a player's turn", len(h.stub.Requests))
	}
}

// A paralysed monster does nothing, and asking the model what it does is a
// call spent on an impossible question.
func TestAnIncapacitatedMonsterSkipsItsTurn(t *testing.T) {
	h := newHarness(t, "unused")
	h.encounters.encounter.Combatants[0].Conditions = []models.Condition{models.ConditionParalyzed}

	result, err := h.service.ResolveTurn(context.Background(), "camp1", "e1")
	if err != nil {
		t.Fatalf("ResolveTurn: %v", err)
	}
	if result.Attack != nil {
		t.Error("a paralysed monster attacked")
	}
	if !result.Skipped {
		t.Error("the turn was not reported as skipped")
	}
	if !strings.Contains(result.SkipReason, "paralyzed") {
		t.Errorf("skip reason = %q, want it to name the condition", result.SkipReason)
	}
	if len(h.stub.Requests) != 0 {
		t.Errorf("the provider was called %d times for a creature that cannot act", len(h.stub.Requests))
	}
	// The turn still passes: a skipped turn is still a turn.
	if h.encounters.encounter.CombatState.Turn != 1 {
		t.Errorf("turn index = %d, want the turn to have advanced", h.encounters.encounter.CombatState.Turn)
	}
}

// A fight that is over must end rather than roll initiative into an empty room.
func TestAnEncounterThatIsDecidedEnds(t *testing.T) {
	h := newHarness(t,
		`{"action":"Scimitar","target":"Thistle","rationale":"nearest"}`,
		"The last blow.")
	// The fighter is already down, so the party has nobody standing. The sheet
	// says so too: the source document is what the encounter refreshes from.
	h.encounters.encounter.Combatants[1].Status = models.CombatantDying
	h.encounters.encounter.Combatants[1].HitPoints.Current = 0
	h.characters.characters["c1"].CombatStats.HitPoints.Current = 0

	result, err := h.service.ResolveTurn(context.Background(), "camp1", "e1")
	if err != nil {
		t.Fatalf("ResolveTurn: %v", err)
	}
	if result.Outcome == "" {
		t.Error("a decided encounter reported no outcome")
	}
	if h.encounters.encounter.CombatState.Phase != models.PhaseEnded {
		t.Errorf("phase = %s, want ended", h.encounters.encounter.CombatState.Phase)
	}
}

// Resolving a turn in an encounter that has not started, or has finished, is a
// caller error rather than something to guess at.
func TestResolvingOutsideAnActiveEncounterIsRefused(t *testing.T) {
	for _, phase := range []models.CombatPhase{models.PhaseNotStarted, models.PhaseEnded} {
		h := newHarness(t, "unused")
		h.encounters.encounter.CombatState.Phase = phase

		if _, err := h.service.ResolveTurn(context.Background(), "camp1", "e1"); err == nil {
			t.Errorf("resolving a %s encounter should be refused", phase)
		}
	}
}

// A missing encounter is a 404's worth of information, not a panic.
func TestAMissingEncounterIsReported(t *testing.T) {
	h := newHarness(t, "unused")
	h.encounters.encounter = nil

	if _, err := h.service.ResolveTurn(context.Background(), "camp1", "nope"); err == nil {
		t.Error("a missing encounter should be an error")
	}
}

// A dying character rolls a death save on their turn. It is not a choice, so
// it is not "awaiting the player": leaving it to them means a character who
// never stabilises and never dies.
func TestADyingCharacterRollsADeathSave(t *testing.T) {
	h := newHarness(t)
	h.encounters.encounter.CombatState.Turn = 1
	down := &h.encounters.encounter.Combatants[1]
	down.Status = models.CombatantDying
	down.HitPoints.Current = 0
	h.characters.characters["c1"].CombatStats.HitPoints.Current = 0

	result, err := h.service.ResolveTurn(context.Background(), "camp1", "e1")
	if err != nil {
		t.Fatalf("ResolveTurn: %v", err)
	}
	if result.AwaitingPlayer {
		t.Error("a death save was left to the player to take")
	}
	if result.DeathSave == nil {
		t.Fatal("no death save was rolled")
	}
	if len(h.stub.Requests) != 0 {
		t.Errorf("the provider was called %d times for a death save", len(h.stub.Requests))
	}
	// The tally has to persist, or the character rolls the first save for ever.
	if len(h.characters.hpWrites) == 0 && h.encounters.saves == 0 {
		t.Error("nothing was persisted")
	}
}

// A stable character is unconscious but no longer dying: no save, no action.
func TestAStableCharacterSimplySkips(t *testing.T) {
	h := newHarness(t)
	h.encounters.encounter.CombatState.Turn = 1
	down := &h.encounters.encounter.Combatants[1]
	down.Status = models.CombatantStable
	down.HitPoints.Current = 0
	h.characters.characters["c1"].CombatStats.HitPoints.Current = 0

	result, err := h.service.ResolveTurn(context.Background(), "camp1", "e1")
	if err != nil {
		t.Fatalf("ResolveTurn: %v", err)
	}
	if result.DeathSave != nil {
		t.Error("a stable character rolled a death save")
	}
	if !result.Skipped {
		t.Error("a stable character's turn should be skipped")
	}
}

// The bug this closes: a player attacking through the action endpoint writes
// to the monster's statblock, while the encounter kept its own copy of the
// same creature's hit points. The goblin the party had beaten to 1 hit point
// came back to full on its own turn.
func TestCombatantHitPointsAreRefreshedFromTheirSource(t *testing.T) {
	h := newHarness(t,
		`{"action":"Scimitar","target":"Thistle","rationale":"nearest"}`,
		"A swing.")

	// The party wounded the goblin through the action endpoint: the statblock
	// knows, the encounter's stale copy does not.
	wounded := goblin()
	wounded.HitPoints.Current = 1
	h.service.monsters = &fakeMonsters{monsters: map[string]*models.Monster{"m1": wounded}}

	if _, err := h.service.ResolveTurn(context.Background(), "camp1", "e1"); err != nil {
		t.Fatalf("ResolveTurn: %v", err)
	}
	if got := h.encounters.encounter.Combatants[0].HitPoints.Current; got != 1 {
		t.Errorf("the goblin is at %d hit points in the encounter, want the statblock's 1", got)
	}
}

// The same for characters: healing outside combat has to be visible inside it.
func TestCharacterCombatantsAreRefreshedToo(t *testing.T) {
	h := newHarness(t,
		`{"action":"Scimitar","target":"Thistle","rationale":"nearest"}`,
		"A swing.")

	healed := fighter()
	healed.CombatStats.HitPoints.Current = 12
	h.service.characters = &fakeCharacters{characters: map[string]*models.Character{"c1": healed}}

	if _, err := h.service.ResolveTurn(context.Background(), "camp1", "e1"); err != nil {
		t.Fatalf("ResolveTurn: %v", err)
	}
	// 12 at the start of the turn, less whatever the goblin managed.
	if got := h.encounters.encounter.Combatants[1].HitPoints.Current; got > 12 {
		t.Errorf("the fighter is at %d hit points, want no more than the sheet's 12", got)
	}
}

// A held spell has to be at risk, or concentration is a label rather than a
// cost: the wizard holds Hold Person through every blow of the fight.
func TestDamageThreatensAHeldSpell(t *testing.T) {
	h := newHarness(t,
		`{"action":"Scimitar","target":"Thistle","rationale":"nearest"}`,
		"The blade bites deep.")
	// The fighter is holding Web on the goblin. Restrained is deliberate: a
	// restrained creature can still attack, so the goblin gets a turn -- which
	// is what puts the spell at risk in the first place.
	holder := h.characters.characters["c1"]
	holder.BeginConcentration(models.Concentration{
		Spell: "Web", Condition: models.ConditionRestrained,
		Targets: []string{"cb-goblin"},
	})
	h.encounters.encounter.Combatants[0].Conditions = []models.Condition{models.ConditionRestrained}

	// Restrained gives the goblin disadvantage, so two dice are rolled and the
	// lower kept: two 20s to hit regardless. A critical doubles the damage
	// dice, then a natural 1 fails the concentration save.
	h.service.engine = rules.NewEngine(dice.NewScripted(20, 20, 6, 6, 1))

	result, err := h.service.ResolveTurn(context.Background(), "camp1", "e1")
	if err != nil {
		t.Fatalf("ResolveTurn: %v", err)
	}
	if result.Concentration == nil {
		t.Fatal("damage forced no concentration save")
	}
	if !result.Concentration.Broken {
		t.Fatalf("a natural 1 held the spell: %+v", result.Concentration)
	}
	if holder.IsConcentrating() {
		t.Error("the character is still holding the spell")
	}
	// The condition the spell imposed has to lift with it, or the goblin stays
	// webbed for the rest of the campaign.
	if h.encounters.encounter.Combatants[0].HasCondition(models.ConditionRestrained) {
		t.Error("the goblin is still restrained after the spell ended")
	}
	if len(h.characters.spellWrites) == 0 {
		t.Error("the dropped concentration was never persisted")
	}
}

// A blow that misses threatens nothing.
func TestAMissDoesNotThreatenConcentration(t *testing.T) {
	h := newHarness(t,
		`{"action":"Scimitar","target":"Thistle","rationale":"nearest"}`,
		"The blade whistles past.")
	h.service.engine = rules.NewEngine(dice.NewScripted(1)) // a natural 1 misses

	holder := h.characters.characters["c1"]
	holder.BeginConcentration(models.Concentration{Spell: "Hold Person"})

	result, err := h.service.ResolveTurn(context.Background(), "camp1", "e1")
	if err != nil {
		t.Fatalf("ResolveTurn: %v", err)
	}
	if result.Attack.Hit() {
		t.Fatal("a natural 1 hit")
	}
	if result.Concentration != nil {
		t.Error("a miss forced a concentration save")
	}
	if !holder.IsConcentrating() {
		t.Error("a miss dropped the spell")
	}
}

// --- multiattack, retreat, surprise -----------------------------------------

func owlbear() *models.Monster {
	beak, claws := 7, 7
	return &models.Monster{
		MonsterID: "m2", CampaignID: "camp1", Name: "Owlbear",
		Size: models.SizeLarge, Type: "monstrosity", ArmorClass: 13,
		HitPoints: models.HitPoints{Current: 59, Maximum: 59}, HitDice: "7d10+21",
		Speeds: models.Speeds{Walk: 40},
		AbilityScores: models.AbilityScores{
			Strength: 20, Dexterity: 12, Constitution: 17, Intelligence: 3, Wisdom: 12, Charisma: 7,
		},
		ChallengeRating: 3,
		Actions: []models.MonsterAction{
			{Name: "Multiattack", Multiattack: []models.MultiattackPart{
				{ActionName: "Beak", Count: 1}, {ActionName: "Claws", Count: 1}}},
			{Name: "Beak", AttackBonus: &beak, DamageDice: "1d10+5", DamageType: models.DamagePiercing},
			{Name: "Claws", AttackBonus: &claws, DamageDice: "2d8+5", DamageType: models.DamageSlashing},
		},
	}
}

// owlbearHarness is a fight between an owlbear and two party members.
func owlbearHarness(t *testing.T, replies ...string) *harness {
	t.Helper()
	h := newHarness(t, replies...)

	bear := owlbear().ToCombatant("m2")
	bear.Initiative = 20
	first := fighter().ToCombatant("c1")
	first.Initiative = 10

	second := fighter()
	second.CharacterID, second.Name = "c2", "Wren"
	secondCombatant := second.ToCombatant("c2")
	secondCombatant.Initiative = 5

	h.encounters.encounter.Combatants = []models.Combatant{bear, first, secondCombatant}
	h.service.monsters = &fakeMonsters{monsters: map[string]*models.Monster{"m2": owlbear()}}
	h.characters.characters["c2"] = second
	return h
}

// The bug this closes: tactics skipped multiattack entirely, so every monster
// that should attack twice attacked once and fought at half strength.
func TestMultiattackMakesEveryAttack(t *testing.T) {
	h := owlbearHarness(t,
		`{"action":"Multiattack","target":"Thistle","rationale":"maul the nearest"}`,
		"Beak and claws, one after the other.")

	result, err := h.service.ResolveTurn(context.Background(), "camp1", "e1")
	if err != nil {
		t.Fatalf("ResolveTurn: %v", err)
	}
	if !result.Multiattack {
		t.Error("the turn was not reported as a multiattack")
	}
	if len(result.Attacks) != 2 {
		t.Fatalf("made %d attacks, want beak and claws", len(result.Attacks))
	}
	if result.Attacks[0].Weapon != "Beak" || result.Attacks[1].Weapon != "Claws" {
		t.Errorf("attacks = %s then %s", result.Attacks[0].Weapon, result.Attacks[1].Weapon)
	}
	// One tactics call and one narration, however many attacks.
	if len(h.stub.Requests) != 2 {
		t.Errorf("the provider was called %d times, want 2", len(h.stub.Requests))
	}
}

// Attacks in a multiattack may be split; one that has dropped its target moves
// on rather than swinging at a body.
func TestMultiattackMovesOnWhenTheTargetDrops(t *testing.T) {
	h := owlbearHarness(t,
		`{"action":"Multiattack","target":"Thistle","rationale":"finish him"}`,
		"The beak drops one; the claws find the other.")
	h.characters.characters["c1"].CombatStats.HitPoints.Current = 1
	// A natural 20 to hit, maximum beak damage, then another natural 20.
	h.service.engine = rules.NewEngine(dice.NewScripted(20, 10, 10, 20, 8, 8, 8, 8))

	result, err := h.service.ResolveTurn(context.Background(), "camp1", "e1")
	if err != nil {
		t.Fatalf("ResolveTurn: %v", err)
	}
	if len(result.Attacks) != 2 {
		t.Fatalf("made %d attacks", len(result.Attacks))
	}
	if result.Attacks[0].Target != "Thistle" {
		t.Errorf("the beak hit %q, want Thistle", result.Attacks[0].Target)
	}
	if result.Attacks[1].Target != "Wren" {
		t.Errorf("the claws went to %q after Thistle dropped, want Wren", result.Attacks[1].Target)
	}
}

// Every hit is its own instance of damage and its own concentration save.
func TestEachHitThreatensConcentrationSeparately(t *testing.T) {
	h := owlbearHarness(t,
		`{"action":"Multiattack","target":"Thistle","rationale":"maul"}`,
		"Two blows land.")
	holder := h.characters.characters["c1"]
	holder.CombatStats.HitPoints = models.HitPoints{Current: 200, Maximum: 200}
	holder.BeginConcentration(models.Concentration{Spell: "Bless"})
	h.encounters.encounter.Combatants[1].HitPoints = holder.CombatStats.HitPoints

	// Beak: 20 to hit, 1 damage die, then a 20 on the save -- holds.
	// Claws: 20 to hit, 1, 1, 1, 1 damage, then a 1 on the save -- breaks.
	h.service.engine = rules.NewEngine(dice.NewScripted(20, 1, 1, 20, 20, 1, 1, 1, 1, 1))

	result, err := h.service.ResolveTurn(context.Background(), "camp1", "e1")
	if err != nil {
		t.Fatalf("ResolveTurn: %v", err)
	}
	if len(result.ConcentrationChecks) != 2 {
		t.Fatalf("rolled %d concentration saves, want one per hit", len(result.ConcentrationChecks))
	}
	if result.ConcentrationChecks[0].Broken {
		t.Error("the first save, a natural 20, broke concentration")
	}
	if !result.ConcentrationChecks[1].Broken {
		t.Error("the second save, a natural 1, held concentration")
	}
	if holder.IsConcentrating() {
		t.Error("the character is still concentrating")
	}
}

// A monster that wants out takes the Disengage action and leaves -- and the
// fight it leaves can end because of it.
func TestARetreatingMonsterDisengagesAndFlees(t *testing.T) {
	h := newHarness(t, `{"action":"Scimitar","target":"Thistle","rationale":"too hurt","retreat":true}`)

	result, err := h.service.ResolveTurn(context.Background(), "camp1", "e1")
	if err != nil {
		t.Fatalf("ResolveTurn: %v", err)
	}
	if !result.Fled {
		t.Fatal("the retreat was ignored")
	}
	if result.Attack != nil {
		t.Error("a fleeing goblin also attacked")
	}
	goblin := h.encounters.encounter.Combatants[0]
	if goblin.Status != models.CombatantFled {
		t.Errorf("status = %q, want fled", goblin.Status)
	}
	// The only enemy is gone, so the party has won.
	if result.Outcome != "victory" {
		t.Errorf("outcome = %q, want victory with the last enemy fled", result.Outcome)
	}
	// Only the tactics call: a retreat is described by the engine, not paid for.
	if len(h.stub.Requests) != 1 {
		t.Errorf("the provider was called %d times, want only for tactics", len(h.stub.Requests))
	}
}

// A surprised monster loses its first turn, and the tactics model is not asked.
func TestASurprisedMonsterLosesItsFirstTurn(t *testing.T) {
	h := newHarness(t, "unused")
	h.encounters.encounter.Combatants[0].Surprised = true

	result, err := h.service.ResolveTurn(context.Background(), "camp1", "e1")
	if err != nil {
		t.Fatalf("ResolveTurn: %v", err)
	}
	if !result.Skipped || !strings.Contains(result.SkipReason, "surprised") {
		t.Errorf("result = %+v, want a turn skipped for surprise", result)
	}
	if len(h.stub.Requests) != 0 {
		t.Error("the provider was consulted for a surprised creature")
	}
	if h.encounters.encounter.Combatants[0].Surprised {
		t.Error("surprise survived the turn it was spent on")
	}
}

// --- reactions ----------------------------------------------------------------

// A player's reaction is theirs to take, so it is declared rather than
// automatic: the UI says "the goblin ran past you" and the player swings.
func TestAPlayerTakesADeclaredOpportunityAttack(t *testing.T) {
	h := newHarness(t, "Thistle's blade catches the goblin as it bolts.")
	// It is the goblin's turn; the reaction happens during it.
	h.encounters.encounter.CombatState.Turn = 0
	sword := models.InventoryItem{ItemID: "ls", Key: "longsword", Name: "Longsword", Kind: models.ItemWeapon, Quantity: 1,
		Weapon: &models.WeaponProperties{Category: models.WeaponMartial, DamageDice: "1d8", DamageType: models.DamageSlashing}}
	h.characters.characters["c1"].Inventory = []models.InventoryItem{sword}
	h.characters.characters["c1"].Equipment.Weapons = []models.InventoryItem{sword}
	h.encounters.encounter.Combatants[1].StartTurn()

	// Combatant ids, as a UI reads them off the encounter document.
	result, err := h.service.OpportunityAttack(context.Background(), "camp1", "e1", "cb-hero", "cb-goblin", "")
	if err != nil {
		t.Fatalf("OpportunityAttack: %v", err)
	}
	if result.Attack == nil {
		t.Fatal("no attack was made")
	}
	if !h.encounters.encounter.Combatants[1].ReactionUsed {
		t.Error("the reaction was not spent")
	}
	// A reaction does not end or advance anyone's turn.
	if h.encounters.encounter.CombatState.Turn != 0 {
		t.Errorf("the turn advanced to %d on a reaction", h.encounters.encounter.CombatState.Turn)
	}

	if _, err := h.service.OpportunityAttack(context.Background(), "camp1", "e1", "cb-hero", "cb-goblin", ""); err == nil {
		t.Error("a second reaction in the same round was allowed")
	}
}

// Monsters use the same route when the DM declares a provocation.
func TestAMonsterTakesADeclaredOpportunityAttack(t *testing.T) {
	h := newHarness(t, "The goblin slashes as Thistle passes.")
	h.encounters.encounter.Combatants[0].StartTurn()

	result, err := h.service.OpportunityAttack(context.Background(), "camp1", "e1", "cb-goblin", "cb-hero", "")
	if err != nil {
		t.Fatalf("OpportunityAttack: %v", err)
	}
	if result.Attack == nil || result.Attack.Weapon != "Scimitar" {
		t.Errorf("attack = %+v, want the goblin's scimitar", result.Attack)
	}
}

// An opportunity attack is against an enemy. Swinging at an ally is not one.
func TestAnOpportunityAttackMustBeAgainstAnEnemy(t *testing.T) {
	h := owlbearHarness(t, "unused")
	if _, err := h.service.OpportunityAttack(context.Background(), "camp1", "e1", "c1", "c2", ""); err == nil {
		t.Error("an opportunity attack against an ally was allowed")
	}
}
