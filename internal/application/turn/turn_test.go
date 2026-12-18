package turn

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/dnd-campaign/manager/internal/application/memory"
	"github.com/dnd-campaign/manager/internal/domain/dice"
	"github.com/dnd-campaign/manager/internal/domain/models"
	"github.com/dnd-campaign/manager/internal/domain/rules"
	"github.com/dnd-campaign/manager/internal/infrastructure/ai"
)

// --- fakes -----------------------------------------------------------------
//
// Narrow enough to be obvious, which is the point of the interfaces: the
// orchestration is what needs testing and a database would only obscure it.

type fakeCharacters struct {
	character *models.Character
	saved     []models.Spells

	// party is everyone else in the campaign, for spells aimed at an ally.
	party           []*models.Character
	hpWrites        map[string]models.HitPoints
	saveWrites      map[string]models.DeathSaves
	inventoryWrites [][]models.InventoryItem
	features        [][]models.Feature
}

func (f *fakeCharacters) UpdateFeatures(_ context.Context, _ string, features []models.Feature) error {
	f.features = append(f.features, append([]models.Feature(nil), features...))
	return nil
}

func (f *fakeCharacters) GetCharactersByCampaign(context.Context, string) ([]*models.Character, error) {
	return append([]*models.Character{f.character}, f.party...), nil
}

func (f *fakeCharacters) UpdateInventory(_ context.Context, _ string, inventory []models.InventoryItem) error {
	f.inventoryWrites = append(f.inventoryWrites, append([]models.InventoryItem(nil), inventory...))
	return nil
}

func (f *fakeCharacters) UpdateVitals(_ context.Context, _, characterID string, hp models.HitPoints, saves models.DeathSaves) error {
	if f.saveWrites == nil {
		f.saveWrites = map[string]models.DeathSaves{}
	}
	f.saveWrites[characterID] = saves
	return f.updateHitPoints(characterID, hp)
}

func (f *fakeCharacters) updateHitPoints(characterID string, hp models.HitPoints) error {
	if f.hpWrites == nil {
		f.hpWrites = map[string]models.HitPoints{}
	}
	f.hpWrites[characterID] = hp
	return nil
}

type fakeFights struct {
	encounter *models.CombatEncounter
	saves     int
}

func (f *fakeFights) GetActiveEncounter(context.Context, string) (*models.CombatEncounter, error) {
	return f.encounter, nil
}

func (f *fakeFights) SaveEncounterState(_ context.Context, _ string, e *models.CombatEncounter) error {
	f.saves++
	f.encounter = e
	return nil
}

func (f *fakeCharacters) GetCharacterByCharacterID(context.Context, string, string) (*models.Character, error) {
	return f.character, nil
}

func (f *fakeCharacters) UpdateSpellSlots(_ context.Context, _ string, spells models.Spells) error {
	f.saved = append(f.saved, spells)
	return nil
}

type fakeMonsters struct {
	monsters []*models.Monster
	writes   []models.HitPoints
}

func (f *fakeMonsters) GetMonstersByCampaign(context.Context, string) ([]*models.Monster, error) {
	return f.monsters, nil
}

func (f *fakeMonsters) UpdateHitPoints(_ context.Context, _, _ string, hp models.HitPoints) error {
	f.writes = append(f.writes, hp)
	return nil
}

// hpWrites reads better at a call site than .writes does.
func (f *fakeMonsters) hpWrites() []models.HitPoints { return f.writes }

type fakeSessions struct{ session *models.Session }

func (f *fakeSessions) GetActiveSession(context.Context, string) (*models.Session, error) {
	return f.session, nil
}

type fakeNPCs struct {
	npcs  map[string]*models.NPC
	saved []*models.NPC
}

func (f *fakeNPCs) GetNPCsByCampaign(context.Context, string) ([]*models.NPC, error) {
	out := make([]*models.NPC, 0, len(f.npcs))
	for _, npc := range f.npcs {
		out = append(out, npc)
	}
	return out, nil
}

func (f *fakeNPCs) GetNPCByName(_ context.Context, _, name string) (*models.NPC, error) {
	return f.npcs[strings.ToLower(name)], nil
}

func (f *fakeNPCs) SaveMemory(_ context.Context, _ string, npc *models.NPC) error {
	f.saved = append(f.saved, npc)
	return nil
}

type fakePlaces struct {
	location *models.Location
	saved    []*models.Location
}

func (f *fakePlaces) GetCurrentLocation(context.Context, string) (*models.Location, error) {
	return f.location, nil
}

func (f *fakePlaces) SaveLocation(_ context.Context, _ string, l *models.Location) error {
	f.saved = append(f.saved, l)
	return nil
}

type fakeEvents struct {
	appended []*models.StoryEvent
	history  []*models.StoryEvent
}

func (f *fakeEvents) AppendEvent(_ context.Context, event *models.StoryEvent) error {
	f.appended = append(f.appended, event)
	return nil
}

func (f *fakeEvents) GetRecentEvents(context.Context, string, int) ([]*models.StoryEvent, error) {
	return f.history, nil
}

func (f *fakeEvents) GetEventsSince(_ context.Context, _ string, since time.Time, _ int) ([]*models.StoryEvent, error) {
	var out []*models.StoryEvent
	for _, e := range f.history {
		if e.Timestamp.After(since) {
			out = append(out, e)
		}
	}
	return out, nil
}

// --- fixtures ---------------------------------------------------------------

func rapier() models.InventoryItem {
	return models.InventoryItem{
		ItemID: "w1", Key: "rapier", Name: "Rapier", Kind: models.ItemWeapon,
		Weapon: &models.WeaponProperties{
			Category: models.WeaponMartial, DamageDice: "1d8",
			DamageType: models.DamagePiercing,
			Properties: []models.WeaponProperty{models.PropertyFinesse},
		},
	}
}

func hero() *models.Character {
	c := &models.Character{
		CampaignID: "camp1", CharacterID: "ch1", Name: "Thistle", Type: models.CharacterPlayer,
		BasicInfo: models.BasicInfo{
			Race: models.RaceHalfling, Subrace: "lightfoot",
			Background: models.BackgroundCriminal,
			Classes:    []models.ClassLevel{{Class: models.ClassRogue, Subclass: "thief", Level: 5}},
		},
		AbilityScores: models.AbilityScores{
			Strength: 10, Dexterity: 18, Constitution: 14,
			Intelligence: 12, Wisdom: 13, Charisma: 11,
		},
		Skills: models.SkillProficiencies{models.SkillStealth: models.ProficiencyExpertise},
		Proficiencies: models.Proficiencies{
			Weapons: []string{models.ProfSimpleWeapons, "rapier"},
		},
		Inventory:   []models.InventoryItem{rapier()},
		Equipment:   models.Equipment{Weapons: []models.InventoryItem{rapier()}},
		CombatStats: models.CombatStats{HitPoints: models.HitPoints{Current: 33, Maximum: 33}},
	}
	c.ApplyClassDefaults()
	return c
}

func goblin() *models.Monster {
	for _, m := range models.SRDMonsters() {
		if m.MonsterID == "srd_goblin" {
			copy := m
			copy.CampaignID = "camp1"
			copy.HitPoints = models.HitPoints{Current: 30, Maximum: 30} // survives one hit
			return &copy
		}
	}
	panic("goblin missing")
}

type harness struct {
	service    *Service
	monsters   *fakeMonsters
	characters *fakeCharacters
	npcs       *fakeNPCs
	places     *fakePlaces
	fights     *fakeFights
	events     *fakeEvents
	stub       *ai.StubClient
}

// newHarness wires a turn service whose only randomness is a fixed seed and
// whose only model is a stub, so a whole turn is reproducible and free.
func newHarness(t *testing.T, replies ...string) *harness {
	t.Helper()

	narrator, stub := ai.NewStubService(replies...)
	monsters := &fakeMonsters{monsters: []*models.Monster{goblin()}}
	events := &fakeEvents{}
	sessions := &fakeSessions{session: &models.Session{
		SessionID: "s1", CampaignID: "camp1", SessionNumber: 3,
		Status:   models.SessionStatusInProgress,
		Location: models.SessionLocation{CurrentLocation: "the wine cellar"},
	}}

	characters := &fakeCharacters{character: hero()}
	npcs := &fakeNPCs{npcs: map[string]*models.NPC{}}
	places := &fakePlaces{}
	service := NewService(
		characters, monsters, sessions, events,
		narrator, rules.NewEngine(dice.NewSeeded(1337)),
	)
	service.NPCs = npcs
	service.Places = places
	return &harness{service: service, monsters: monsters, characters: characters,
		npcs: npcs, places: places, events: events, stub: stub}
}

func request(input string) *Request {
	return &Request{CampaignID: "camp1", CharacterID: "ch1", Input: input, Scene: "a damp cellar"}
}

// --- tests ------------------------------------------------------------------

// The whole point of this package: one sentence in, a resolved and logged turn
// out. Before it, the parser, the engine and the log never spoke to each other.
func TestAttackTurnResolvesPersistsAndLogs(t *testing.T) {
	h := newHarness(t,
		`{"action":"attack","target":"Goblin","weapon":"Rapier","confidence":"high"}`,
		"The rapier slips between the goblin's ribs.",
	)

	result, err := h.service.TakeAction(context.Background(), request("I stab the goblin"))
	if err != nil {
		t.Fatalf("TakeAction: %v", err)
	}

	if result.Attack == nil {
		t.Fatal("no attack was resolved")
	}
	if result.Narration == "" {
		t.Error("no narration returned")
	}
	if result.NeedsClarification {
		t.Error("a clear sentence asked for clarification")
	}

	// Damage reached the monster and was written back.
	if len(h.monsters.writes) != 1 {
		t.Fatalf("hit points written %d times, want once", len(h.monsters.writes))
	}
	if h.monsters.writes[0].Current >= 30 {
		t.Errorf("monster is at %d hit points; the attack did not stick", h.monsters.writes[0].Current)
	}

	// And the turn was logged.
	if len(h.events.appended) != 1 {
		t.Fatalf("appended %d events, want one", len(h.events.appended))
	}
	event := h.events.appended[0]
	if event.SessionID != "s1" || event.CampaignID != "camp1" {
		t.Errorf("event is attached to %s/%s", event.CampaignID, event.SessionID)
	}
	if event.EventType != "combat_action" {
		t.Errorf("event type = %q, want combat_action", event.EventType)
	}
	if event.Trigger.PlayerInput != "I stab the goblin" {
		t.Errorf("event lost the player's words: %q", event.Trigger.PlayerInput)
	}
	if event.Narrative.AIGeneratedText != result.Narration {
		t.Error("the logged prose differs from what was returned")
	}
	// The engine's verdict is stored beside the prose so a later reader can
	// see what happened, not only how it was told.
	if !strings.Contains(event.Narrative.DMInterpretation, "Thistle") {
		t.Errorf("engine verdict not logged: %q", event.Narrative.DMInterpretation)
	}
	if event.Narrative.DiceResults == nil || event.Narrative.DiceResults.Roll.Natural == 0 {
		t.Error("the attack roll was not logged, so dice history stays empty")
	}
	if len(event.GameStateChanges.HPChanges) != 1 {
		t.Error("the hit point change was not recorded on the event")
	}
}

