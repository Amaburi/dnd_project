// Package turn orchestrates one player action from sentence to logged event.
//
// Every piece it uses already existed and none of them knew about each other:
// the parser produced intents nobody resolved, the engine resolved actions
// nobody logged, and the log held a history nobody read. This package is the
// thread between them, and it is the only place in the codebase that is
// allowed to know the whole sequence.
//
// The order is deliberate and never varies:
//
//	parse → resolve → narrate → commit state and log together
//
// Narration comes after resolution because the model must be handed a verdict,
// not asked for one.
package turn

import (
	"context"
	"errors"
	"fmt"
	"github.com/dnd-campaign/manager/internal/cast"
	"strings"
	"time"
	"unicode"

	"github.com/dnd-campaign/manager/internal/application/memory"
	"github.com/dnd-campaign/manager/internal/domain/models"
	"github.com/dnd-campaign/manager/internal/domain/rules"
	"github.com/dnd-campaign/manager/internal/infrastructure/ai"
)

// The stores this service needs, named as narrowly as it uses them.
//
// They are interfaces so a turn can be tested end to end without a database:
// the orchestration is the part most worth testing and the part hardest to
// reach through Mongo.
type (
	// CharacterStore reads the acting character and writes back the resources
	// a turn consumed.
	CharacterStore interface {
		GetCharacterByCharacterID(ctx context.Context, campaignID, characterID string) (*models.Character, error)
		UpdateSpellSlots(ctx context.Context, characterID string, spells models.Spells) error

		// GetCharactersByCampaign is the party a helpful spell can be aimed
		// at, and UpdateHitPoints writes back what it restored -- or what an
		// opportunity attack took.
		GetCharactersByCampaign(ctx context.Context, campaignID string) ([]*models.Character, error)
		UpdateVitals(ctx context.Context, campaignID, characterID string, hp models.HitPoints, saves models.DeathSaves) error

		// UpdateInventory writes the pack back: a potion drunk is a potion gone.
		UpdateInventory(ctx context.Context, characterID string, inventory []models.InventoryItem) error

		// UpdateFeatures writes back limited-use features a turn spent, such
		// as Action Surge.
		UpdateFeatures(ctx context.Context, characterID string, features []models.Feature) error
	}

	// EncounterStore is the fight in progress, if any. Optional: without it
	// there is no action economy, which is how every turn ran before.
	EncounterStore interface {
		GetActiveEncounter(ctx context.Context, campaignID string) (*models.CombatEncounter, error)
		SaveEncounterState(ctx context.Context, campaignID string, e *models.CombatEncounter) error
	}

	// MonsterStore reads the creatures that can be targeted, and writes back
	// the hit points an attack changed.
	MonsterStore interface {
		GetMonstersByCampaign(ctx context.Context, campaignID string) ([]*models.Monster, error)
		UpdateHitPoints(ctx context.Context, campaignID, monsterID string, hp models.HitPoints) error
	}

	// SessionStore finds the session a turn belongs to.
	SessionStore interface {
		GetActiveSession(ctx context.Context, campaignID string) (*models.Session, error)
	}

	// NPCStore is who the party has met. Optional: without it, talking still
	// works, it simply produces narration that nobody remembers.
	NPCStore interface {
		GetNPCsByCampaign(ctx context.Context, campaignID string) ([]*models.NPC, error)
		GetNPCByName(ctx context.Context, campaignID, name string) (*models.NPC, error)
		SaveMemory(ctx context.Context, campaignID string, npc *models.NPC) error
	}

	// PlaceStore is where the party is and what is in it. Optional: without it
	// the game simply has no scenery, which is what every campaign had before
	// locations existed.
	PlaceStore interface {
		GetCurrentLocation(ctx context.Context, campaignID string) (*models.Location, error)
		SaveLocation(ctx context.Context, campaignID string, location *models.Location) error
	}

	// EventStore is the campaign's memory.
	EventStore interface {
		ActionExists(context.Context, string, string) (bool, error)
		CommitTurn(context.Context, int64, *models.StoryEvent, []func(context.Context) error) error
		GetRecentEvents(ctx context.Context, campaignID string, limit int) ([]*models.StoryEvent, error)
		GetEventsSince(ctx context.Context, campaignID string, since time.Time, limit int) ([]*models.StoryEvent, error)
	}

	// HistoryBuilder decides how much of the campaign a prompt gets to see.
	HistoryBuilder interface {
		Build(ctx context.Context, campaignID string) (memory.Context, error)
	}

	// Compactor folds history too old to send into a rolling summary.
	Compactor interface {
		Compact(ctx context.Context, campaignID string) (bool, error)
	}

	// Narrator is the subset of ai.Service a turn uses.
	Narrator interface {
		ExtractIntent(ctx context.Context, req *ai.IntentRequest) (*ai.IntentResponse, error)
		NarrateAction(ctx context.Context, req *ai.NarrationRequest) (*ai.NarrationResponse, error)
		NarrateCast(ctx context.Context, req *ai.NarrationRequest) (*ai.NarrationResponse, error)
		NarrateCheck(ctx context.Context, req *ai.NarrationRequest) (*ai.NarrationResponse, error)
		NarrateItemUse(ctx context.Context, req *ai.NarrationRequest) (*ai.NarrationResponse, error)
		GenerateNPCDialogue(ctx context.Context, req *ai.NPCDialogueRequest) (*ai.NPCDialogueResponse, error)
		GenerateNarrative(ctx context.Context, req *ai.NarrativeRequest) (*ai.NarrativeResponse, error)
	}
)

// Service runs a turn.
type Service struct {
	writes     []func(context.Context) error
	characters CharacterStore
	monsters   MonsterStore
	sessions   SessionStore
	events     EventStore
	narrator   Narrator
	engine     *rules.Engine

	// Memory decides how much of the campaign a prompt sees.
	//
	// It defaults to a budgeted view of recent events with no long-term
	// summary, which is correct for a young campaign. main installs one wired
	// to the campaign store and the provider, so the rolling summary is
	// carried too. Replacing it is how a caller changes the token budget.
	Memory HistoryBuilder

	// Compactor folds old history into a rolling summary. Optional: without
	// one, history past the budget is simply forgotten, which is the correct
	// behaviour for a campaign with no provider wired up.
	//
	// It runs when the budget actually starts cutting events, not on a fixed
	// schedule -- a campaign that fits its budget never pays for a summary it
	// does not need, and one that does not fit compacts exactly once and then
	// fits again.
	Compactor Compactor

	// NPCs is who the party has met. Without it an NPC meets the party for the
	// first time every time, which is the most immersion-breaking thing an AI
	// DM can do.
	NPCs NPCStore

	// Places is the room the party is standing in. Without it the DM narrates
	// furniture that nothing can act on.
	Places PlaceStore

	// Encounters is the fight a turn may be happening inside. With it, a turn
	// in combat must be the character's own, spends the action economy, and
	// lands conditions on the combatant the encounter tracks.
	Encounters EncounterStore
}

// NewService wires a turn service.
func NewService(
	characters CharacterStore,
	monsters MonsterStore,
	sessions SessionStore,
	events EventStore,
	narrator Narrator,
	engine *rules.Engine,
) *Service {
	return &Service{
		characters: characters, monsters: monsters, sessions: sessions,
		events: events, narrator: narrator, engine: engine,
		Memory: memory.New(events, nil, nil),
	}
}

// Request is one player action.
type Request struct {
	Encounter       string
	Ashwoven        bool
	World           models.WorldState
	Version         int64
	ActionKey       string
	ExpectedSession string
	RequestHash     string
	CampaignID      string
	CharacterID     string
	Input           string

	// Style carries the campaign's voice through to the narration.
	Style ai.NarrationStyle
	// Scene is a line of context for the narrator, such as where the party is.
	Scene string
}