func TestSkillCheckTurnLogsTheRoll(t *testing.T) {
	h := newHarness(t,
		`{"action":"skill_check","skill":"stealth","suggested_dc":15,"confidence":"high"}`,
		"Thistle folds into the shadow of a wine rack.",
	)

	result, err := h.service.TakeAction(context.Background(), request("I sneak past the guard"))
	if err != nil {
		t.Fatalf("TakeAction: %v", err)
	}

	if result.Check == nil {
		t.Fatal("no check was resolved")
	}
	if result.Check.Skill != models.SkillStealth {
		t.Errorf("skill = %q, want stealth", result.Check.Skill)
	}
	if result.Check.DC != 15 {
		t.Errorf("DC = %d, want the parser's suggested 15", result.Check.DC)
	}
	if result.Attack != nil {
		t.Error("a skill check produced an attack")
	}

	event := h.events.appended[0]
	if event.EventType != "dice_roll" {
		t.Errorf("event type = %q, want dice_roll", event.EventType)
	}
	// This is what makes dice history accrue: the roll is on the event, and
	// the repository folds it into the session's totals.
	if event.Narrative.DiceResults == nil {
		t.Fatal("the check roll was not logged")
	}
	if event.Narrative.DiceResults.Roll.Natural < 1 || event.Narrative.DiceResults.Roll.Natural > 20 {
		t.Errorf("logged natural roll = %d", event.Narrative.DiceResults.Roll.Natural)
	}
}

// A narrative turn still logs, which is what gives the campaign continuity
// between the moments that need dice.
func TestNarrativeTurnStillLogs(t *testing.T) {
	h := newHarness(t,
		`{"action":"narrative","confidence":"high"}`,
		"Dust hangs in the lamplight. Racks of bottles recede into the dark.",
	)

	result, err := h.service.TakeAction(context.Background(), request("I look around the cellar"))
	if err != nil {
		t.Fatalf("TakeAction: %v", err)
	}

	if result.Check != nil || result.Attack != nil {
		t.Error("a narrative action resolved mechanics")
	}
	if len(h.events.appended) != 1 {
		t.Fatalf("appended %d events, want one", len(h.events.appended))
	}
	if h.events.appended[0].EventType != "narrative" {
		t.Errorf("event type = %q, want narrative", h.events.appended[0].EventType)
	}
}

// The history is what the campaign remembers; the narrator must be shown it.
func TestRecentHistoryReachesTheNarrator(t *testing.T) {
	h := newHarness(t,
		`{"action":"narrative","confidence":"high"}`,
		"prose",
	)
	h.events.history = []*models.StoryEvent{
		{Narrative: models.NarrativeInfo{AIGeneratedText: "The cellar door groans open."}},
		{Narrative: models.NarrativeInfo{AIGeneratedText: "Something scuttles behind the racks."}},
	}

	if _, err := h.service.TakeAction(context.Background(), request("I listen")); err != nil {
		t.Fatalf("TakeAction: %v", err)
	}

	// Two calls were made: the parse and the narration. Both should have been
	// told what happened recently.
	if h.stub.CallCount() != 2 {
		t.Fatalf("made %d model calls, want 2 (parse then narrate)", h.stub.CallCount())
	}
	prompt := h.stub.LastPrompt()
	if !strings.Contains(prompt, "scuttles behind the racks") {
		t.Errorf("the narrator was not shown recent history:\n%s", prompt)
	}
}

// A sentence that cannot be read is a question, and a question is not an event.
func TestUnclearTurnAsksAndLogsNothing(t *testing.T) {
	h := newHarness(t,
		`{"action":"unclear","confidence":"low","clarification":"Which of the two goblins?"}`,
	)

	result, err := h.service.TakeAction(context.Background(), request("I attack it"))
	if err != nil {
		t.Fatalf("TakeAction: %v", err)
	}

	if !result.NeedsClarification {
		t.Error("an unreadable sentence should ask for clarification")
	}
	if !strings.Contains(result.Clarification, "two goblins") {
		t.Errorf("clarification = %q", result.Clarification)
	}
	if len(h.events.appended) != 0 {
		t.Error("a question was written into the campaign's history")
	}
	if len(h.monsters.writes) != 0 {
		t.Error("an unresolved turn changed the game state")
	}
	// Only the parse call was made; narration was never attempted.
	if h.stub.CallCount() != 1 {
		t.Errorf("made %d model calls, want only the parse", h.stub.CallCount())
	}
}

// An intent naming a weapon the character lacks is repaired into a question by
// the AI layer, so the engine never sees it.
func TestHallucinatedWeaponNeverReachesTheEngine(t *testing.T) {
	h := newHarness(t,
		`{"action":"attack","target":"Goblin","weapon":"Greatsword","confidence":"high"}`,
	)

	result, err := h.service.TakeAction(context.Background(), request("I swing my greatsword"))
	if err != nil {
		t.Fatalf("TakeAction: %v", err)
	}

	if !result.NeedsClarification {
		t.Fatal("an impossible weapon should become a question")
	}
	if len(h.monsters.writes) != 0 {
		t.Error("a hallucinated attack changed the game state")
	}
}

// Without a session there is nowhere to log a turn, and an unlogged turn is
// exactly the gap this package closes.
func TestTurnRequiresAnActiveSession(t *testing.T) {
	narrator, _ := ai.NewStubService(`{"action":"narrative","confidence":"high"}`)
	service := NewService(
		&fakeCharacters{character: hero()},
		&fakeMonsters{},
		&fakeSessions{session: nil},
		&fakeEvents{},
		narrator, rules.NewEngine(dice.NewSeeded(1)),
	)

	_, err := service.TakeAction(context.Background(), request("I look around"))
	if err == nil {
		t.Fatal("a turn without a session should be refused")
	}
	if !strings.Contains(err.Error(), "session") {
		t.Errorf("error %q does not explain the missing session", err)
	}
}

func TestTurnRejectsEmptyInput(t *testing.T) {
	h := newHarness(t, `{"action":"narrative","confidence":"high"}`)

	if _, err := h.service.TakeAction(context.Background(), request("   ")); err == nil {
		t.Error("an empty sentence should be refused before any call is made")
	}
	if h.stub.CallCount() != 0 {
		t.Error("a model call was made for an empty sentence")
	}
}

// Dead creatures are not offered as targets, so the parser cannot pick one.
func TestDeadMonstersAreNotTargets(t *testing.T) {
	h := newHarness(t, `{"action":"narrative","confidence":"high"}`, "prose")
	h.monsters.monsters[0].HitPoints = models.HitPoints{Current: 0, Maximum: 30}

	if _, err := h.service.TakeAction(context.Background(), request("I look around")); err != nil {
		t.Fatalf("TakeAction: %v", err)
	}

	// The parse prompt lists targets; a corpse should not be among them.
	prompt := h.stub.Requests[0].Messages[1].Content
	if strings.Contains(prompt, "Targets in play: Goblin") {
		t.Errorf("a dead creature was offered as a target:\n%s", prompt)
	}
}

// Cost and tokens are summed across both calls, which is what the session's
// running total is built from.
func TestTurnReportsCombinedUsage(t *testing.T) {
	h := newHarness(t,
		`{"action":"narrative","confidence":"high"}`,
		"prose",
	)

	result, err := h.service.TakeAction(context.Background(), request("I look around"))
	if err != nil {
		t.Fatalf("TakeAction: %v", err)
	}

	// The stub reports 150 tokens per call, and two calls were made.
	if result.TokensUsed != 300 {
		t.Errorf("tokens = %d, want both calls counted", result.TokensUsed)
	}
	if result.Cost <= 0 {
		t.Error("cost was not accumulated")
	}
	if h.events.appended[0].Metadata.CostUSD != result.Cost {
		t.Error("the logged cost differs from the reported one")
	}
	if result.Elapsed <= 0 {
		t.Error("elapsed time was not measured")
	}
}

// The same seed and the same replies must produce the same turn, or a rules
// change cannot be told apart from noise.
func TestTurnIsReproducible(t *testing.T) {
	run := func() string {
		h := newHarness(t,
			`{"action":"attack","target":"Goblin","weapon":"Rapier","confidence":"high"}`,
			"prose",
		)
		result, err := h.service.TakeAction(context.Background(), request("I stab the goblin"))
		if err != nil {
			t.Fatalf("TakeAction: %v", err)
		}
		return result.Attack.Summary()
	}

	if run() != run() {
		t.Error("the same seed produced a different turn")
	}
}