// Result is everything the turn produced.
type Result struct {
	Intent models.Intent `json:"intent"`

	// Exactly one of these is set when the action was resolved mechanically.
	Check  *rules.CheckResult  `json:"check,omitempty"`
	Attack *rules.AttackResult `json:"attack,omitempty"`
	Cast   *rules.CastResult   `json:"cast,omitempty"`

	// NPC is who was spoken to, after the conversation was recorded.
	NPC *models.NPC `json:"npc,omitempty"`

	// Interaction is what was done to a thing in the room.
	Interaction *InteractionResult `json:"interaction,omitempty"`

	// Contest is a grapple or shove.
	Contest *rules.ContestResult `json:"contest,omitempty"`

	// CombatAction is Dash, Disengage or Dodge, and Spent is what it cost --
	// a rogue's Cunning Action makes the first two a bonus action.
	CombatAction models.CombatActionKind `json:"combat_action,omitempty"`
	Spent        models.ActionCost       `json:"spent,omitempty"`

	// OpportunityAttacks are the blows a move provoked from creatures whose
	// reach it left.
	OpportunityAttacks []rules.AttackResult `json:"opportunity_attacks,omitempty"`

	// ItemUse is a potion drunk or an item applied. Nil for an item with
	// nothing to roll, which is narrated instead.
	ItemUse *rules.ItemUseResult `json:"item_use,omitempty"`

	// Escape is an action spent breaking free of a grapple or a web.
	Escape *rules.EscapeResult `json:"escape,omitempty"`

	// StoodUp reports a prone character who got up first, for half their speed.
	StoodUp bool `json:"stood_up,omitempty"`

	// EffectsEnded is what the turn ended beyond its own result: the old
	// spell's hold when a new concentration spell replaced it.
	EffectsEnded []models.EndedEffect `json:"effects_ended,omitempty"`

	Narration string             `json:"narration"`
	Event     *models.StoryEvent `json:"event,omitempty"`
	Session   string             `json:"session_id"`

	// Warning reports something that went wrong beside the turn itself, such
	// as a failed history compaction. The turn still happened.
	Warning string `json:"warning,omitempty"`

	// NeedsClarification is set when the sentence could not be read; nothing
	// was resolved and nothing was logged.
	Fallback           bool   `json:"fallback,omitempty"`
	NeedsClarification bool   `json:"needs_clarification"`
	Clarification      string `json:"clarification,omitempty"`

	TokensUsed int           `json:"tokens_used"`
	Cost       float64       `json:"cost_usd"`
	Elapsed    time.Duration `json:"elapsed"`
}

// InteractionResult is what doing something to a thing in the room produced.
type InteractionResult struct {
	Target string                 `json:"target"`
	Kind   models.InteractionKind `json:"kind"`

	Succeeded bool `json:"succeeded"`

	// Discovered names what a successful search turned up. It is filled by the
	// engine comparing a roll with a DC, never by the narrator: hidden things
	// are kept out of the prompt entirely, so the model could not name one if
	// it wanted to.
	Discovered []string `json:"discovered,omitempty"`

	// Revealed is the prose for what was found, taken from the world rather
	// than invented.
	Revealed []string `json:"revealed,omitempty"`

	State models.InteractableState `json:"state,omitempty"`
}

// TakeAction runs one full turn.
// A value receiver isolates the pending writes of concurrent requests.
func (s Service) TakeAction(ctx context.Context, req *Request) (*Result, error) {
	started := time.Now()

	if strings.TrimSpace(req.Input) == "" {
		return nil, models.Invalid("input is required")
	}

	if req.ActionKey != "" {
		exists, err := s.events.ActionExists(ctx, req.CampaignID, req.ActionKey)
		if err != nil {
			return nil, err
		}
		if exists {
			return nil, models.ErrConflict
		}
	}
	// A turn needs a session to belong to. Without one there is nowhere to log
	// what happened, and an unlogged turn is exactly the hole this closes.
	session, err := s.sessions.GetActiveSession(ctx, req.CampaignID)
	if err != nil {
		return nil, err
	}
	if session == nil {
		return nil, models.Invalid("no session is in progress; start one before taking actions")
	}

	if req.ExpectedSession != "" && session.SessionID != req.ExpectedSession {
		return nil, models.ErrConflict
	}
	actor, err := s.characters.GetCharacterByCharacterID(ctx, req.CampaignID, req.CharacterID)
	if err != nil {
		return nil, err
	}
	if actor == nil || actor.CampaignID != req.CampaignID {
		return nil, models.NotFound("character")
	}

	// A dead character can do nothing at all -- not even roll a saving throw --
	// so there is no sentence worth paying a provider to parse.
	if actor.IsDead() {
		return &Result{
			Session:            session.SessionID,
			NeedsClarification: true,
			Clarification:      fmt.Sprintf("%s is dead and can no longer act.", actor.Name),
			Elapsed:            time.Since(started),
		}, nil
	}

	monsters, err := s.monsters.GetMonstersByCampaign(ctx, req.CampaignID)
	if err != nil {
		return nil, err
	}

	// The fight this turn happens inside, if any. It is loaded before the parse
	// so the conditions the fight imposed on the character count towards what
	// they may attempt.
	fight, err := s.loadFight(ctx, req, actor)
	if err != nil {
		return nil, err
	}

	party, allies, err := s.partyMembers(ctx, req, actor)
	if err != nil {
		return nil, err
	}

	// The history is read before the parse so the model can tell "attack it"
	// from "attack the other one". It is budgeted rather than dumped: an
	// oversized request is refused whole, so an unbounded log would eventually
	// cost the turn, not just the history.
	var remembered memory.Context
	rawInput := strings.TrimSpace(req.Input)
	localOnly := cast.IsOrder(rawInput) || req.Ashwoven && (rawInput == "/mundur" || strings.HasPrefix(rawInput, "/serang ") && (fight == nil || fight.encounter.Dynamic))
	if !localOnly {
		builder := s.Memory
		if configured, ok := builder.(*memory.Service); ok && req.Ashwoven {
			bounded := *configured
			if bounded.Budget.MaxTokens > 800 {
				bounded.Budget.MaxTokens = 800
			}
			builder = &bounded
		}
		remembered, err = builder.Build(ctx, req.CampaignID)
		if err != nil {
			return nil, err
		}
	}
	recent := remembered.Block()
	if state := req.World.Context(); state != "" {
		recent = recent + " " + state
	}
	fact := models.WorldFact{Actor: actor.Name}

	result := &Result{Session: session.SessionID}

	// The people present are offered to the parser as a closed list, the same
	// way weapons and spells are: without it the model invents someone the
	// campaign has never heard of and nothing can remember.
	npcNames, roster, err := s.presentNPCs(ctx, req)
	if err != nil {
		return nil, err
	}

	// The room, and what is in it. Only what the party can see: a hidden thing
	// never reaches the parser, so it cannot be guessed at by name.
	location, err := s.currentLocation(ctx, req)
	if err != nil {
		return nil, err
	}
	var interactables, exits []string
	if location != nil {
		interactables = location.InteractableNames()
		exits = location.ExitNames()
	}

	// --- parse -------------------------------------------------------------
	targets := make([]string, 0, len(monsters))
	byName := make(map[string]*models.Monster, len(monsters))
	for _, m := range monsters {
		if m.HitPoints.Current <= 0 {
			continue // the dead are not targets
		}
		if fight != nil && fight.encounter.Dynamic && fight.combatant(m.MonsterID) == nil {
			continue
		}
		if fight.isOut(m.MonsterID) {
			continue // nor is a creature that has fled the fight
		}
		targets = append(targets, m.Name)
		key := strings.ToLower(strings.TrimSpace(m.Name))
		if _, duplicate := byName[key]; duplicate {
			byName[key] = nil
		} else {
			byName[key] = m
		}
	}

	var candidate *models.Monster
	if req.Ashwoven && fight == nil {
		if m, ok := mentioned(req.Input); ok {
			key := strings.ToLower(m.Name)
			if _, exists := byName[key]; !exists {
				candidate = &m
				targets = append(targets, m.Name)
			}
		}
	}
	life := cast.Open(req.World.Life, roster)
	recent += life.Context()
	companion, reply := life.Command(req.Input)
	if name, ok := strings.CutPrefix(strings.TrimSpace(req.Input), "/hadiah "); ok && fight == nil {
		if item, found := life.Gift(name, actor); found {
			if err := s.consume(ctx, req, actor, item); err != nil {
				return nil, err
			}
			companion, reply = name, "Terima kasih untuk ramuanmu."
		}
	}
	if cast.IsOrder(req.Input) && fight == nil && s.Encounters != nil {
		active, err := s.Encounters.GetActiveEncounter(ctx, req.CampaignID)
		if err != nil {
			return nil, err
		}
		if active != nil && active.CombatState.Phase == models.PhaseActive {
			companion = ""
		}
	}
	if cast.IsOrder(req.Input) && (companion == "" || fight != nil) {
		result.NeedsClarification = true
		result.Clarification = "Pilih rekan yang tersedia di luar pertarungan."
		return result, nil
	}
	parsed := &ai.IntentResponse{}
	input := strings.TrimSpace(req.Input)
	retreat := req.Ashwoven && input == "/mundur"
	if retreat {
		if fight == nil || !fight.encounter.Dynamic {
			return &Result{Session: session.SessionID, NeedsClarification: true, Clarification: "Tidak ada bentrokan dinamis."}, nil
		}
		if _, done := fight.tracker.Outcome(); done {
			return &Result{Session: session.SessionID, NeedsClarification: true, Clarification: "Pertarungan selesai. Akhiri giliran."}, nil
		}
		current, ok := fight.tracker.Current()
		if !ok || current.CombatantID != fight.actor.CombatantID {
			return &Result{Session: session.SessionID, NeedsClarification: true, Clarification: "Tunggu giliranmu."}, nil
		}
		if can, _ := fight.actor.CanMove(); !can {
			return &Result{Session: session.SessionID, NeedsClarification: true, Clarification: "Kau belum bisa bergerak."}, nil
		}
		parsed.Intent = models.Intent{Action: models.IntentCombatAction, CombatAction: models.CombatDisengage}
	} else if req.Ashwoven && strings.HasPrefix(input, "/serang ") {
		target := strings.TrimSpace(strings.TrimPrefix(input, "/serang "))
		if m, ok := mentioned(target); ok && byName[strings.ToLower(target)] == nil {
			target = m.Name
		}
		parsed.Intent = models.Intent{Action: models.IntentAttack, Target: target}
	} else if companion != "" {
		parsed.Intent = models.Intent{Action: models.IntentTalk, Target: companion}
	} else {
		parsed, err = s.narrator.ExtractIntent(ctx, &ai.IntentRequest{
			PlayerInput: req.Input,
			Options:     s.optionsWithAllies(actor, targets, npcNames, interactables, exits, allies),
			Situation:   situationFrom(session, recent),
		})
		if err != nil && req.Ashwoven && fight == nil && ctx.Err() == nil {
			// No mechanics or events have been applied. A local action is safe only
			// with this explicit negative acknowledgement, never on a lost response.
			result.Fallback = true
			result.NeedsClarification = true
			result.Clarification = "AI tidak tersedia. Gunakan pilihan cerita lokal."
			return result, nil
		}
		if err != nil {
			return nil, err
		}

	}
	if target, ok := byName[strings.ToLower(strings.TrimSpace(parsed.Intent.Target))]; ok && target == nil {
		parsed.Intent = parsed.Intent.AsUnclear("Multiple creatures share this name. Give them distinct names before targeting one.")
	}
	result.Intent = parsed.Intent
	result.TokensUsed += parsed.TokensUsed
	result.Cost += parsed.Cost

	if parsed.Intent.Action == models.IntentUnclear {
		// Nothing happened, so nothing is logged. Asking a question is not an
		// event in the campaign's history.
		result.NeedsClarification = true
		result.Clarification = parsed.Intent.Clarification
		result.Elapsed = time.Since(started)
		return result, nil
	}

	// What the character may attempt depends on what they turned out to be
	// attempting, so this waits for the parse. A refusal is the player's
	// situation, not an error: nothing is resolved and nothing is logged.
	if refusal := actionRefusal(actor, parsed.Intent.Action); refusal != "" {
		result.NeedsClarification = true
		result.Clarification = refusal
		result.Elapsed = time.Since(started)
		return result, nil
	}

	// In a fight, whose turn it is and what is left to spend are checked
	// before anything is resolved or paid for. The spell is looked up here
	// because its casting time is what it costs.
	var spell *models.SpellDefinition
	if parsed.Intent.Action == models.IntentCastSpell {
		if def, ok := models.SpellByName(parsed.Intent.Spell); ok {
			spell = &def
		}
	}
	if refusal := fight.gate(actor, parsed.Intent, spell); refusal != "" {
		result.NeedsClarification = true
		result.Clarification = refusal
		result.Elapsed = time.Since(started)
		return result, nil
	}

	// "I get up and stab it": the character stands before the action, so the
	// stab is not made from the floor. Refused at speed 0 or with too little
	// movement left, and then nothing is spent -- the encounter is saved only
	// once the action resolves.
	if parsed.Intent.StandUp && parsed.Intent.CombatAction != models.CombatStandUp {
		if refusal := fight.standUp(actor); refusal != "" {
			result.NeedsClarification = true
			result.Clarification = refusal
			result.Elapsed = time.Since(started)
			return result, nil
		}
		result.StoodUp = fight != nil
	}

	// --- resolve, stage writes, narrate ------------------------------------------
	var (
		narration *ai.NarrationResponse
		eventType string
		dice      *models.DiceResults
		changes   models.GameStateChanges
	)

	opening, provoked := false, false
	switch parsed.Intent.Action {
	case models.IntentAttack:
		if req.Ashwoven && fight == nil {
			foe := byName[strings.ToLower(strings.TrimSpace(parsed.Intent.Target))]
			if candidate != nil && strings.EqualFold(candidate.Name, parsed.Intent.Target) {
				foe = candidate
			}
			if foe == nil {
				return &Result{Session: session.SessionID, NeedsClarification: true, Clarification: "Pilih satu musuh dari katalog atau campaign."}, nil
			}
			if s.Encounters == nil {
				return nil, models.Invalid("missing encounters")
			}
			active, err := s.Encounters.GetActiveEncounter(ctx, req.CampaignID)
			if err != nil {
				return nil, err
			}
			if active != nil {
				return &Result{Session: session.SessionID, NeedsClarification: true, Clarification: "Selesaikan encounter aktif terlebih dahulu."}, nil
			}
			text, err := s.startBattle(ctx, req, session.SessionID, actor, life, location, foe, foe == candidate, byName)
			if err != nil {
				return nil, err
			}
			opening = true
			provoked = foe.Name == royal
			narration = &ai.NarrationResponse{Text: text}
			eventType = "combat_action"
			break
		}
		if req.Ashwoven && fight != nil && byName[strings.ToLower(parsed.Intent.Target)] == nil {
			return &Result{Session: session.SessionID, NeedsClarification: true, Clarification: "Pilih lawan aktif."}, nil
		}
		if m := parsed.Intent.Maneuver; m == models.ManeuverGrapple || m == models.ManeuverShoveProne || m == models.ManeuverShoveAway {
			contest, target, err := s.resolveManeuver(req, actor, parsed.Intent, fight, byName)
			if err != nil {
				if errors.Is(err, models.ErrValidation) {
					result.NeedsClarification, result.Clarification = true, err.Error()
					result.Elapsed = time.Since(started)
					return result, nil
				}
				return nil, err
			}
			if err := fight.spendAttack(actor, parsed.Intent, models.InventoryItem{}, nil); err != nil {
				return nil, err
			}
			s.stageEncounter(req.CampaignID, fight)
			result.Contest = contest
			eventType = "combat_action"
			changes = models.GameStateChanges{CharactersInvolved: []string{actor.Name, target.Name}}
			if contest.ConditionApplied {
				changes.ConditionsApplied = []models.Condition{contest.Condition}
			}

			narration, err = s.narrator.NarrateCheck(ctx, &ai.NarrationRequest{
				Facts: contest.Facts(), Context: sceneWith(req.Scene, recent), Style: req.Style,
			})
			if err != nil {
				return nil, err
			}
			break
		}

		attack, target, weapon, err := s.resolveAttack(ctx, req, actor, parsed.Intent, byName, fight)
		if err != nil {
			return nil, err
		}
		if err := fight.spendAttack(actor, parsed.Intent, weapon, attack); err != nil {
			return nil, err
		}
		s.stageEncounter(req.CampaignID, fight)
		result.Attack = attack
		eventType = "combat_action"
		changes = attackChanges(attack, target)
		if req.Ashwoven && fight != nil && fight.encounter.Dynamic && strings.HasPrefix(input, "/serang ") {
			narration = &ai.NarrationResponse{Text: attack.Summary()}
			break
		}

		narration, err = s.narrator.NarrateAction(ctx, &ai.NarrationRequest{
			Facts: attack.Facts(), Context: sceneWith(req.Scene, recent), Style: req.Style,
		})
		if err != nil {
			return nil, err
		}

	case models.IntentCastSpell:
		cast, targetID, refusal, err := s.resolveCast(ctx, req, actor, parsed.Intent, byName, party, fight, result)
		if err != nil {
			return nil, err
		}
		// A refusal is a fact about the situation -- no slots, a spell the
		// character does not know -- not a server error. The player is told
		// and nothing is logged, exactly as for an unreadable sentence.
		if refusal != "" {
			result.NeedsClarification = true
			result.Clarification = refusal
			result.Elapsed = time.Since(started)
			return result, nil
		}
		if spell != nil {
			if err := fight.spendCast(*spell); err != nil {
				return nil, err
			}
			s.stageEncounter(req.CampaignID, fight)
		}

		// A utility spell has no roll for the engine to make. The slot is
		// still spent; the effect is described rather than resolved.
		if cast == nil {
			eventType = "narrative"
			prose, err := s.narrator.GenerateNarrative(ctx, &ai.NarrativeRequest{
				PlayerInput:    req.Input,
				Location:       orDefault(req.Scene, "unspecified"),
				PartyStatus:    partyStatus(actor),
				RecentEvents:   recent,
				DMStyle:        orDefault(req.Style.NarrativeVoice, "collaborative"),
				NarrativeVoice: orDefault(req.Style.NarrativeVoice, "third person, present tense"),
				HumorLevel:     "occasional",
				DetailLevel:    "moderate",
			})
			if err != nil {
				return nil, err
			}
			narration = fromNarrative(prose)
			break
		}

		result.Cast = cast
		eventType = "combat_action"
		changes = castChanges(cast, targetID)

		narration, err = s.narrator.NarrateCast(ctx, &ai.NarrationRequest{
			Facts: cast.Facts(), Context: sceneWith(req.Scene, recent), Style: req.Style,
		})
		if err != nil {
			return nil, err
		}

	case models.IntentUseItem:
		use, refusal, err := s.resolveItem(ctx, req, actor, parsed.Intent, party, fight)
		if err != nil {
			return nil, err
		}
		if refusal != "" {
			result.NeedsClarification, result.Clarification = true, refusal
			result.Elapsed = time.Since(started)
			return result, nil
		}
		if err := fight.spend(models.CostAction); err != nil {
			return nil, err
		}
		s.stageEncounter(req.CampaignID, fight)
		result.ItemUse = use
		eventType = "combat_action"

		// An item with nothing to roll -- a torch, an antitoxin -- is the
		// narrator's business. One with numbers behind it is the engine's, and
		// the narration is handed those numbers rather than inventing any.
		if use == nil {
			prose, proseErr := s.narrator.GenerateNarrative(ctx, &ai.NarrativeRequest{
				PlayerInput:    req.Input,
				Location:       orDefault(req.Scene, "unspecified"),
				PartyStatus:    partyStatus(actor),
				RecentEvents:   recent,
				DMStyle:        orDefault(req.Style.NarrativeVoice, "collaborative"),
				NarrativeVoice: orDefault(req.Style.NarrativeVoice, "third person, present tense"),
				HumorLevel:     "occasional",
				DetailLevel:    "moderate",
			})
			if proseErr != nil {
				return nil, proseErr
			}
			eventType = "narrative"
			narration = fromNarrative(prose)
			break
		}

		narration, err = s.narrator.NarrateItemUse(ctx, &ai.NarrationRequest{
			Facts: use.Facts(), Context: sceneWith(req.Scene, recent), Style: req.Style,
		})
		if err != nil {
			return nil, err
		}

	case models.IntentInteract:
		interaction, check, refusal, err := s.resolveInteraction(ctx, req, actor, parsed.Intent, location)
		if err != nil {
			return nil, err
		}
		if refusal != "" {
			result.NeedsClarification = true
			result.Clarification = refusal
			result.Elapsed = time.Since(started)
			return result, nil
		}
		// Nothing in the room matched, so this is just something the character
		// did: describe it rather than inventing an object to act on.
		if interaction == nil {
			eventType = "exploration"
			prose, err := s.narrator.GenerateNarrative(ctx, &ai.NarrativeRequest{
				PlayerInput:    req.Input,
				Location:       sceneOf(location, req.Scene),
				PartyStatus:    partyStatus(actor),
				RecentEvents:   recent,
				DMStyle:        orDefault(req.Style.NarrativeVoice, "collaborative"),
				NarrativeVoice: orDefault(req.Style.NarrativeVoice, "third person, present tense"),
				HumorLevel:     "occasional",
				DetailLevel:    "moderate",
			})
			if err != nil {
				return nil, err
			}
			narration = fromNarrative(prose)
			break
		}

		result.Interaction = interaction
		result.Check = check
		eventType = "exploration"

		if check != nil {
			narration, err = s.narrator.NarrateCheck(ctx, &ai.NarrationRequest{
				Facts:   interactionFacts(check, interaction),
				Context: sceneWith(req.Scene, recent), Style: req.Style,
			})
		} else {
			prose, proseErr := s.narrator.GenerateNarrative(ctx, &ai.NarrativeRequest{
				PlayerInput:    req.Input,
				Location:       sceneOf(location, req.Scene),
				PartyStatus:    partyStatus(actor),
				RecentEvents:   recent,
				DMStyle:        orDefault(req.Style.NarrativeVoice, "collaborative"),
				NarrativeVoice: orDefault(req.Style.NarrativeVoice, "third person, present tense"),
				HumorLevel:     "occasional",
				DetailLevel:    "moderate",
			})
			if proseErr != nil {
				return nil, proseErr
			}
			narration = fromNarrative(prose)
		}
		if err != nil {
			return nil, err
		}

	case models.IntentSkillCheck, models.IntentSavingThrow:
		check := s.resolveCheck(actor, parsed.Intent, req.World)
		if parsed.Intent.Action == models.IntentSkillCheck {
			if err := fight.spend(models.CostAction); err != nil {
				return nil, err
			}
			s.stageEncounter(req.CampaignID, fight)
		}
		result.Check = &check
		eventType = "dice_roll"
		dice = checkDice(check)

		narration, err = s.narrator.NarrateCheck(ctx, &ai.NarrationRequest{
			Facts: check.Facts(), Context: sceneWith(req.Scene, recent), Style: req.Style,
		})
		if err != nil {
			return nil, err
		}

	case models.IntentCombatAction:
		if retreat {
			if err := fight.spend(models.CostAction); err != nil {
				return nil, err
			}
			fight.tracker.End("escape")
			s.stageEncounter(req.CampaignID, fight)
			narration = &ai.NarrationResponse{Text: "Rombonganmu mundur. Musuh yang selamat masih mengingat bentrokan ini."}
			eventType = "combat_action"
			break
		}
		if parsed.Intent.CombatAction == models.CombatEscape && fight != nil {
			escape, refusal, err := s.resolveEscape(ctx, req, actor, fight, byName, party)
			if err != nil {
				return nil, err
			}
			if refusal != "" {
				result.NeedsClarification, result.Clarification = true, refusal
				result.Elapsed = time.Since(started)
				return result, nil
			}
			s.stageEncounter(req.CampaignID, fight)
			result.Escape = escape
			result.CombatAction, result.Spent = models.CombatEscape, models.CostAction
			eventType = "combat_action"
			dice = checkDice(escape.Check)

			narration, err = s.narrator.NarrateCheck(ctx, &ai.NarrationRequest{
				Facts: escape.Facts(), Context: sceneWith(req.Scene, recent), Style: req.Style,
			})
			if err != nil {
				return nil, err
			}
			break
		}

		spent, refusal := s.resolveCombatAction(actor, parsed.Intent, fight)
		if refusal == "" && parsed.Intent.CombatAction == models.CombatActionSurge && fight != nil {
			s.stage(func(ctx context.Context) error {
				return s.characters.UpdateFeatures(ctx, actor.CharacterID, actor.FeaturesAndAbilities)
			})
		}
		if refusal != "" {
			result.NeedsClarification, result.Clarification = true, refusal
			result.Elapsed = time.Since(started)
			return result, nil
		}
		s.stageEncounter(req.CampaignID, fight)
		result.CombatAction, result.Spent = parsed.Intent.CombatAction, spent
		eventType = "combat_action"

		prose, err := s.narrator.GenerateNarrative(ctx, &ai.NarrativeRequest{
			PlayerInput:    req.Input,
			Location:       orDefault(req.Scene, "unspecified"),
			PartyStatus:    partyStatus(actor),
			RecentEvents:   engineNote(fmt.Sprintf("%s takes the %s action.", actor.Name, parsed.Intent.CombatAction), recent),
			DMStyle:        orDefault(req.Style.NarrativeVoice, "collaborative"),
			NarrativeVoice: orDefault(req.Style.NarrativeVoice, "third person, present tense"),
			HumorLevel:     "occasional",
			DetailLevel:    "moderate",
		})
		if err != nil {
			return nil, err
		}
		narration = fromNarrative(prose)

	case models.IntentMove:
		attacks, refusal, err := s.resolveMove(ctx, req, actor, parsed.Intent, fight, byName)
		if err != nil {
			return nil, err
		}
		if refusal != "" {
			result.NeedsClarification, result.Clarification = true, refusal
			result.Elapsed = time.Since(started)
			return result, nil
		}
		s.stageEncounter(req.CampaignID, fight)
		result.OpportunityAttacks = attacks
		eventType = "exploration"
		if len(attacks) > 0 {
			eventType = "combat_action"
		}

		// The blows a retreat provoked are the engine's, and the narration is
		// handed them first so it cannot describe a clean getaway.
		var provoked []string
		for _, a := range attacks {
			provoked = append(provoked, a.Summary())
		}
		prose, err := s.narrator.GenerateNarrative(ctx, &ai.NarrativeRequest{
			PlayerInput:    req.Input,
			Location:       orDefault(req.Scene, "unspecified"),
			PartyStatus:    partyStatus(actor),
			RecentEvents:   engineNote(strings.Join(provoked, " "), recent),
			DMStyle:        orDefault(req.Style.NarrativeVoice, "collaborative"),
			NarrativeVoice: orDefault(req.Style.NarrativeVoice, "third person, present tense"),
			HumorLevel:     "occasional",
			DetailLevel:    "moderate",
		})
		if err != nil {
			return nil, err
		}
		narration = fromNarrative(prose)

	case models.IntentTalk:
		if life.Away(parsed.Intent.Target) {
			return &Result{Session: session.SessionID, NeedsClarification: true, Clarification: "Rekan ini sedang meninggalkan kemah."}, nil
		}
		// Talking to a named NPC is a conversation with someone who remembers
		// the party. Talking to no one in particular is still just narration.
		if companion != "" && life.Changed[companion] == models.NPCAlive {
			narration = &ai.NarrationResponse{Text: companion + " · " + reply}
			eventType = "dialogue"
			break
		}
		npc, refusal, err := s.findNPC(ctx, req, parsed.Intent)
		if err != nil {
			return nil, err
		}
		if refusal != "" {
			result.NeedsClarification = true
			result.Clarification = refusal
			result.Elapsed = time.Since(started)
			return result, nil
		}

		if npc != nil {
			fact.Before = npc.Disposition
			if companion != "" {
				narration = &ai.NarrationResponse{Text: reply}
				eventType = "dialogue"
				result.NPC = npc
				break
			}
			spoken, err := s.narrator.GenerateNPCDialogue(ctx, &ai.NPCDialogueRequest{
				NPC: npc, SpeakerName: actor.Name,
				PlayerMessage: req.Input,
				Context:       sceneWith(req.Scene, recent) + " " + npc.SocialContext() + cast.Context(npc) + " " + life.Recall(npc.Name),
			})
			if err != nil {
				return nil, err
			}
			narration = &ai.NarrationResponse{
				Text: spoken.Dialogue, Usage: spoken.Usage, TokensUsed: spoken.TokensUsed, Cost: spoken.Cost,
			}
			eventType = "dialogue"

			// The conversation is recorded after it happens, so what the NPC
			// remembers is what actually took place rather than what was
			// proposed. The outcome comes from a closed list; the impact comes
			// from the table, never from the model.
			if err := s.rememberConversation(ctx, req, actor, npc, parsed.Intent); err != nil {
				return nil, err
			}
			result.NPC = npc
			break
		}
		fallthrough

	default:
		// Nothing mechanical happened: describe the scene instead. The history
		// is handed to the narrator here, which is what gives the campaign a
		// memory rather than a series of disconnected moments.
		eventType = narrativeEventType(parsed.Intent.Action)
		prose, err := s.narrator.GenerateNarrative(ctx, &ai.NarrativeRequest{
			PlayerInput:    req.Input,
			Location:       orDefault(req.Scene, "unspecified"),
			PartyStatus:    partyStatus(actor),
			RecentEvents:   recent,
			DMStyle:        orDefault(req.Style.NarrativeVoice, "collaborative"),
			NarrativeVoice: orDefault(req.Style.NarrativeVoice, "third person, present tense"),
			HumorLevel:     "occasional",
			DetailLevel:    "moderate",
		})
		if err != nil {
			return nil, err
		}
		narration = fromNarrative(prose)
	}

	if fight != nil && !fight.encounter.HasCompanions() && (result.Attack != nil || parsed.Intent.Action == models.IntentCombatAction || parsed.Intent.Action == models.IntentCastSpell) && len(life.Party) > 0 {
		if current, ok := fight.tracker.Current(); ok && current.CombatantID == fight.actor.CombatantID {
			var foe *models.Combatant
			var monster *models.Monster
			for i := range fight.encounter.Combatants {
				c := &fight.encounter.Combatants[i]
				m := byName[strings.ToLower(c.Name)]
				if c.SourceType != models.SourceMonster || m == nil || m.MonsterID != c.SourceID || c.IsOut() || c.HitPoints.Current <= 0 {
					continue
				}
				if foe == nil || c.HitPoints.Current < foe.HitPoints.Current {
					foe, monster = c, m
				}
			}
			if foe != nil {
				key := fmt.Sprintf("%s/%s/%d", fight.encounter.ID.Hex(), fight.encounter.EncounterID, fight.encounter.CombatState.Round)
				if line := life.Support(key, foe, monster, s.engine.Roller()); line != "" {
					narration.Text += "\n" + line
					monster.HitPoints = foe.HitPoints
					s.stageMonster(req.CampaignID, monster)
					fight.encounter.SweepEffects()
				}
			}
		}
	}
	result.Narration = strings.TrimSpace(narration.Text)
	result.TokensUsed += narration.TokensUsed
	result.Cost += narration.Cost

	if attack := result.Attack; attack != nil {
		dice = attackDice(*attack)
	}

	// --- log ---------------------------------------------------------------
	event := &models.StoryEvent{
		ActionKey: req.ActionKey, RequestHash: req.RequestHash,
		CampaignID: req.CampaignID,
		SessionID:  session.SessionID,
		EventType:  eventType,
		Trigger: models.EventTrigger{
			Type:        "player_action",
			PlayerInput: req.Input,
			Intent:      string(parsed.Intent.Action),
			Target:      parsed.Intent.Target,
		},
		AIContext: models.AIContextInfo{
			// Sum each usage dimension across both calls.
			PromptTokens:     parsed.Usage.PromptTokens + narration.Usage.PromptTokens,
			CompletionTokens: parsed.Usage.CompletionTokens + narration.Usage.CompletionTokens,
			Temperature:      ai.GetTemperature("action_narration"),
		},
		Narrative: models.NarrativeInfo{
			AIGeneratedText:  result.Narration,
			DMInterpretation: engineVerdict(result),
			DiceResults:      dice,
		},
		GameStateChanges: changes,
		Metadata: models.EventMetadata{
			ProcessingTimeMs: int(time.Since(started).Milliseconds()),
			CostUSD:          result.Cost,
		},
		Timestamp: time.Now().UTC(),
	}

	if result.NPC != nil {
		event.Speaker = result.NPC.Name
	}
	fact.NPC = result.NPC
	fact.Outcome = parsed.Intent.NPCOutcome
	fact.Discovery = result.Interaction != nil && result.Interaction.Succeeded && len(result.Interaction.Discovered) > 0
	next, changeset := req.World.Advance(fact)
	if req.Ashwoven {
		switch {
		case fight != nil || opening:
			next.ElapsedMinutes++
		case parsed.Intent.Action == models.IntentMove:
			next.ElapsedMinutes += 60
		case parsed.Intent.Action == models.IntentTalk:
			next.ElapsedMinutes += 10
		default:
			next.ElapsedMinutes += 5
		}
	}
	if provoked {
		next.Watch = max(-100, next.Watch-20)
		next.Locals = max(-100, next.Locals-5)
	}
	if retreat && fight.encounter.Royal {
		next.Watch = max(-100, next.Watch-5)
	}
	if req.Ashwoven {
		life.Autonomy(&next, opening || fight != nil, provoked, retreat)
	}
	for _, change := range changeset {
		if change.Kind == "endorsement" && result.NPC != nil {
			result.NPC.Endorsed = true
		}
	}
	civic := models.CivicTurn{Roster: roster, Contact: result.NPC, Outcome: fact.Outcome, Actor: actor.Name}
	if parsed.Intent.Action == models.IntentSkillCheck && result.Check != nil && result.Check.Skill == models.SkillPersuasion && result.Check.Succeeded() {
		civic.Proposal = parsed.Intent.Proposal
	}
	civicEvents, heard := next.Govern(civic)
	if speaker, reaction := next.PublicReaction(roster, result.NPC, heard); speaker != nil {
		heard = append(heard, speaker)
		civicEvents = append(civicEvents, reaction)
	}
	for _, receiver := range heard {
		peer := receiver
		s.stage(func(sc context.Context) error { return s.NPCs.SaveMemory(sc, req.CampaignID, peer) })
	}
	for name, status := range life.Changed {
		writer, ok := s.NPCs.(interface {
			TransitionCompanion(context.Context, string, string, models.NPCStatus) error
		})
		if !ok {
			return nil, fmt.Errorf("missing companion persistence")
		}
		id, to := life.StatusID(name), status
		s.stage(func(sc context.Context) error { return writer.TransitionCompanion(sc, req.CampaignID, id, to) })
	}

	if writer, ok := s.NPCs.(interface {
		CreateNPC(context.Context, *models.NPC) error
	}); ok {
		visitor := life.Step(&next, result.NPC, fact.Outcome, req.CampaignID)
		life.Reflect(next.Tick, result.NPC, fact.Outcome, fact.Discovery)
		if visitor != nil {
			s.stage(func(sc context.Context) error { return writer.CreateNPC(sc, visitor) })
		}
	}
	event.WorldTick, event.WorldChanges, event.WorldAfter = next.Tick, append(changeset, civicEvents...), &next
	if err := s.events.CommitTurn(ctx, req.Version, event, s.writes); err != nil {
		return nil, err
	}
	result.Event = event

	// Compaction happens last and cannot fail the turn. The action has already
	// resolved and been logged; losing that to a provider hiccup would be far
	// worse than one oversized prompt next time.
	if remembered.Dropped > 0 && s.Compactor != nil {
		if _, err := s.Compactor.Compact(ctx, req.CampaignID); err != nil {
			result.Warning = "history could not be summarised"
		}
	}

	result.Elapsed = time.Since(started)
	return result, nil
}