// The history a turn sends is budgeted now, not an unbounded dump of the log.
// Without this, a long campaign eventually sends a request the provider
// refuses -- and it refuses the whole turn, not just the history.
func TestTurnBudgetsTheHistoryItSends(t *testing.T) {
	h := newHarness(t, `{"action":"narrative","confidence":"high"}`, "You look around.")
	for i := 1; i <= 60; i++ {
		h.events.history = append(h.events.history, &models.StoryEvent{
			SequenceNumber: i,
			Narrative: models.NarrativeInfo{
				AIGeneratedText: fmt.Sprintf("event %d: the party walked onward through a long and rainy stretch of moor", i),
			},
		})
	}

	budgeted := memory.New(h.events, nil, nil)
	budgeted.Budget = memory.Budget{MaxTokens: 120, MinRecent: 2}
	h.service.Memory = budgeted

	if _, err := h.service.TakeAction(context.Background(), request("I look around")); err != nil {
		t.Fatalf("TakeAction: %v", err)
	}

	prompt := h.stub.LastPrompt()
	if strings.Contains(prompt, "event 1:") {
		t.Error("the oldest event survived a budget that should have cut it")
	}
	if !strings.Contains(prompt, "event 60:") {
		t.Error("the newest event was cut, which is the one thing the budget must never do")
	}
	if !strings.Contains(prompt, "earlier events are omitted") {
		t.Error("the elided history was not disclosed, so the DM reads it as the whole campaign")
	}
}

// A campaign with a rolling summary must send it: that is the only thing that
// remembers session one once session ten is under way.
func TestTurnSendsTheRollingSummary(t *testing.T) {
	h := newHarness(t, `{"action":"narrative","confidence":"high"}`, "You look around.")
	h.service.Memory = staticMemory{summary: "Act one: the party cleared the goblin cave and freed Sildar."}

	if _, err := h.service.TakeAction(context.Background(), request("I look around")); err != nil {
		t.Fatalf("TakeAction: %v", err)
	}
	if !strings.Contains(h.stub.LastPrompt(), "freed Sildar") {
		t.Errorf("the rolling summary never reached the prompt:\n%s", h.stub.LastPrompt())
	}
}

type staticMemory struct{ summary string }

func (s staticMemory) Build(context.Context, string) (memory.Context, error) {
	return memory.Assemble(memory.Sources{Summary: s.summary}, memory.Budget{}), nil
}

type fakeCompactor struct {
	calls int
	err   error
}

func (f *fakeCompactor) Compact(context.Context, string) (bool, error) {
	f.calls++
	return f.err == nil, f.err
}

// Compaction is self-regulating: it runs when the budget actually starts
// cutting history, and not before. A fixed "every N turns" would either
// summarise nothing or pay for a provider call the campaign did not need.
func TestCompactionRunsOnlyWhenHistoryIsBeingDropped(t *testing.T) {
	short := newHarness(t, `{"action":"narrative","confidence":"high"}`, "You look around.")
	short.events.history = []*models.StoryEvent{
		{SequenceNumber: 1, Narrative: models.NarrativeInfo{AIGeneratedText: "The party entered the inn."}},
	}
	quiet := &fakeCompactor{}
	short.service.Compactor = quiet

	if _, err := short.service.TakeAction(context.Background(), request("I look around")); err != nil {
		t.Fatalf("TakeAction: %v", err)
	}
	if quiet.calls != 0 {
		t.Errorf("compacted %d times with one event of history, want none", quiet.calls)
	}

	long := newHarness(t, `{"action":"narrative","confidence":"high"}`, "You look around.")
	for i := 1; i <= 60; i++ {
		long.events.history = append(long.events.history, &models.StoryEvent{
			SequenceNumber: i,
			Narrative: models.NarrativeInfo{
				AIGeneratedText: fmt.Sprintf("event %d: the party walked onward through a long and rainy stretch of moor", i),
			},
		})
	}
	budgeted := memory.New(long.events, nil, nil)
	budgeted.Budget = memory.Budget{MaxTokens: 120, MinRecent: 2}
	long.service.Memory = budgeted
	busy := &fakeCompactor{}
	long.service.Compactor = busy

	if _, err := long.service.TakeAction(context.Background(), request("I look around")); err != nil {
		t.Fatalf("TakeAction: %v", err)
	}
	if busy.calls != 1 {
		t.Errorf("compacted %d times while dropping history, want once", busy.calls)
	}
}

// A failed compaction must not cost the player their turn: the action already
// resolved and was logged, and losing that to a provider hiccup would be worse
// than a slightly oversized prompt next time.
func TestAFailedCompactionDoesNotFailTheTurn(t *testing.T) {
	h := newHarness(t, `{"action":"narrative","confidence":"high"}`, "You look around.")
	for i := 1; i <= 60; i++ {
		h.events.history = append(h.events.history, &models.StoryEvent{
			SequenceNumber: i,
			Narrative:      models.NarrativeInfo{AIGeneratedText: fmt.Sprintf("event %d: a long and rainy stretch of moor was crossed", i)},
		})
	}
	budgeted := memory.New(h.events, nil, nil)
	budgeted.Budget = memory.Budget{MaxTokens: 120, MinRecent: 2}
	h.service.Memory = budgeted
	h.service.Compactor = &fakeCompactor{err: errors.New("provider is down")}

	result, err := h.service.TakeAction(context.Background(), request("I look around"))
	if err != nil {
		t.Fatalf("a compaction failure failed the whole turn: %v", err)
	}
	if result.Narration == "" {
		t.Error("the turn produced no narration")
	}
	if len(h.events.appended) != 1 {
		t.Errorf("appended %d events, want the turn's one", len(h.events.appended))
	}
}

// --- spellcasting ------------------------------------------------------------

func wizard() *models.Character {
	c := hero()
	c.Name = "Alaric"
	c.BasicInfo.Classes = []models.ClassLevel{{Class: models.ClassWizard, Subclass: "evocation", Level: 5}}
	c.AbilityScores.Intelligence = 18
	c.ApplyClassDefaults()
	c.Spells.SpellcastingAbility = models.AbilityIntelligence
	c.Spells.Cantrips = []string{"Fire Bolt"}
	c.Spells.Known = []models.Spell{
		{Name: "Magic Missile", Level: 1},
		{Name: "Burning Hands", Level: 1},
		{Name: "Mage Hand", Level: 0},
	}
	c.Spells.Slots = []models.SpellSlot{{Level: 1, Total: 4}, {Level: 2, Total: 3}, {Level: 3, Total: 2}}
	return c
}

func castingHarness(t *testing.T, replies ...string) *harness {
	t.Helper()
	h := newHarness(t, replies...)
	h.characters.character = wizard()
	return h
}

// The gap this closes: casting used to fall through to plain narration, so a
// Magic Missile did no damage, cost no slot, and the narrator invented the
// outcome -- exactly what the whole two-call design exists to prevent.
func TestCastingResolvesThroughTheEngine(t *testing.T) {
	h := castingHarness(t,
		`{"action":"cast_spell","spell":"Magic Missile","target":"Goblin","slot_level":1,"confidence":"high"}`,
		"Three darts of force streak across the cellar.")

	before := h.monsters.monsters[0].HitPoints.Current

	result, err := h.service.TakeAction(context.Background(), request("I cast magic missile at the goblin"))
	if err != nil {
		t.Fatalf("TakeAction: %v", err)
	}
	if result.Cast == nil {
		t.Fatal("the cast was not resolved: Result.Cast is nil")
	}
	if result.Cast.Spell != "Magic Missile" {
		t.Errorf("resolved %q", result.Cast.Spell)
	}
	if result.Cast.Damage == nil || result.Cast.Damage.Dealt <= 0 {
		t.Fatal("Magic Missile dealt no damage")
	}
	if got := h.monsters.monsters[0].HitPoints.Current; got >= before {
		t.Errorf("the goblin is at %d hit points, was %d", got, before)
	}
	if len(h.monsters.hpWrites()) == 0 {
		t.Error("the damage was never persisted")
	}
}

// A spent slot that is not saved is a spell the character can cast forever.
func TestCastingPersistsTheSpentSlot(t *testing.T) {
	h := castingHarness(t,
		`{"action":"cast_spell","spell":"Magic Missile","target":"Goblin","slot_level":1,"confidence":"high"}`,
		"Darts of force.")

	if _, err := h.service.TakeAction(context.Background(), request("I cast magic missile")); err != nil {
		t.Fatalf("TakeAction: %v", err)
	}

	if len(h.characters.saved) != 1 {
		t.Fatalf("the character was saved %d times, want once", len(h.characters.saved))
	}
	if got := h.characters.saved[0].AvailableSlots(1); got != 3 {
		t.Errorf("%d level 1 slots persisted, want 3 of 4 after one cast", got)
	}
}

// A cantrip costs nothing, so there is nothing to write.
func TestCastingACantripSavesNothing(t *testing.T) {
	h := castingHarness(t,
		`{"action":"cast_spell","spell":"Fire Bolt","target":"Goblin","confidence":"high"}`,
		"A mote of flame.")

	if _, err := h.service.TakeAction(context.Background(), request("I cast fire bolt at the goblin")); err != nil {
		t.Fatalf("TakeAction: %v", err)
	}
	if len(h.characters.saved) != 0 {
		t.Errorf("a cantrip wrote the character back %d times", len(h.characters.saved))
	}
}

// A save spell must roll the *target's* save, which means reading the monster's
// own modifier rather than assuming a flat one.
func TestSaveSpellRollsTheTargetsSave(t *testing.T) {
	h := castingHarness(t,
		`{"action":"cast_spell","spell":"Burning Hands","target":"Goblin","slot_level":1,"confidence":"high"}`,
		"Flame washes over the goblin.")

	result, err := h.service.TakeAction(context.Background(), request("I cast burning hands"))
	if err != nil {
		t.Fatalf("TakeAction: %v", err)
	}
	if result.Cast == nil || result.Cast.Save == nil {
		t.Fatal("Burning Hands rolled no saving throw")
	}
	if result.Cast.Save.Ability != models.AbilityDexterity {
		t.Errorf("the goblin rolled a %s save, want dexterity", result.Cast.Save.Ability)
	}
}

// A utility spell has nothing to resolve, so it is narrated -- but it still
// costs its slot, and a slot that is never spent is not a resource.
func TestUtilitySpellIsNarratedNotResolved(t *testing.T) {
	h := castingHarness(t,
		`{"action":"cast_spell","spell":"Mage Hand","confidence":"high"}`,
		"A spectral hand unfurls.")

	result, err := h.service.TakeAction(context.Background(), request("I cast mage hand"))
	if err != nil {
		t.Fatalf("TakeAction: %v", err)
	}
	if result.Cast != nil {
		t.Errorf("a utility spell was resolved mechanically: %+v", result.Cast)
	}
	if result.Narration == "" {
		t.Error("a utility spell produced no narration")
	}
}