// resolveAttack stages the new hit points for the event transaction.
func (s *Service) resolveAttack(
	ctx context.Context,
	req *Request,
	actor *models.Character,
	intent models.Intent,
	byName map[string]*models.Monster,
	f *fight,
) (*rules.AttackResult, *models.Monster, models.InventoryItem, error) {
	monster, ok := byName[strings.ToLower(intent.Target)]
	if !ok {
		return nil, nil, models.InventoryItem{}, models.Invalid("%q is not a creature in this campaign", intent.Target)
	}

	weapon, err := weaponFor(actor, intent.Weapon)
	if err != nil && req.Ashwoven && f != nil && f.encounter.Dynamic && len(actor.Equipment.Weapons) == 0 {
		weapon = models.InventoryItem{Name: "Tinju", Key: "unarmed", Kind: models.ItemWeapon, Weapon: &models.WeaponProperties{Category: models.WeaponSimple, DamageDice: "1", DamageType: models.DamageBludgeoning}}
		err = nil
	}
	if err != nil {
		return nil, nil, models.InventoryItem{}, err
	}

	// The encounter's own combatant when the monster is in the fight, so the
	// target's conditions count and anything the attack changes persists.
	target := f.target(monster)

	attack, err := s.engine.WeaponAttackWith(actor, weapon, target, rules.AttackOptions{
		Situational: intent.Advantage.Mode(),
		// Once per turn in a fight; outside one every action is its own moment.
		SneakAttackAvailable: f == nil || f.actor.CanSneakAttack(f.now()),
		AllyBesideTarget:     intent.AllyBesideTarget,
		Cover:                intent.Cover,
		OffHand:              intent.Maneuver == models.ManeuverOffHand,
	})
	if err != nil {
		return nil, nil, models.InventoryItem{}, err
	}

	monster.HitPoints = target.HitPoints
	s.stageMonster(req.CampaignID, monster)

	return &attack, monster, weapon, nil
}