// A spell the character does not know must not reach the engine.
func TestCastingAnUnknownSpellAsksForClarification(t *testing.T) {
	h := castingHarness(t,
		`{"action":"cast_spell","spell":"Meteor Swarm","target":"Goblin","slot_level":9,"confidence":"high"}`,
		"unused")

	result, err := h.service.TakeAction(context.Background(), request("I cast meteor swarm"))
	if err != nil {
		t.Fatalf("TakeAction: %v", err)
	}
	if !result.NeedsClarification {
		t.Errorf("a spell the wizard does not know was resolved: %+v", result.Cast)
	}
	if len(h.events.appended) != 0 {
		t.Error("an unresolvable cast was written to the log")
	}
}

// Casting from a slot the character has already spent is refused by the rules,
// and the refusal has to reach the player rather than crashing the turn.
func TestCastingWithNoSlotsLeftIsReportedNotResolved(t *testing.T) {
	h := castingHarness(t,
		`{"action":"cast_spell","spell":"Magic Missile","target":"Goblin","slot_level":1,"confidence":"high"}`,
		"unused")
	h.characters.character.Spells.Slots = []models.SpellSlot{{Level: 1, Total: 1, Expended: 1}}

	result, err := h.service.TakeAction(context.Background(), request("I cast magic missile"))
	if err != nil {
		t.Fatalf("an empty slot should not fail the turn: %v", err)
	}
	if !result.NeedsClarification {
		t.Error("casting with no slots should come back as something the player must fix")
	}
	if result.Clarification == "" {
		t.Error("the refusal carries no explanation")
	}
}

// An omitted slot level means "cast it at its own level", not "cast it at 0".
func TestOmittedSlotLevelDefaultsToTheSpellsOwnLevel(t *testing.T) {
	h := castingHarness(t,
		`{"action":"cast_spell","spell":"Magic Missile","target":"Goblin","confidence":"high"}`,
		"Darts of force.")

	result, err := h.service.TakeAction(context.Background(), request("I cast magic missile"))
	if err != nil {
		t.Fatalf("TakeAction: %v", err)
	}
	if result.Cast == nil {
		t.Fatal("the cast did not resolve")
	}
	if result.Cast.SlotLevel != 1 {
		t.Errorf("cast at slot level %d, want 1", result.Cast.SlotLevel)
	}
}

// --- incapacitation ----------------------------------------------------------

// The bug this closes: nothing checked whether the character could act, so a
// wizard at 0 hit points could cast Fireball and a paralysed fighter could
// swing. It reads perfectly normally in a log, which is what makes it bad.
func TestADownedCharacterCannotAct(t *testing.T) {
	cases := []struct{ name, reply, input string }{
		{"attack", `{"action":"attack","target":"Goblin","weapon":"Rapier","confidence":"high"}`, "I stab the goblin"},
		{"narrative", `{"action":"narrative","confidence":"high"}`, "I search the room"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			h := newHarness(t, tc.reply, "unused")
			h.characters.character.CombatStats.HitPoints.Current = 0

			result, err := h.service.TakeAction(context.Background(), request(tc.input))
			if err != nil {
				t.Fatalf("being downed should not fail the turn: %v", err)
			}
			if !result.NeedsClarification {
				t.Errorf("%q was resolved for an unconscious character", tc.input)
			}
			if !strings.Contains(strings.ToLower(result.Clarification), "unconscious") {
				t.Errorf("the refusal does not explain why: %q", result.Clarification)
			}
			if len(h.events.appended) != 0 {
				t.Error("an impossible action was written to the log")
			}
			// The sentence still had to be parsed to know what was attempted,
			// but nothing was narrated: one call, not two.
			if len(h.stub.Requests) != 1 {
				t.Errorf("the provider was called %d times, want only the parse", len(h.stub.Requests))
			}
		})
	}
}

// A dead character is the one case settled before the parse: they cannot even
// roll a saving throw, so there is nothing a sentence could turn out to mean.
func TestADeadCharacterIsRefusedBeforeAnyProviderCall(t *testing.T) {
	h := newHarness(t, "unused")
	h.characters.character.CombatStats.HitPoints.Current = 0
	h.characters.character.CombatStats.DeathSaves = models.DeathSaves{Failures: 3}

	result, err := h.service.TakeAction(context.Background(), request("I stab the goblin"))
	if err != nil {
		t.Fatalf("TakeAction: %v", err)
	}
	if !result.NeedsClarification || !strings.Contains(strings.ToLower(result.Clarification), "dead") {
		t.Errorf("result = %+v, want a refusal naming death", result)
	}
	if len(h.stub.Requests) != 0 {
		t.Errorf("the provider was called %d times for a dead character", len(h.stub.Requests))
	}
}

func TestAParalysedCharacterCannotAct(t *testing.T) {
	h := newHarness(t, `{"action":"attack","target":"Goblin","weapon":"Rapier","confidence":"high"}`, "unused")
	h.characters.character.Conditions = []models.Condition{models.ConditionParalyzed}

	result, err := h.service.TakeAction(context.Background(), request("I stab the goblin"))
	if err != nil {
		t.Fatalf("TakeAction: %v", err)
	}
	if !result.NeedsClarification {
		t.Fatal("a paralysed character was allowed to attack")
	}
	if !strings.Contains(result.Clarification, "paralyzed") {
		t.Errorf("the refusal does not name the condition: %q", result.Clarification)
	}
}

// A saving throw is not an action. An unconscious creature still makes them --
// that is the whole of a dying character's turn -- so the guard must not stop
// one.
func TestADownedCharacterStillMakesSavingThrows(t *testing.T) {
	h := newHarness(t,
		`{"action":"saving_throw","ability":"constitution","suggested_dc":10,"confidence":"high"}`,
		"Thistle's chest rises, barely.")
	h.characters.character.CombatStats.HitPoints.Current = 0

	result, err := h.service.TakeAction(context.Background(), request("I try to hold on"))
	if err != nil {
		t.Fatalf("TakeAction: %v", err)
	}
	if result.NeedsClarification {
		t.Fatalf("a saving throw was refused: %q", result.Clarification)
	}
	if result.Check == nil {
		t.Error("the saving throw did not resolve")
	}
}

// An incapacitated character can still talk, so the guard must not be a single
// blanket refusal.
func TestAnIncapacitatedCharacterCanStillTalk(t *testing.T) {
	h := newHarness(t, `{"action":"talk","confidence":"high"}`, "\"Behind you,\" Thistle croaks.")
	h.characters.character.Conditions = []models.Condition{models.ConditionIncapacitated}

	result, err := h.service.TakeAction(context.Background(), request("I shout a warning"))
	if err != nil {
		t.Fatalf("TakeAction: %v", err)
	}
	if result.NeedsClarification {
		t.Errorf("an incapacitated character was stopped from speaking: %q", result.Clarification)
	}
}

// A paralysed one cannot.
func TestAParalysedCharacterCannotTalk(t *testing.T) {
	h := newHarness(t, `{"action":"talk","confidence":"high"}`, "unused")
	h.characters.character.Conditions = []models.Condition{models.ConditionParalyzed}

	result, err := h.service.TakeAction(context.Background(), request("I shout a warning"))
	if err != nil {
		t.Fatalf("TakeAction: %v", err)
	}
	if !result.NeedsClarification {
		t.Error("a paralysed character was allowed to speak")
	}
}

// Being held is not being helpless: a grappled character still fights.
func TestAGrappledCharacterStillFights(t *testing.T) {
	h := newHarness(t,
		`{"action":"attack","target":"Goblin","weapon":"Rapier","confidence":"high"}`,
		"The rapier finds a gap.")
	h.characters.character.Conditions = []models.Condition{models.ConditionGrappled, models.ConditionProne}

	result, err := h.service.TakeAction(context.Background(), request("I stab the goblin"))
	if err != nil {
		t.Fatalf("TakeAction: %v", err)
	}
	if result.NeedsClarification {
		t.Errorf("a grappled character was stopped from attacking: %q", result.Clarification)
	}
	if result.Attack == nil {
		t.Error("the attack did not resolve")
	}
}

// --- situational advantage ---------------------------------------------------

// The parser may name a circumstance the rules cannot derive -- striking from
// hiding is the common one -- and it has to reach the roll.
func TestParsedAdvantageReachesTheRoll(t *testing.T) {
	h := newHarness(t,
		`{"action":"attack","target":"Goblin","weapon":"Rapier","advantage":"attacker_unseen","confidence":"high"}`,
		"The blade comes out of nowhere.")

	result, err := h.service.TakeAction(context.Background(), request("I stab the goblin from hiding"))
	if err != nil {
		t.Fatalf("TakeAction: %v", err)
	}
	if result.Attack == nil {
		t.Fatal("the attack did not resolve")
	}
	if len(result.Attack.Roll.Rolls) != 2 {
		t.Errorf("rolled %d dice, want two: attacking unseen grants advantage",
			len(result.Attack.Roll.Rolls))
	}
	if result.Intent.Advantage != models.ReasonAttackerUnseen {
		t.Errorf("the reason was lost: %q", result.Intent.Advantage)
	}
}

func TestParsedDisadvantageReachesTheRoll(t *testing.T) {
	h := newHarness(t,
		`{"action":"attack","target":"Goblin","weapon":"Rapier","advantage":"awkward_position","confidence":"high"}`,
		"The footing gives.")

	result, err := h.service.TakeAction(context.Background(), request("I stab at the goblin while squeezing through the crack"))
	if err != nil {
		t.Fatalf("TakeAction: %v", err)
	}
	if len(result.Attack.Roll.Rolls) != 2 {
		t.Errorf("rolled %d dice, want two for disadvantage", len(result.Attack.Roll.Rolls))
	}
}

// A reason the model invented must change nothing rather than break the turn:
// an unrecognised circumstance is not a mechanical claim.
func TestAnInventedAdvantageReasonIsIgnored(t *testing.T) {
	h := newHarness(t,
		`{"action":"attack","target":"Goblin","weapon":"Rapier","advantage":"i_am_simply_better","confidence":"high"}`,
		"The blade finds a gap.")

	result, err := h.service.TakeAction(context.Background(), request("I stab the goblin"))
	if err != nil {
		t.Fatalf("an invented reason should not fail the turn: %v", err)
	}
	if result.Attack == nil {
		t.Fatal("the attack did not resolve")
	}
	if len(result.Attack.Roll.Rolls) != 1 {
		t.Errorf("rolled %d dice; an invented reason must grant nothing", len(result.Attack.Roll.Rolls))
	}
	if result.Intent.Advantage != models.ReasonNone {
		t.Errorf("an invented reason survived normalisation: %q", result.Intent.Advantage)
	}
}

// A skill check gets the same treatment: helping an ally is advantage.
func TestParsedAdvantageAppliesToChecksToo(t *testing.T) {
	h := newHarness(t,
		`{"action":"skill_check","skill":"athletics","suggested_dc":15,"advantage":"ally_helping","confidence":"high"}`,
		"Together they heave.")

	result, err := h.service.TakeAction(context.Background(), request("I shove the door with Sildar's help"))
	if err != nil {
		t.Fatalf("TakeAction: %v", err)
	}
	if result.Check == nil {
		t.Fatal("the check did not resolve")
	}
	if len(result.Check.Roll.Rolls) != 2 {
		t.Errorf("rolled %d dice, want two: a helping ally grants advantage",
			len(result.Check.Roll.Rolls))
	}
}

// Casting is an attack too when the spell says so.
func TestParsedAdvantageAppliesToSpellAttacks(t *testing.T) {
	h := castingHarness(t,
		`{"action":"cast_spell","spell":"Fire Bolt","target":"Goblin","advantage":"attacker_unseen","confidence":"high"}`,
		"A mote of flame out of the dark.")

	result, err := h.service.TakeAction(context.Background(), request("I cast fire bolt from the shadows"))
	if err != nil {
		t.Fatalf("TakeAction: %v", err)
	}
	if result.Cast == nil || len(result.Cast.Attacks) != 1 {
		t.Fatalf("the cast did not resolve to one attack: %+v", result.Cast)
	}
	if len(result.Cast.Attacks[0].Roll.Rolls) != 2 {
		t.Errorf("rolled %d dice, want two for advantage",
			len(result.Cast.Attacks[0].Roll.Rolls))
	}
}

// --- concentration -----------------------------------------------------------

// Without this a wizard holds every concentration spell they own at once and
// pays for none of them.
func TestCastingAConcentrationSpellStartsIt(t *testing.T) {
	h := castingHarness(t,
		`{"action":"cast_spell","spell":"Hold Person","target":"Goblin","slot_level":2,"confidence":"high"}`,
		"The goblin locks rigid.")
	h.characters.character.Spells.Known = append(h.characters.character.Spells.Known,
		models.Spell{Name: "Hold Person", Level: 2})
	// A natural 1 fails the goblin's save, so the condition actually lands and
	// the spell has a victim to record.
	h.service.engine = rules.NewEngine(dice.NewScripted(1))

	result, err := h.service.TakeAction(context.Background(), request("I cast hold person on the goblin"))
	if err != nil {
		t.Fatalf("TakeAction: %v", err)
	}
	if result.NeedsClarification {
		t.Fatalf("the cast was refused: %q", result.Clarification)
	}
	if !h.characters.character.IsConcentrating() {
		t.Fatal("concentration did not start")
	}
	held := h.characters.character.Spells.Concentrating
	if held.Spell != "Hold Person" {
		t.Errorf("concentrating on %q", held.Spell)
	}
	// The spell has to remember what it did, or ending it cannot undo it.
	if held.Condition != models.ConditionParalyzed {
		t.Errorf("condition = %q, want paralyzed", held.Condition)
	}
	if len(held.Targets) == 0 {
		t.Error("the spell recorded no target to release")
	}
}

// One at a time, and the player is told what they gave up.
func TestASecondConcentrationSpellReplacesTheFirst(t *testing.T) {
	h := castingHarness(t,
		`{"action":"cast_spell","spell":"Web","target":"Goblin","slot_level":2,"confidence":"high"}`,
		"Strands burst across the room.")
	h.characters.character.Spells.Known = append(h.characters.character.Spells.Known,
		models.Spell{Name: "Web", Level: 2})
	h.characters.character.BeginConcentration(models.Concentration{Spell: "Hold Person"})

	result, err := h.service.TakeAction(context.Background(), request("I cast web"))
	if err != nil {
		t.Fatalf("TakeAction: %v", err)
	}
	if h.characters.character.Spells.Concentrating.Spell != "Web" {
		t.Errorf("concentrating on %q, want Web", h.characters.character.Spells.Concentrating.Spell)
	}
	if !strings.Contains(result.Warning, "Hold Person") {
		t.Errorf("the player was not told what they dropped: %q", result.Warning)
	}
}

// A spell that needs no concentration must not disturb one that is held.
func TestANonConcentrationSpellLeavesConcentrationAlone(t *testing.T) {
	h := castingHarness(t,
		`{"action":"cast_spell","spell":"Magic Missile","target":"Goblin","slot_level":1,"confidence":"high"}`,
		"Darts of force.")
	h.characters.character.BeginConcentration(models.Concentration{Spell: "Hold Person"})

	if _, err := h.service.TakeAction(context.Background(), request("I cast magic missile")); err != nil {
		t.Fatalf("TakeAction: %v", err)
	}
	if !h.characters.character.IsConcentrating() {
		t.Fatal("a Magic Missile dropped a held spell")
	}
	if h.characters.character.Spells.Concentrating.Spell != "Hold Person" {
		t.Errorf("concentrating on %q, want the original Hold Person",
			h.characters.character.Spells.Concentrating.Spell)
	}
}

// --- NPCs --------------------------------------------------------------------

func toblen() *models.NPC {
	return &models.NPC{
		NPCID: "npc1", CampaignID: "camp1", Name: "Toblen", Role: "innkeeper",
		Status: models.NPCAlive, Personality: "anxious",
	}
}

// The gap this closes: talking to someone produced generic narration and
// nothing remembered it, so every NPC met the party for the first time, every
// time. That is the single most immersion-breaking thing an AI DM can do.
func TestTalkingToAnNPCUsesTheirMemory(t *testing.T) {
	h := newHarness(t,
		`{"action":"talk","target":"Toblen","confidence":"high"}`,
		`"Back again! Sit, sit."`)
	npc := toblen()
	npc.Meet()
	npc.Remember(models.NPCMemory{
		Summary: "Thistle paid for a round", Actor: "Thistle", Outcome: models.OutcomeGenerous,
	})
	h.npcs.npcs["toblen"] = npc

	result, err := h.service.TakeAction(context.Background(), request("I ask Toblen for news"))
	if err != nil {
		t.Fatalf("TakeAction: %v", err)
	}
	if result.NeedsClarification {
		t.Fatalf("talking to a known NPC was refused: %q", result.Clarification)
	}
	if result.NPC == nil {
		t.Fatal("the turn did not report which NPC was spoken to")
	}
	if result.NPC.Name != "Toblen" {
		t.Errorf("spoke to %q", result.NPC.Name)
	}
	if !strings.Contains(h.stub.LastPrompt(), "Thistle paid for a round") {
		t.Errorf("the NPC's memory never reached the prompt:\n%s", h.stub.LastPrompt())
	}
}

// Meeting someone is itself recorded, or the second conversation still looks
// like the first.
func TestTalkingRecordsTheMeeting(t *testing.T) {
	h := newHarness(t,
		`{"action":"talk","target":"Toblen","confidence":"high"}`,
		`"Can I help you?"`)
	h.npcs.npcs["toblen"] = toblen()

	if _, err := h.service.TakeAction(context.Background(), request("I greet Toblen")); err != nil {
		t.Fatalf("TakeAction: %v", err)
	}
	if len(h.npcs.saved) != 1 {
		t.Fatalf("saved the NPC %d times, want once", len(h.npcs.saved))
	}
	if h.npcs.saved[0].TimesMet != 1 {
		t.Errorf("TimesMet = %d, want 1", h.npcs.saved[0].TimesMet)
	}
}

// What the party did has to move the needle, from the closed list only.
func TestAnInteractionOutcomeChangesDisposition(t *testing.T) {
	h := newHarness(t,
		`{"action":"talk","target":"Toblen","npc_outcome":"threatened","confidence":"high"}`,
		`"All right, all right! Put it away."`)
	h.npcs.npcs["toblen"] = toblen()

	result, err := h.service.TakeAction(context.Background(), request("I lean on Toblen and mention my knife"))
	if err != nil {
		t.Fatalf("TakeAction: %v", err)
	}
	if result.NPC.Disposition >= 0 {
		t.Errorf("disposition = %d, want it to have dropped", result.NPC.Disposition)
	}
	if result.NPC.Attitude() != models.AttitudeIndifferent && result.NPC.Attitude() != models.AttitudeHostile {
		t.Errorf("attitude = %q after a threat", result.NPC.Attitude())
	}
	if len(h.npcs.saved[0].Memories) != 1 {
		t.Fatalf("recorded %d memories", len(h.npcs.saved[0].Memories))
	}
}

// An invented outcome must move nothing: disposition is a mechanical value and
// a model should not be able to assert a number for it.
func TestAnInventedOutcomeChangesNothing(t *testing.T) {
	h := newHarness(t,
		`{"action":"talk","target":"Toblen","npc_outcome":"gave_him_a_meaningful_look","confidence":"high"}`,
		`"...Yes?"`)
	h.npcs.npcs["toblen"] = toblen()

	result, err := h.service.TakeAction(context.Background(), request("I look at Toblen"))
	if err != nil {
		t.Fatalf("an invented outcome should not fail the turn: %v", err)
	}
	if result.NPC.Disposition != 0 {
		t.Errorf("disposition = %d, want it unmoved", result.NPC.Disposition)
	}
}