// resolveCast turns a parsed cast into an engine result.
//
// It returns (nil, nil, "", nil) for a utility spell, whose effect the narrator
// describes because there is nothing to roll, and a non-empty refusal for
// anything the situation forbids -- an unknown spell, no slots left, a slot too
// small. A refusal is not an error: it is something the player can fix, and
// turning it into a 500 would lose the turn instead of explaining it.
func (s *Service) resolveCast(
	ctx context.Context,
	req *Request,
	actor *models.Character,
	intent models.Intent,
	byName map[string]*models.Monster,
	party map[string]*models.Character,
	f *fight,
	result *Result,
) (*rules.CastResult, string, string, error) {
	def, ok := models.SpellByName(intent.Spell)
	if !ok {
		return nil, "", fmt.Sprintf(
			"I do not have rules for %q. Which spell is it, or would you rather describe what you do?",
			intent.Spell), nil
	}

	// An omitted slot level means the spell's own level, never zero: casting a
	// levelled spell "at level 0" would make it free.
	slotLevel := intent.SlotLevel
	if slotLevel < def.Level {
		slotLevel = def.Level
	}
	if err := def.ValidateSlot(slotLevel); err != nil {
		return nil, "", err.Error(), nil
	}
	if slotLevel > 0 && actor.Spells.AvailableSlots(slotLevel) < 1 {
		return nil, "", fmt.Sprintf(
			"%s has no level %d spell slots left. Cast it from a higher slot, or do something else?",
			actor.Name, slotLevel), nil
	}

	// A utility spell still costs its slot; only the description is the
	// narrator's business.
	if def.Resolution == models.SpellResolutionUtility {
		if slotLevel > 0 {
			if err := actor.Spells.ExpendSlot(slotLevel); err != nil {
				return nil, "", err.Error(), nil
			}
			if err := s.saveSpells(ctx, req, actor); err != nil {
				return nil, "", "", err
			}
		}
		return nil, "", "", nil
	}

	// The target is a monster or a member of the party. Spells used to reach
	// only monsters, so a cleric could not heal anyone -- including themself.
	var (
		target    *models.Combatant
		monster   *models.Monster
		ally      *models.Character
		targetKey = strings.ToLower(strings.TrimSpace(intent.Target))
	)
	switch {
	case byName[targetKey] != nil:
		monster = byName[targetKey]
		target = f.target(monster)
	case party[targetKey] != nil:
		ally = party[targetKey]
		target = f.ally(ally)
	case targetKey == "" && def.Heals():
		// "I cast cure wounds" with nobody named means the caster.
		ally = actor
		target = f.ally(actor)
	default:
		return nil, "", fmt.Sprintf("%s needs a target. Who is it aimed at?", def.Name), nil
	}

	var (
		cast rules.CastResult
		err  error
	)
	options := rules.CastOptions{
		Situational: intent.Advantage.Mode(), Cover: intent.Cover,
		CasterID: f.actorID(actor), Now: f.now(),
		// "If you or your companions are fighting it": a monster in the fight.
		InCombat: monster != nil && f.combatant(monster.MonsterID) != nil,
	}
	if monster != nil {
		options.TargetSave = monster.SavingThrowModifier
	} else {
		options.TargetSave = ally.SavingThrowModifier
	}

	// Everything that would refuse the cast is asked first, because what
	// follows cannot be taken back within the turn.
	if err := rules.CastRefusal(def, target, options); err != nil {
		return nil, "", err.Error(), nil
	}

	// A new concentration spell ends the one already held, and the old spell's
	// hold on its victims ends with it. That happens before the new spell
	// lands, not after: recasting Hold Person on a second goblin would
	// otherwise free the second along with the first, since both carry the
	// same spell and caster.
	if def.Concentration && actor.Spells.Concentrating != nil && f != nil {
		result.EffectsEnded = append(result.EffectsEnded,
			f.encounter.LiftSpell(f.actor.CombatantID, *actor.Spells.Concentrating)...)
	}

	if def.Resolution == models.SpellResolutionSave {
		// The target rolls its own save, from its own statblock or sheet.
		modifier := 0
		if monster != nil {
			modifier = monster.SavingThrowModifier(def.SaveAbility)
		} else {
			modifier = ally.SavingThrowModifier(def.SaveAbility)
		}
		cast, err = s.engine.CastSpellVersusSaveWith(actor, def, slotLevel, target, modifier, options)
	} else {
		cast, err = s.engine.CastSpellWith(actor, def, slotLevel, target, options)
	}
	if err != nil {
		// The engine refuses what the rules forbid. That is the player's
		// situation, not a fault.
		if errors.Is(err, models.ErrValidation) {
			return nil, "", err.Error(), nil
		}
		return nil, "", "", err
	}

	// Hit points go back to the source document. Conditions stay on the
	// combatant, which the encounter saves -- this is the step whose absence
	// let a paralysed goblin act normally on its next turn.
	targetID := ""
	if monster != nil {
		targetID = monster.MonsterID
		monster.HitPoints = target.HitPoints
		s.stageMonster(req.CampaignID, monster)
	} else {
		targetID = ally.CharacterID
		if err := s.persistVitals(ctx, req.CampaignID, ally, target); err != nil {
			return nil, "", "", err
		}
	}

	// A concentration spell replaces whatever was already held: 5e allows
	// exactly one, which is what makes concentration a cost rather than a
	// formality. What the spell imposed is recorded with it, because ending it
	// has to undo it -- otherwise a dropped Hold Person leaves its victim held.
	if def.Concentration {
		held := models.Concentration{
			Spell: def.Name, SlotLevel: slotLevel, Condition: def.Condition,
		}
		if cast.ConditionApplied {
			held.Targets = []string{target.CombatantID}
		}
		if replaced := actor.BeginConcentration(held); replaced != "" {
			// Dropping a held spell is something the player needs told: they
			// spent a slot on it and it is gone.
			result.Warning = fmt.Sprintf("concentration on %s ended", replaced)
		}
	}

	// Stage the slot and concentration together even when a resolved spell misses.
	if slotLevel > 0 || def.Concentration {
		if err := s.saveSpells(ctx, req, actor); err != nil {
			return nil, "", "", err
		}
	}

	return &cast, targetID, "", nil
}