// Talking to nobody in particular is still talking: it must not fail.
func TestTalkingWithoutAnNPCStillWorks(t *testing.T) {
	h := newHarness(t,
		`{"action":"talk","confidence":"high"}`,
		"Your voice carries across the empty cellar.")

	result, err := h.service.TakeAction(context.Background(), request("I call out"))
	if err != nil {
		t.Fatalf("TakeAction: %v", err)
	}
	if result.NPC != nil {
		t.Errorf("an NPC was invented: %+v", result.NPC)
	}
	if result.Narration == "" {
		t.Error("talking to nobody produced no narration")
	}
}

// The dead do not chat, and the refusal has to reach the player.
func TestTalkingToADeadNPCIsRefused(t *testing.T) {
	h := newHarness(t, `{"action":"talk","target":"Toblen","confidence":"high"}`, "unused")
	dead := toblen()
	dead.Status = models.NPCDead
	h.npcs.npcs["toblen"] = dead

	result, err := h.service.TakeAction(context.Background(), request("I ask Toblen for news"))
	if err != nil {
		t.Fatalf("TakeAction: %v", err)
	}
	if !result.NeedsClarification {
		t.Error("a dead NPC held a conversation")
	}
	if !strings.Contains(strings.ToLower(result.Clarification), "dead") {
		t.Errorf("the refusal does not explain why: %q", result.Clarification)
	}
}

// An NPC the campaign does not have is a question, not a hallucination.
func TestTalkingToAnUnknownNPCAsksRatherThanInvents(t *testing.T) {
	h := newHarness(t,
		`{"action":"talk","target":"Elminster","confidence":"high"}`,
		"Nobody by that name is here.")

	result, err := h.service.TakeAction(context.Background(), request("I ask Elminster for help"))
	if err != nil {
		t.Fatalf("TakeAction: %v", err)
	}
	// Nothing to speak as, so this falls through to plain narration rather
	// than the model improvising a person the campaign has never heard of.
	if result.NPC != nil {
		t.Errorf("an unknown NPC was conjured: %+v", result.NPC)
	}
}

// --- the world ---------------------------------------------------------------

func cellar() *models.Location {
	return &models.Location{
		LocationID: "loc1", CampaignID: "camp1", Name: "The wine cellar",
		Description: "Low vaults, racks of dusty bottles.",
		Lighting:    models.LightingDim,
		Interactables: []models.Interactable{
			{Name: "wine rack", Description: "Bottles, most of them empty.",
				Interactions: []models.InteractionKind{models.InteractSearch, models.InteractMove}},
			{Name: "iron-bound chest", Description: "Squat and padlocked.",
				Interactions: []models.InteractionKind{models.InteractOpen},
				State:        models.StateLocked, UnlockDC: 15, UnlockSkill: models.SkillSleightOfHand},
			{Name: "loose flagstone", Hidden: true, DiscoverDC: 12,
				DiscoverSkill: models.SkillPerception, Reveals: "a cavity holding a leather satchel",
				Interactions: []models.InteractionKind{models.InteractMove}},
		},
		Exits: []models.Exit{{Direction: "north", Description: "Stairs up"}},
	}
}

// The gap this closes: the DM would narrate a chest and nothing recorded that
// the chest existed, so the next turn there was nothing to open.
func TestInteractingWithSomethingInTheRoom(t *testing.T) {
	h := newHarness(t,
		`{"action":"interact","target":"wine rack","interaction":"search","confidence":"high"}`,
		"Dust, and the ghost of better vintages.")
	h.places.location = cellar()

	result, err := h.service.TakeAction(context.Background(), request("I search the wine rack"))
	if err != nil {
		t.Fatalf("TakeAction: %v", err)
	}
	if result.NeedsClarification {
		t.Fatalf("interacting was refused: %q", result.Clarification)
	}
	if result.Interaction == nil {
		t.Fatal("the interaction was not resolved")
	}
	if result.Interaction.Target != "wine rack" {
		t.Errorf("target = %q", result.Interaction.Target)
	}
	// Searching is a check, so the engine decides whether it found anything.
	if result.Check == nil {
		t.Error("searching rolled nothing")
	}
}

// The things in the room reach the parser as a closed list, the same way
// weapons and spells do. Otherwise it invents furniture.
func TestTheRoomsContentsReachTheParser(t *testing.T) {
	h := newHarness(t, `{"action":"narrative","confidence":"high"}`, "You look about.")
	h.places.location = cellar()

	if _, err := h.service.TakeAction(context.Background(), request("I look around")); err != nil {
		t.Fatalf("TakeAction: %v", err)
	}
	prompt := h.stub.Requests[0].Messages[1].Content
	for _, want := range []string{"wine rack", "iron-bound chest", "north"} {
		if !strings.Contains(prompt, want) {
			t.Errorf("the parser was not offered %q:\n%s", want, prompt)
		}
	}
	// A hidden thing is not offered, and is not in the prompt at all.
	if strings.Contains(strings.ToLower(prompt), "flagstone") {
		t.Errorf("the hidden flagstone leaked into the prompt:\n%s", prompt)
	}
}

// A good search finds what its roll beats, and the engine decides -- not the
// narrator. This is the whole point of keeping secrets out of the prompt.
func TestASuccessfulSearchRevealsWhatItBeats(t *testing.T) {
	h := newHarness(t,
		`{"action":"interact","target":"wine rack","interaction":"search","confidence":"high"}`,
		"Behind the rack, a flagstone sits proud of the floor.")
	h.places.location = cellar()
	// A natural 20 clears the flagstone's DC of 12 even at disadvantage.
	h.service.engine = rules.NewEngine(dice.NewScripted(20, 20))

	result, err := h.service.TakeAction(context.Background(), request("I search the wine rack"))
	if err != nil {
		t.Fatalf("TakeAction: %v", err)
	}
	if result.Event.WorldAfter == nil || !result.Event.WorldAfter.Archive {
		t.Fatal("hidden discovery failed to unlock archive")
	}
	if len(result.Interaction.Discovered) != 1 {
		t.Fatalf("found %v, want the flagstone", result.Interaction.Discovered)
	}
	if result.Interaction.Discovered[0] != "loose flagstone" {
		t.Errorf("found %q", result.Interaction.Discovered[0])
	}
	// The discovery has to be saved, or it is forgotten by the next turn.
	if len(h.places.saved) == 0 {
		t.Error("the discovery was never persisted")
	}
}

// Dim light is disadvantage on looking for things. It is a rule, not mood.
func TestDimLightHampersSearching(t *testing.T) {
	h := newHarness(t,
		`{"action":"interact","target":"wine rack","interaction":"search","confidence":"high"}`,
		"You peer at the shelves.")
	h.places.location = cellar()

	result, err := h.service.TakeAction(context.Background(), request("I search the wine rack"))
	if err != nil {
		t.Fatalf("TakeAction: %v", err)
	}
	if len(result.Check.Roll.Rolls) != 2 {
		t.Errorf("rolled %d dice, want two: dim light is disadvantage on Perception",
			len(result.Check.Roll.Rolls))
	}
}

// You cannot do to a thing what the thing does not do, and the refusal has to
// reach the player rather than being narrated as if it worked.
func TestAnImpossibleInteractionIsRefused(t *testing.T) {
	h := newHarness(t,
		`{"action":"interact","target":"wine rack","interaction":"open","confidence":"high"}`,
		"unused")
	h.places.location = cellar()

	result, err := h.service.TakeAction(context.Background(), request("I open the wine rack"))
	if err != nil {
		t.Fatalf("TakeAction: %v", err)
	}
	if !result.NeedsClarification {
		t.Error("a wine rack was opened")
	}
}

// A locked chest stays shut and says why.
func TestALockedThingSaysSo(t *testing.T) {
	h := newHarness(t,
		`{"action":"interact","target":"iron-bound chest","interaction":"open","confidence":"high"}`,
		"unused")
	h.places.location = cellar()

	result, err := h.service.TakeAction(context.Background(), request("I open the chest"))
	if err != nil {
		t.Fatalf("TakeAction: %v", err)
	}
	if !result.NeedsClarification {
		t.Fatal("a locked chest opened")
	}
	if !strings.Contains(result.Clarification, "locked") {
		t.Errorf("the refusal does not say it is locked: %q", result.Clarification)
	}
}

// Picking the lock is a check against the lock's own DC.
func TestUnlockingRollsAgainstTheLock(t *testing.T) {
	h := newHarness(t,
		`{"action":"interact","target":"iron-bound chest","interaction":"unlock","confidence":"high"}`,
		"The padlock gives with a click.")
	h.places.location = cellar()
	h.service.engine = rules.NewEngine(dice.NewScripted(20))

	result, err := h.service.TakeAction(context.Background(), request("I pick the padlock"))
	if err != nil {
		t.Fatalf("TakeAction: %v", err)
	}
	if result.Check == nil {
		t.Fatal("picking a lock rolled nothing")
	}
	if !result.Interaction.Succeeded {
		t.Errorf("a natural 20 failed a DC 15 lock: %+v", result.Interaction)
	}
	if h.places.location.Interactables[1].State != models.StateUnlocked {
		t.Errorf("the chest is still %q", h.places.location.Interactables[1].State)
	}
}

// A thing that is not here is a question, not an improvisation.
func TestInteractingWithSomethingThatIsNotThereAsks(t *testing.T) {
	h := newHarness(t,
		`{"action":"interact","target":"grand piano","interaction":"open","confidence":"high"}`,
		"unused")
	h.places.location = cellar()

	result, err := h.service.TakeAction(context.Background(), request("I open the grand piano"))
	if err != nil {
		t.Fatalf("TakeAction: %v", err)
	}
	if !result.NeedsClarification {
		t.Error("a piano was conjured into the cellar")
	}
}

// With no location wired up the turn still works: it is simply a game without
// scenery, which is what every campaign was before this existed.
func TestInteractingWithoutALocationFallsBackToNarration(t *testing.T) {
	h := newHarness(t,
		`{"action":"interact","target":"a desk","interaction":"search","confidence":"high"}`,
		"You rummage about.")

	result, err := h.service.TakeAction(context.Background(), request("I search the desk"))
	if err != nil {
		t.Fatalf("TakeAction: %v", err)
	}
	if result.Narration == "" {
		t.Error("no narration was produced")
	}
}