// resolveItem drinks a potion, or applies whatever else the character reached
// for.
//
// It returns (nil, "", nil) for an item the engine has nothing to roll for: a
// torch is described rather than resolved, which is the same rule a utility
// spell follows. A refusal is the player's situation, not an error.
func (s *Service) resolveItem(
	ctx context.Context,
	req *Request,
	actor *models.Character,
	intent models.Intent,
	party map[string]*models.Character,
	f *fight,
) (*rules.ItemUseResult, string, error) {
	item, carried := actor.ItemByName(intent.Item)
	if !carried {
		return nil, fmt.Sprintf("%s is not carrying %s. What do they reach for instead?",
			actor.Name, orDefault(intent.Item, "that")), nil
	}

	// A potion is for your own side. Whoever it is for, it comes out of the
	// acting character's pack.
	owner := actor
	if key := strings.ToLower(strings.TrimSpace(intent.Target)); key != "" {
		found, inParty := party[key]
		if !inParty {
			return nil, fmt.Sprintf("%s can be used on the party, not on %s.", item.Name, intent.Target), nil
		}
		owner = found
	}
	if owner.IsDead() {
		return nil, fmt.Sprintf("%s is dead; %s does nothing for them.", owner.Name, item.Name), nil
	}

	effect, known := item.Effect()
	if !known || !effect.Resolvable() {
		// Nothing to roll, but a consumable is still consumed: an antitoxin
		// swallowed is an antitoxin gone.
		if item.IsConsumable() {
			if err := s.consume(ctx, req, actor, item); err != nil {
				return nil, "", err
			}
		}
		return nil, "", nil
	}

	target := f.ally(owner)
	use, err := s.engine.UseItem(actor, item, target)
	if err != nil {
		if errors.Is(err, models.ErrValidation) {
			return nil, err.Error(), nil
		}
		return nil, "", err
	}

	if err := s.persistVitals(ctx, req.CampaignID, owner, target); err != nil {
		return nil, "", err
	}
	if use.Consumed {
		if err := s.consume(ctx, req, actor, item); err != nil {
			return nil, "", err
		}
	}
	return &use, "", nil
}