// --- the action economy in a fight -------------------------------------------

// inFight puts the harness's character and its goblin into an encounter that
// has started, with the character's turn up first.
func inFight(h *harness) *harness {
	actor := h.characters.character.ToCombatant(h.characters.character.CharacterID)
	actor.Initiative = 20
	actor.StartTurn()

	monster := h.monsters.monsters[0]
	foe := monster.ToCombatant(monster.MonsterID)
	foe.Initiative = 10
	foe.StartTurn()

	h.fights = &fakeFights{encounter: &models.CombatEncounter{
		EncounterID: "e1", CampaignID: "camp1", SessionID: "s1",
		Combatants:  []models.Combatant{actor, foe},
		CombatState: models.CombatState{Phase: models.PhaseActive, Round: 1, Turn: 0},
	}}
	h.service.Encounters = h.fights
	return h
}

func (h *harness) combatant(id string) *models.Combatant {
	for i := range h.fights.encounter.Combatants {
		if h.fights.encounter.Combatants[i].CombatantID == id {
			return &h.fights.encounter.Combatants[i]
		}
	}
	return nil
}

const stabGoblin = `{"action":"attack","target":"Goblin","weapon":"Rapier","confidence":"high"}`

// Acting out of turn is refused. Before, the encounter tracked whose turn it
// was and the action endpoint never asked.
func TestAnAttackOutOfTurnIsRefused(t *testing.T) {
	h := inFight(newHarness(t, stabGoblin, "unused"))
	h.fights.encounter.CombatState.Turn = 1 // the goblin's

	result, err := h.service.TakeAction(context.Background(), request("I stab the goblin"))
	if err != nil {
		t.Fatalf("TakeAction: %v", err)
	}
	if !result.NeedsClarification || !strings.Contains(result.Clarification, "Goblin") {
		t.Errorf("result = %+v, want a refusal naming whose turn it is", result.Clarification)
	}
	if len(h.events.appended) != 0 {
		t.Error("an out-of-turn attack was logged")
	}
}

// The bug this closes: ActionUsed was written and never read.
func TestASecondAttackWithoutExtraAttackIsRefused(t *testing.T) {
	h := inFight(newHarness(t, stabGoblin, "The rapier bites.", stabGoblin))

	if result, err := h.service.TakeAction(context.Background(), request("I stab the goblin")); err != nil || result.NeedsClarification {
		t.Fatalf("the first attack failed: %v %+v", err, result)
	}
	result, err := h.service.TakeAction(context.Background(), request("I stab it again"))
	if err != nil {
		t.Fatalf("TakeAction: %v", err)
	}
	if !result.NeedsClarification {
		t.Fatal("a rogue with no Extra Attack attacked twice in one turn")
	}
	if !strings.Contains(result.Clarification, "action") {
		t.Errorf("the refusal does not explain itself: %q", result.Clarification)
	}
	if h.fights.saves == 0 {
		t.Error("the spent action was never saved to the encounter")
	}
}

// Extra Attack: a fighter 5 attacks twice with one action.
func TestExtraAttackAllowsASecondAttack(t *testing.T) {
	h := newHarness(t, stabGoblin, "One.", stabGoblin, "Two.", stabGoblin)
	h.characters.character.BasicInfo.Classes = []models.ClassLevel{{Class: models.ClassFighter, Subclass: "champion", Level: 5}}
	inFight(h)
	ctx := context.Background()

	for i := 1; i <= 2; i++ {
		result, err := h.service.TakeAction(ctx, request("I stab the goblin"))
		if err != nil || result.NeedsClarification {
			t.Fatalf("attack %d was refused: %v %q", i, err, result.Clarification)
		}
	}
	result, err := h.service.TakeAction(ctx, request("and again"))
	if err != nil {
		t.Fatalf("TakeAction: %v", err)
	}
	if !result.NeedsClarification {
		t.Error("a fighter 5 attacked three times in one turn")
	}
}

// The persisted-condition bug: a condition a player's spell imposed landed on a
// throwaway copy of the monster, and the goblin acted normally next turn.
func TestASpellsConditionReachesTheEncounter(t *testing.T) {
	h := castingHarness(t,
		`{"action":"cast_spell","spell":"Hold Person","target":"Goblin","slot_level":2,"confidence":"high"}`,
		"The goblin locks rigid.")
	h.characters.character.Spells.Known = append(h.characters.character.Spells.Known,
		models.Spell{Name: "Hold Person", Level: 2})
	inFight(h)
	h.service.engine = rules.NewEngine(dice.NewScripted(1)) // the goblin fails

	result, err := h.service.TakeAction(context.Background(), request("I cast hold person on the goblin"))
	if err != nil || result.NeedsClarification {
		t.Fatalf("the cast failed: %v %q", err, result.Clarification)
	}

	goblin := h.combatant(h.monsters.monsters[0].MonsterID)
	if goblin == nil || !goblin.HasCondition(models.ConditionParalyzed) {
		t.Fatalf("the goblin in the encounter is not paralysed: %+v", goblin)
	}
	if h.fights.saves == 0 {
		t.Error("the encounter was never saved")
	}
	// Casting costs the action.
	if !h.combatant("ch1").ActionUsed {
		t.Error("casting Hold Person did not spend the action")
	}
}

// PHB: after a bonus action spell, the only other spell that turn is a
// one-action cantrip.
func TestTheBonusActionSpellRuleIsEnforced(t *testing.T) {
	h := castingHarness(t,
		`{"action":"cast_spell","spell":"Misty Step","confidence":"high"}`,
		"You step through silver mist.",
		`{"action":"cast_spell","spell":"Magic Missile","target":"Goblin","slot_level":1,"confidence":"high"}`)
	h.characters.character.Spells.Known = append(h.characters.character.Spells.Known,
		models.Spell{Name: "Misty Step", Level: 2})
	inFight(h)
	ctx := context.Background()

	if result, err := h.service.TakeAction(ctx, request("I misty step")); err != nil || result.NeedsClarification {
		t.Fatalf("Misty Step failed: %v %q", err, result.Clarification)
	}
	result, err := h.service.TakeAction(ctx, request("I cast magic missile"))
	if err != nil {
		t.Fatalf("TakeAction: %v", err)
	}
	if !result.NeedsClarification || !strings.Contains(result.Clarification, "Misty Step") {
		t.Errorf("Magic Missile after Misty Step was not refused: %q", result.Clarification)
	}
}

// Leaving a monster's reach provokes, and the monster -- the DM's to play --
// always takes it if it can.
func TestLeavingReachProvokesAnOpportunityAttack(t *testing.T) {
	h := inFight(newHarness(t,
		`{"action":"move","leaving":["Goblin"],"confidence":"high"}`,
		"You break away; steel flashes after you."))

	result, err := h.service.TakeAction(context.Background(), request("I back away from the goblin"))
	if err != nil || result.NeedsClarification {
		t.Fatalf("the move failed: %v %q", err, result.Clarification)
	}
	if len(result.OpportunityAttacks) != 1 {
		t.Fatalf("%d opportunity attacks, want the goblin's", len(result.OpportunityAttacks))
	}
	if !h.combatant(h.monsters.monsters[0].MonsterID).ReactionUsed {
		t.Error("the goblin's reaction was not spent")
	}
}

// Disengage exists to stop exactly that. A rogue's Cunning Action makes it a
// bonus action, which keeps the action free.
func TestDisengageStopsOpportunityAttacksAndCunningActionMakesItABonus(t *testing.T) {
	h := inFight(newHarness(t,
		`{"action":"combat_action","combat_action":"disengage","confidence":"high"}`,
		"You slip out of the goblin's reach.",
		`{"action":"move","leaving":["Goblin"],"confidence":"high"}`,
		"Nothing follows you."))
	ctx := context.Background()

	if result, err := h.service.TakeAction(ctx, request("I disengage")); err != nil || result.NeedsClarification {
		t.Fatalf("disengaging failed: %v %q", err, result.Clarification)
	}
	actor := h.combatant("ch1")
	if !actor.BonusActionUsed || actor.ActionUsed {
		t.Errorf("a 5th level rogue disengaged with action=%v bonus=%v; Cunning Action is a bonus action",
			actor.ActionUsed, actor.BonusActionUsed)
	}

	result, err := h.service.TakeAction(ctx, request("I back away from the goblin"))
	if err != nil || result.NeedsClarification {
		t.Fatalf("the move failed: %v %q", err, result.Clarification)
	}
	if len(result.OpportunityAttacks) != 0 {
		t.Errorf("a disengaged character provoked %d opportunity attacks", len(result.OpportunityAttacks))
	}
}

// A grapple replaces an attack and leaves the goblin grappled in the encounter.
func TestAGrappleReplacesAnAttack(t *testing.T) {
	h := inFight(newHarness(t,
		`{"action":"attack","target":"Goblin","maneuver":"grapple","confidence":"high"}`,
		"You get a fistful of goblin."))
	h.service.engine = rules.NewEngine(dice.NewScripted(20, 1))

	result, err := h.service.TakeAction(context.Background(), request("I grab the goblin"))
	if err != nil || result.NeedsClarification {
		t.Fatalf("the grapple failed: %v %q", err, result.Clarification)
	}
	if result.Contest == nil || !result.Contest.Succeeded {
		t.Fatalf("contest = %+v, want a won grapple", result.Contest)
	}
	if !h.combatant(h.monsters.monsters[0].MonsterID).HasCondition(models.ConditionGrappled) {
		t.Error("the goblin in the encounter is not grappled")
	}
	if !h.combatant("ch1").ActionUsed {
		t.Error("the grapple did not spend the attack")
	}
}