// consume takes the used item off the sheet and writes the pack back.
func (s *Service) consume(ctx context.Context, req *Request, actor *models.Character, item models.InventoryItem) error {
	if err := actor.ConsumeItem(item.ItemID); err != nil {
		return err
	}
	s.stage(func(ctx context.Context) error {
		return s.characters.UpdateInventory(ctx, req.CharacterID, actor.Inventory)
	})
	return nil
}

// presentNPCs lists who can be spoken to, for the parser's closed list.
func (s *Service) presentNPCs(ctx context.Context, req *Request) ([]string, []*models.NPC, error) {
	if s.NPCs == nil {
		return nil, nil, nil
	}

	npcs, err := s.NPCs.GetNPCsByCampaign(ctx, req.CampaignID)
	if err != nil {
		return nil, nil, err
	}
	return promptNames(npcs, req.Input), npcs, nil
}

// Keep explicit targets first, then council members and recent contacts.
// The unfiltered roster remains available to the social simulation.
func promptNames(npcs []*models.NPC, input string) []string {
	words := " " + strings.Join(strings.FieldsFunc(strings.ToLower(input), func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) }), " ") + " "
	var tiers [3][]string
	for _, n := range npcs {
		if ok, _ := n.CanConverse(); !ok {
			continue
		}
		level := 2
		if strings.Contains(words, " "+strings.ToLower(n.Name)+" ") {
			level = 0
		} else if n.Seat().Valid() {
			level = 1
		}
		tiers[level] = append(tiers[level], n.Name)
	}
	var names []string
	for _, tier := range tiers {
		for _, name := range tier {
			names = append(names, name)
			if len(names) == 12 {
				return names
			}
		}
	}
	return names
}

// findNPC resolves the person being spoken to.
//
// A name the campaign does not have returns nothing rather than a refusal: the
// turn falls through to plain narration instead of the model improvising a
// person nobody has ever heard of and that nothing will remember.
func (s *Service) findNPC(ctx context.Context, req *Request, intent models.Intent) (*models.NPC, string, error) {
	name := strings.TrimSpace(intent.Target)
	if s.NPCs == nil || name == "" {
		return nil, "", nil
	}

	npc, err := s.NPCs.GetNPCByName(ctx, req.CampaignID, name)
	if err != nil {
		return nil, "", err
	}
	if npc == nil {
		return nil, "", nil
	}
	if ok, reason := npc.CanConverse(); !ok {
		return nil, reason, nil
	}
	return npc, "", nil
}

// rememberConversation records the meeting and what the party did.
func (s *Service) rememberConversation(
	ctx context.Context,
	req *Request,
	actor *models.Character,
	npc *models.NPC,
	intent models.Intent,
) error {
	npc.Meet()

	// An outcome of none still counts as a meeting; it simply moves nothing.
	if intent.NPCOutcome != models.OutcomeNone {
		npc.Remember(models.NPCMemory{
			Summary: strings.TrimSpace(req.Input),
			Actor:   actor.Name,
			Outcome: intent.NPCOutcome,
		})
	}
	s.stage(func(ctx context.Context) error { return s.NPCs.SaveMemory(ctx, req.CampaignID, npc) })
	return nil
}

// saveSpells persists the caster's slots.
func (s *Service) saveSpells(ctx context.Context, req *Request, actor *models.Character) error {
	s.stage(func(ctx context.Context) error {
		return s.characters.UpdateSpellSlots(ctx, req.CharacterID, actor.Spells)
	})
	return nil
}

// resolveCheck runs a skill check or saving throw.
func (s *Service) resolveCheck(actor *models.Character, intent models.Intent, world models.WorldState) rules.CheckResult {
	dc := intent.SuggestedDC
	if dc == 0 {
		dc = models.DifficultyClasses["medium"]
	}

	// The engine folds in everything it can derive from the character; this is
	// only the situational half the parser read from the sentence.
	situational := intent.Advantage.Mode()

	if intent.Action == models.IntentSavingThrow {
		ability := intent.Ability
		if !ability.Valid() {
			ability = models.AbilityConstitution
		}
		return s.engine.SavingThrow(actor, ability, dc, situational)
	}

	if intent.Skill.Valid() {
		dc = max(1, dc+world.Difficulty(intent.Skill))
		return s.engine.SkillCheck(actor, intent.Skill, dc, situational)
	}

	ability := intent.Ability
	if !ability.Valid() {
		ability = models.AbilityDexterity
	}
	return s.engine.AbilityCheck(actor, ability, dc, situational)
}

// weaponFor resolves the parser's weapon name to an item the character holds.
func weaponFor(actor *models.Character, name string) (models.InventoryItem, error) {
	for _, w := range actor.Equipment.Weapons {
		if name == "" || strings.EqualFold(w.Name, name) {
			return w, nil
		}
	}
	for _, item := range actor.Inventory {
		if item.Weapon != nil && strings.EqualFold(item.Name, name) {
			return item, nil
		}
	}
	if len(actor.Equipment.Weapons) > 0 {
		return actor.Equipment.Weapons[0], nil
	}
	return models.InventoryItem{}, models.Invalid("%s has no weapon to attack with", actor.Name)
}

func situationFrom(session *models.Session, recent string) string {
	where := strings.TrimSpace(session.Location.CurrentLocation)
	if where == "" {
		where = "an unnamed place"
	}
	return fmt.Sprintf("session %d at %s; recently: %s",
		session.SessionNumber, where, firstLine(recent))
}

func sceneWith(scene, recent string) string {
	scene = strings.TrimSpace(scene)
	if scene == "" {
		scene = "no additional context"
	}
	return fmt.Sprintf("%s\nRecently: %s", scene, firstLine(recent))
}

func partyStatus(actor *models.Character) string {
	hp := actor.CombatStats.HitPoints
	return fmt.Sprintf("%s at %d/%d hit points", actor.Name, hp.Current, hp.Maximum)
}

func firstLine(text string) string {
	if i := strings.LastIndex(text, "\n"); i >= 0 {
		return strings.TrimSpace(text[i+1:])
	}
	return strings.TrimSpace(text)
}

func orDefault(value, fallback string) string {
	if strings.TrimSpace(value) == "" {
		return fallback
	}
	return value
}

// optionsWithAllies is optionsFor plus the party members a spell may reach.
func (s *Service) optionsWithAllies(
	actor *models.Character,
	targets, npcNames, interactables, exits, allies []string,
) models.ActionOptions {
	options := s.optionsFor(actor, targets, npcNames, interactables, exits)
	options.Allies = allies
	return options
}

// engineNote puts what the engine already decided ahead of the history, so a
// narration describing a move or a combat action cannot contradict it.
func engineNote(note, recent string) string {
	if strings.TrimSpace(note) == "" {
		return recent
	}
	return "Just now, decided by the rules engine: " + note + "\n\n" + recent
}

// currentLocation is where the party is standing, or nil when nothing tracks it.
func (s *Service) currentLocation(ctx context.Context, req *Request) (*models.Location, error) {
	if s.Places == nil {
		return nil, nil
	}
	return s.Places.GetCurrentLocation(ctx, req.CampaignID)
}

// optionsFor assembles every closed list the parser chooses from.
func (s *Service) optionsFor(
	actor *models.Character,
	targets, npcNames, interactables, exits []string,
) models.ActionOptions {
	options := models.ActionOptionsFor(actor, targets, npcNames...)
	options.Interactables = interactables
	options.Exits = exits
	return options
}

// resolveInteraction does something to a thing in the room.
//
// Returns (nil, nil, "", nil) when there is no world to act on, so the turn can
// fall back to describing what the character did. A refusal is the situation --
// the thing is locked, or does not do that -- rather than an error.
func (s *Service) resolveInteraction(
	ctx context.Context,
	req *Request,
	actor *models.Character,
	intent models.Intent,
	location *models.Location,
) (*InteractionResult, *rules.CheckResult, string, error) {
	if location == nil {
		return nil, nil, "", nil
	}

	target, ok := location.Interactable(intent.Target)
	if !ok {
		return nil, nil, fmt.Sprintf(
			"There is no %q here. What did you want to look at?", intent.Target), nil
	}

	kind := intent.Interaction
	if kind == "" {
		kind = models.InteractExamine
	}
	if !target.Allows(kind) {
		return nil, nil, fmt.Sprintf(
			"The %s is not something you can %s.", target.Name, kind), nil
	}

	result := &InteractionResult{Target: target.Name, Kind: kind}

	switch kind {
	case models.InteractSearch:
		check := s.searchCheck(actor, location, models.SkillPerception)

		// The engine compares the roll with each hidden thing's DC. Nothing
		// here is a judgement call, and the narrator is told afterwards --
		// which is why hidden things can be kept out of its prompt entirely.
		for _, found := range location.Discover(models.SkillPerception, check.Roll.Total) {
			result.Discovered = append(result.Discovered, found.Name)
			if reveals := strings.TrimSpace(found.Reveals); reveals != "" {
				result.Revealed = append(result.Revealed, reveals)
			}
		}
		for _, exit := range location.DiscoverExits(check.Roll.Total) {
			result.Discovered = append(result.Discovered, exit.Direction)
		}
		if reveals := strings.TrimSpace(target.Reveals); reveals != "" && target.State != models.StateSearched {
			result.Revealed = append(result.Revealed, reveals)
		}
		target.State = models.StateSearched
		result.Succeeded = len(result.Discovered) > 0 || len(result.Revealed) > 0

		if err := s.saveLocation(ctx, req, location); err != nil {
			return nil, nil, "", err
		}
		result.State = target.State
		return result, &check, "", nil

	case models.InteractUnlock:
		if target.State != models.StateLocked {
			return nil, nil, fmt.Sprintf("The %s is not locked.", target.Name), nil
		}
		skill := target.UnlockSkill
		if !skill.Valid() {
			skill = models.SkillSleightOfHand
		}
		check := s.engine.SkillCheck(actor, skill, target.UnlockDC, intent.Advantage.Mode())
		result.Succeeded = target.Unlock(check.Roll.Total)
		result.State = target.State

		if err := s.saveLocation(ctx, req, location); err != nil {
			return nil, nil, "", err
		}
		return result, &check, "", nil

	case models.InteractOpen:
		if ok, reason := target.CanOpen(); !ok {
			// A locked chest is a fact about the world, not a failed roll.
			return nil, nil, capitalise(reason) + ". Try picking it, or forcing it.", nil
		}
		target.State = models.StateOpen
		result.Succeeded, result.State = true, target.State
		if reveals := strings.TrimSpace(target.Reveals); reveals != "" {
			result.Revealed = append(result.Revealed, reveals)
		}
		if err := s.saveLocation(ctx, req, location); err != nil {
			return nil, nil, "", err
		}
		return result, nil, "", nil

	default:
		// Examining, pulling, climbing: nothing to decide, so it is described.
		result.Succeeded = true
		result.State = target.State
		return result, nil, "", nil
	}
}

// searchCheck rolls a search, folding in how dark the room is.
//
// Dim light is lightly obscured, which is disadvantage on sight-based
// Perception. It is a rule, not atmosphere.
func (s *Service) searchCheck(actor *models.Character, location *models.Location, skill models.Skill) rules.CheckResult {
	mode := location.Lighting.PerceptionMode()
	return s.engine.SkillCheck(actor, skill, models.DifficultyClasses["medium"], mode)
}

func (s *Service) saveLocation(ctx context.Context, req *Request, location *models.Location) error {
	if s.Places == nil {
		return nil
	}
	s.stage(func(ctx context.Context) error { return s.Places.SaveLocation(ctx, req.CampaignID, location) })
	return nil
}

// interactionFacts adds what was found to the check's own facts.
func interactionFacts(check *rules.CheckResult, interaction *InteractionResult) map[string]string {
	facts := check.Facts()
	facts["target"] = interaction.Target
	facts["interaction"] = string(interaction.Kind)

	found := "nothing new"
	if len(interaction.Revealed) > 0 {
		found = strings.Join(interaction.Revealed, "; ")
	} else if len(interaction.Discovered) > 0 {
		found = strings.Join(interaction.Discovered, "; ")
	}
	facts["found"] = found
	return facts
}

// sceneOf prefers the tracked room over the caller's free-text scene.
func sceneOf(location *models.Location, scene string) string {
	if location != nil {
		return location.SceneBlock()
	}
	return orDefault(scene, "unspecified")
}

func capitalise(s string) string {
	if s == "" {
		return s
	}
	return strings.ToUpper(s[:1]) + s[1:]
}

func fromNarrative(prose *ai.NarrativeResponse) *ai.NarrationResponse {
	return &ai.NarrationResponse{
		Text: prose.Narrative, Usage: prose.Usage, TokensUsed: prose.TokensUsed,
		Cost: prose.Cost, ProcessingTime: prose.ProcessingTime,
	}
}

// Receipt is a read-only check. No parsing, dice or provider calls.
func (s *Service) Receipt(ctx context.Context, campaign, key string) (*models.StoryEvent, error) {
	store, ok := s.events.(interface {
		ActionReceipt(context.Context, string, string) (*models.StoryEvent, error)
	})
	if !ok {
		return nil, errors.New("receipt store unavailable")
	}
	return store.ActionReceipt(ctx, campaign, key)
}