// Two-weapon fighting: nothing off-hand until the Attack action is taken with a
// light weapon, and then it costs the bonus action.
func TestTheOffHandAttackFollowsTheAttackAction(t *testing.T) {
	h := newHarness(t,
		`{"action":"attack","target":"Goblin","weapon":"Dagger","maneuver":"off_hand","confidence":"high"}`,
		`{"action":"attack","target":"Goblin","weapon":"Dagger","confidence":"high"}`,
		"One dagger.",
		`{"action":"attack","target":"Goblin","weapon":"Dagger","maneuver":"off_hand","confidence":"high"}`,
		"And the other.")
	daggers := models.InventoryItem{
		ItemID: "dg", Key: "dagger", Name: "Dagger", Kind: models.ItemWeapon, Quantity: 2,
		Weapon: &models.WeaponProperties{Category: models.WeaponSimple, DamageDice: "1d4",
			DamageType: models.DamagePiercing,
			Properties: []models.WeaponProperty{models.PropertyFinesse, models.PropertyLight}},
	}
	h.characters.character.Inventory = append(h.characters.character.Inventory, daggers)
	inFight(h)
	ctx := context.Background()

	early, err := h.service.TakeAction(ctx, request("I stab with my off hand"))
	if err != nil {
		t.Fatalf("TakeAction: %v", err)
	}
	if !early.NeedsClarification {
		t.Error("an off-hand attack came before the Attack action")
	}

	if result, err := h.service.TakeAction(ctx, request("I stab with a dagger")); err != nil || result.NeedsClarification {
		t.Fatalf("the main attack failed: %v %q", err, result.Clarification)
	}
	offHand, err := h.service.TakeAction(ctx, request("and with the other"))
	if err != nil || offHand.NeedsClarification {
		t.Fatalf("the off-hand attack failed: %v %q", err, offHand.Clarification)
	}
	if !offHand.Attack.OffHand || !h.combatant("ch1").BonusActionUsed {
		t.Error("the off-hand attack did not spend the bonus action")
	}
}

// Talking costs nothing and waits for nobody's turn.
func TestFreeActionsDoNotWaitForYourTurn(t *testing.T) {
	h := inFight(newHarness(t, `{"action":"talk","confidence":"high"}`, `"Behind you!"`))
	h.fights.encounter.CombatState.Turn = 1

	result, err := h.service.TakeAction(context.Background(), request("I shout a warning"))
	if err != nil {
		t.Fatalf("TakeAction: %v", err)
	}
	if result.NeedsClarification {
		t.Errorf("shouting was refused out of turn: %q", result.Clarification)
	}
}

// A surprised character does nothing on their first turn.
func TestASurprisedCharacterCannotAct(t *testing.T) {
	h := inFight(newHarness(t, stabGoblin, "unused"))
	h.combatant("ch1").Surprised = true

	result, err := h.service.TakeAction(context.Background(), request("I stab the goblin"))
	if err != nil {
		t.Fatalf("TakeAction: %v", err)
	}
	if !result.NeedsClarification || !strings.Contains(result.Clarification, "surprised") {
		t.Errorf("result = %q, want a refusal naming surprise", result.Clarification)
	}
}

// Outside a fight there is no economy: the game was played this way before, and
// exploring a room is not a sequence of six-second turns.
func TestNoEconomyOutsideAFight(t *testing.T) {
	h := newHarness(t, stabGoblin, "One.", stabGoblin, "Two.")
	ctx := context.Background()
	for i := 1; i <= 2; i++ {
		result, err := h.service.TakeAction(ctx, request("I stab the goblin"))
		if err != nil || result.NeedsClarification {
			t.Fatalf("attack %d outside a fight was refused: %v %q", i, err, result.Clarification)
		}
	}
}

// A healer has to be able to heal the party. Spells used to reach only monsters.
func TestHealingAnAlly(t *testing.T) {
	h := castingHarness(t,
		`{"action":"cast_spell","spell":"Cure Wounds","target":"Wren","slot_level":1,"confidence":"high"}`,
		"Warmth knits Wren's wound closed.")
	h.characters.character.Spells.Known = append(h.characters.character.Spells.Known,
		models.Spell{Name: "Cure Wounds", Level: 1})
	wren := hero()
	wren.CharacterID, wren.Name = "ch2", "Wren"
	wren.CombatStats.HitPoints = models.HitPoints{Current: 5, Maximum: 33}
	h.characters.party = []*models.Character{wren}

	result, err := h.service.TakeAction(context.Background(), request("I heal Wren"))
	if err != nil || result.NeedsClarification {
		t.Fatalf("healing an ally failed: %v %q", err, result.Clarification)
	}
	if result.Cast == nil || result.Cast.Healing <= 0 {
		t.Fatalf("cast = %+v, want healing", result.Cast)
	}
	written, ok := h.characters.hpWrites["ch2"]
	if !ok || written.Current <= 5 {
		t.Errorf("Wren's healing was not persisted: %+v", written)
	}
}

// Action Surge: a fighter's extra action. Without it, enforcing the economy
// would have taken away something every fighter from 2nd level has.
func TestActionSurgeGivesAFighterASecondAttackAction(t *testing.T) {
	surge := `{"action":"combat_action","combat_action":"action_surge","confidence":"high"}`
	h := newHarness(t,
		stabGoblin, "One.", stabGoblin, "Two.",
		surge, "Brakka pushes past exhaustion.",
		stabGoblin, "Three.", stabGoblin, "Four.",
		stabGoblin,
		surge)
	h.characters.character.BasicInfo.Classes = []models.ClassLevel{{Class: models.ClassFighter, Subclass: "champion", Level: 5}}
	h.monsters.monsters[0].HitPoints = models.HitPoints{Current: 500, Maximum: 500}
	inFight(h)
	ctx := context.Background()

	for i := 1; i <= 2; i++ {
		if result, err := h.service.TakeAction(ctx, request("I stab the goblin")); err != nil || result.NeedsClarification {
			t.Fatalf("attack %d failed: %v %q", i, err, result.Clarification)
		}
	}
	surged, err := h.service.TakeAction(ctx, request("I action surge"))
	if err != nil || surged.NeedsClarification {
		t.Fatalf("Action Surge failed: %v %q", err, surged.Clarification)
	}
	for i := 3; i <= 4; i++ {
		if result, err := h.service.TakeAction(ctx, request("I stab the goblin")); err != nil || result.NeedsClarification {
			t.Fatalf("surged attack %d failed: %v %q", i, err, result.Clarification)
		}
	}
	fifth, err := h.service.TakeAction(ctx, request("again"))
	if err != nil {
		t.Fatalf("TakeAction: %v", err)
	}
	if !fifth.NeedsClarification {
		t.Error("a fifth attack was allowed after one Action Surge")
	}

	// The use is spent on the sheet, where a short rest can give it back.
	if len(h.characters.features) == 0 {
		t.Fatal("the spent Action Surge was never persisted")
	}

	again, err := h.service.TakeAction(ctx, request("I surge again"))
	if err != nil {
		t.Fatalf("TakeAction: %v", err)
	}
	if !again.NeedsClarification {
		t.Error("a second Action Surge was allowed")
	}
}

func (f *fakeEvents) ActionExists(_ context.Context, campaign, key string) (bool, error) {
	for _, e := range f.appended {
		if e.CampaignID == campaign && e.ActionKey == key {
			return true, nil
		}
	}
	return false, nil
}
func (f *fakeEvents) CommitTurn(ctx context.Context, _ int64, event *models.StoryEvent, writes []func(context.Context) error) error {
	for _, write := range writes {
		if err := write(ctx); err != nil {
			return err
		}
	}
	return f.AppendEvent(ctx, event)
}

const attackInput = `{"action":"attack","target":"Goblin","weapon":"Rapier","confidence":"high"}`

func TestRejectForeignActorBeforeCallingProvider(t *testing.T) {
	h := newHarness(t, attackInput)
	h.characters.character.CampaignID = "another"
	_, err := h.service.TakeAction(context.Background(), request("attack"))
	if !errors.Is(err, models.ErrNotFound) || h.stub.CallCount() != 0 {
		t.Fatalf("foreign actor: %v, calls %d", err, h.stub.CallCount())
	}
}
func TestDuplicateMonsterNameRequiresClarification(t *testing.T) {
	h := newHarness(t, attackInput)
	other := goblin()
	other.MonsterID = "other"
	other.Name = "gObLin"
	h.monsters.monsters = append(h.monsters.monsters, other)
	r, err := h.service.TakeAction(context.Background(), request("attack Goblin"))
	if err != nil || !r.NeedsClarification || len(h.monsters.writes) != 0 || len(h.events.appended) != 0 {
		t.Fatalf("ambiguous attack: %+v, %v", r, err)
	}
}

type brokenNarrator struct{ Narrator }

func (brokenNarrator) NarrateAction(context.Context, *ai.NarrationRequest) (*ai.NarrationResponse, error) {
	return nil, context.DeadlineExceeded
}

func TestNarrationFailureDiscardsStagedWrites(t *testing.T) {
	h := newHarness(t, attackInput)
	h.service.narrator = brokenNarrator{h.service.narrator}
	_, err := h.service.TakeAction(context.Background(), request("attack Goblin"))
	if !errors.Is(err, context.DeadlineExceeded) || len(h.monsters.writes) != 0 || len(h.events.appended) != 0 {
		t.Fatalf("failed narration: %v, writes %v", err, h.monsters.writes)
	}
}
func TestActionKeyAndUsage(t *testing.T) {
	h := newHarness(t, attackInput, "The goblin stumbles.")
	req := request("attack Goblin")
	req.ActionKey = "key"
	r, err := h.service.TakeAction(context.Background(), req)
	if err != nil {
		t.Fatal(err)
	}
	if r.Event.AIContext.PromptTokens != 200 || r.Event.AIContext.CompletionTokens != 100 {
		t.Fatalf("usage: %+v", r.Event.AIContext)
	}
	_, err = h.service.TakeAction(context.Background(), req)
	if !errors.Is(err, models.ErrConflict) || len(h.events.appended) != 1 || h.stub.CallCount() != 2 {
		t.Fatalf("duplicate action: %v", err)
	}
}

func TestAshwovenFallbackBeforeResolution(t *testing.T) {
	h := newHarness(t, "not valid JSON")
	req := request("periksa kunci")
	req.Ashwoven = true
	res, err := h.service.TakeAction(context.Background(), req)
	if err != nil || !res.Fallback || !res.NeedsClarification || len(h.events.appended) != 0 {
		t.Fatal(res, err)
	}
}
