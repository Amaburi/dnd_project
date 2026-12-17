// Package encounter plays a monster's turn.
//
// The combat tracker knew whose turn it was and the rules engine knew how to
// resolve an attack, but nothing joined them: an encounter could be created,
// initiative rolled and turns advanced, and no monster ever swung. Every fight
// was one-sided. This is the thread between them.
//
// The order mirrors application/turn and is deliberate:
//
//	whose turn → may they act → choose → resolve → persist → narrate → log → advance
//
// Choosing comes from the model and resolving does not. The model proposes an
// action from the statblock; the engine decides whether it lands.
package encounter

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/dnd-campaign/manager/internal/domain/combat"
	"github.com/dnd-campaign/manager/internal/domain/models"
	"github.com/dnd-campaign/manager/internal/domain/rules"
	"github.com/dnd-campaign/manager/internal/infrastructure/ai"
)

// The stores this service needs, named as narrowly as it uses them.
type (
	// EncounterStore reads and writes the fight in progress.
	EncounterStore interface {
		GetEncounterByEncounterID(ctx context.Context, campaignID, encounterID string) (*models.CombatEncounter, error)
		SaveEncounterState(ctx context.Context, campaignID string, e *models.CombatEncounter) error
	}

	// MonsterStore reads the acting statblock and writes back what it lost.
	MonsterStore interface {
		GetMonsterByMonsterID(ctx context.Context, campaignID, monsterID string) (*models.Monster, error)
		UpdateHitPoints(ctx context.Context, campaignID, monsterID string, hp models.HitPoints) error
	}

	// CharacterStore writes back what a character lost.
	//
	// Without this a monster's blow lands in the encounter and evaporates: the
	// party would heal itself simply by leaving the fight.
	CharacterStore interface {
		GetCharacterByCharacterID(ctx context.Context, campaignID, characterID string) (*models.Character, error)
		UpdateVitals(ctx context.Context, campaignID, characterID string, hp models.HitPoints, saves models.DeathSaves) error

		// UpdateExperience writes a character's new experience total: the
		// party is paid when a fight is won.
		UpdateExperience(ctx context.Context, characterID string, xp int) error
		UpdateSpellSlots(ctx context.Context, characterID string, spells models.Spells) error
	}

	// EventStore is the campaign's memory.
	EventStore interface {
		AppendEvent(ctx context.Context, event *models.StoryEvent) error
	}

	// Narrator is the subset of ai.Service a monster's turn uses.
	Narrator interface {
		ChooseTactics(ctx context.Context, req *ai.TacticsRequest) (*ai.TacticsResponse, error)
		NarrateAction(ctx context.Context, req *ai.NarrationRequest) (*ai.NarrationResponse, error)
		NarrateCheck(ctx context.Context, req *ai.NarrationRequest) (*ai.NarrationResponse, error)
	}
)

// Service resolves one combatant's turn.
type Service struct {
	encounters EncounterStore
	monsters   MonsterStore
	characters CharacterStore
	events     EventStore
	narrator   Narrator
	engine     *rules.Engine
}

// NewService wires an encounter service.
func NewService(
	encounters EncounterStore,
	monsters MonsterStore,
	characters CharacterStore,
	events EventStore,
	narrator Narrator,
	engine *rules.Engine,
) *Service {
	return &Service{
		encounters: encounters, monsters: monsters, characters: characters,
		events: events, narrator: narrator, engine: engine,
	}
}

// Result is what one resolved turn produced.
type Result struct {
	Round int    `json:"round"`
	Actor string `json:"actor"`

	// AwaitingPlayer marks a turn that belongs to a player character. The
	// service will not take it: resolving it automatically would play the game
	// for them. They act through the action endpoint instead.
	AwaitingPlayer bool `json:"awaiting_player"`

	// Skipped marks a turn nothing happened on, with the reason.
	Skipped    bool   `json:"skipped"`
	SkipReason string `json:"skip_reason,omitempty"`

	// DeathSave is set when the turn belonged to a dying character. Rolling
	// one is not a choice, so it is not left to the player.
	DeathSave *rules.DeathSaveResult `json:"death_save,omitempty"`

	Target    string `json:"target,omitempty"`
	Action    string `json:"action,omitempty"`
	Rationale string `json:"rationale,omitempty"`

	// Attacks is every attack the turn made, in order; Attack is the first,
	// kept for callers that only ever expected one. A multiattack is several.
	Attack      *rules.AttackResult  `json:"attack,omitempty"`
	Attacks     []rules.AttackResult `json:"attacks,omitempty"`
	Multiattack bool                 `json:"multiattack,omitempty"`

	// Fled reports a monster that took the Disengage action and left the fight.
	Fled bool `json:"fled,omitempty"`

	// Fleeing reports a creature that spent its turn running because a spell
	// made it -- Fear. It is still in the fight.
	Fleeing bool `json:"fleeing,omitempty"`

	// StoodUp reports a prone monster that got to its feet first.
	StoodUp bool `json:"stood_up,omitempty"`

	// Escape is a turn spent breaking free of a web or a grapple.
	Escape *rules.EscapeResult `json:"escape,omitempty"`

	// EndOfTurn is what the turn's end brought: repeated saves, and effects
	// that ran out. EffectsEnded is everything else that ended -- a grapple
	// whose grappler fell, a spell whose concentration broke.
	EndOfTurn    *rules.EndOfTurn     `json:"end_of_turn,omitempty"`
	EffectsEnded []models.EndedEffect `json:"effects_ended,omitempty"`

	// Fallback reports that the model's choice was unusable and a default was
	// substituted, rather than the turn being lost.
	Fallback     bool   `json:"fallback,omitempty"`
	FallbackNote string `json:"fallback_note,omitempty"`

	// Concentration is the first save a damaged caster made to hold their
	// spell; ConcentrationChecks is every one, because each hit of a
	// multiattack is its own instance of damage and its own save.
	Concentration       *rules.ConcentrationResult  `json:"concentration,omitempty"`
	ConcentrationChecks []rules.ConcentrationResult `json:"concentration_checks,omitempty"`

	Narration string `json:"narration,omitempty"`

	NextCombatant string `json:"next_combatant,omitempty"`
	Outcome       string `json:"outcome,omitempty"`

	// XP is what a won fight paid the party, set on the turn that ended it.
	XP *models.XPAward `json:"xp,omitempty"`

	Event      *models.StoryEvent `json:"event,omitempty"`
	TokensUsed int                `json:"tokens_used"`
	Cost       float64            `json:"cost_usd"`
	Elapsed    time.Duration      `json:"elapsed"`
}

// ResolveTurn plays the current combatant's turn.
func (s *Service) ResolveTurn(ctx context.Context, campaignID, encounterID string) (*Result, error) {
	started := time.Now()

	encounter, err := s.encounters.GetEncounterByEncounterID(ctx, campaignID, encounterID)
	if err != nil {
		return nil, err
	}
	if encounter == nil {
		return nil, models.NotFound("encounter")
	}

	tracker := combat.NewTracker(encounter)
	if tracker.Phase() != models.PhaseActive {
		return nil, models.Invalid(
			"the encounter is %s; roll initiative before taking turns", tracker.Phase())
	}

	current, ok := tracker.Current()
	if !ok {
		return nil, models.Invalid("the encounter has no combatant whose turn it is")
	}

	// Hit points are refreshed from the sheet and the statblock before
	// anything is decided.
	//
	// The encounter is not the only thing that damages a creature: a player
	// attacking through the action endpoint writes to the monster's statblock,
	// and healing outside a fight writes to the character sheet. Without this,
	// the goblin the party beat to 1 hit point came back to full on its own
	// turn. The source document is authoritative; the combatant is a working
	// copy refreshed at the start of every turn.
	if err := s.refresh(ctx, campaignID, encounter); err != nil {
		return nil, err
	}

	result := &Result{Round: tracker.Round(), Actor: current.Name}

	// A dying character rolls a death save. It is automatic, not a decision,
	// so leaving it to the player means a character who never stabilises and
	// never dies.
	if current.Status == models.CombatantDying {
		save, err := s.engine.DeathSave(current)
		if err != nil {
			return nil, err
		}
		result.DeathSave = &save
		result.SkipReason = save.Summary()

		if err := s.persistTarget(ctx, campaignID, current); err != nil {
			return nil, err
		}
		if err := s.finish(ctx, campaignID, tracker, result, started); err != nil {
			return nil, err
		}
		return result, nil
	}

	// Whether the creature can act at all is settled before whose turn it is.
	// An unconscious or paralysed player character has no turn to take, and
	// reporting it as awaiting them would stall the fight on input that can
	// never come. The turn still passes: a skipped turn is still a turn.
	if canAct, reason := current.CanAct(); !canAct {
		result.Skipped, result.SkipReason = true, reason
		if err := s.finish(ctx, campaignID, tracker, result, started); err != nil {
			return nil, err
		}
		return result, nil
	}

	// A player's turn belongs to the player.
	if current.Side() == models.SideParty && current.SourceType != models.SourceCompanion {
		result.AwaitingPlayer = true
		result.Elapsed = time.Since(started)
		return result, nil
	}

	// A monster on the ground gets up before anything else, as any DM plays it:
	// staying prone costs it its attacks and hands the party advantage. It costs
	// half its speed, and is refused at speed 0 -- a grappled creature stays down.
	if current.HasCondition(models.ConditionProne) && current.StandUp() == nil {
		result.StoodUp = true
	}

	// Fear decides the turn before the creature does: it must Dash away from
	// what it fears. Held fast, it has nowhere to run and fights on.
	if effect, compelled := current.CompelledToFlee(); compelled {
		if canMove, _ := current.CanMove(); canMove {
			if _, err := current.Spend(models.CostAction); err != nil {
				result.Skipped, result.SkipReason = true, err.Error()
			} else {
				current.MovementRemaining += current.Speed
				result.Fleeing, result.Action = true, "Dash"
				from := effect.Source
				if source := find(encounter, effect.SourceID); source != nil {
					from = source.Name
				}
				result.Narration = fmt.Sprintf("%s flees in terror from %s.", current.Name, from)
			}
			if err := s.finish(ctx, campaignID, tracker, result, started); err != nil {
				return nil, err
			}
			return result, nil
		}
	}

	if current.SourceType == models.SourceCompanion {
		return s.companion(ctx, campaignID, tracker, current, result, started)
	}
	monster, err := s.monsters.GetMonsterByMonsterID(ctx, campaignID, current.SourceID)
	if err != nil {
		return nil, err
	}
	if monster == nil {
		return nil, models.NotFound("monster " + current.SourceID)
	}

	allies, enemies := sides(encounter, current)
	if len(enemies) == 0 {
		result.Skipped, result.SkipReason = true, "there is no one left to attack"
		if err := s.finish(ctx, campaignID, tracker, result, started); err != nil {
			return nil, err
		}
		return result, nil
	}

	tactics, err := s.narrator.ChooseTactics(ctx, &ai.TacticsRequest{
		Monster: monster, Self: *current,
		Enemies: enemies, Allies: allies, Round: tracker.Round(),
	})
	if err != nil {
		return nil, err
	}
	result.TokensUsed += tactics.TokensUsed
	result.Cost += tactics.Cost
	result.Rationale = tactics.Choice.Rationale
	result.Fallback, result.FallbackNote = tactics.Fallback, tactics.FallbackNote

	// A creature that wants out takes the Disengage action and leaves. It
	// provokes nothing, which is the point of disengaging, and costs no
	// narration call: the engine's sentence is enough for a retreat. A creature
	// that cannot move cannot leave, and plays its turn instead.
	canMove, _ := current.CanMove()
	if tactics.Choice.Retreat && canMove {
		if _, err := current.Spend(models.CostAction); err != nil {
			result.Skipped, result.SkipReason = true, err.Error()
		} else {
			current.Disengaged = true
			current.Status = models.CombatantFled
			result.Fled = true
			result.Action = "Disengage"
			result.Narration = fmt.Sprintf("%s disengages and flees the fight.", current.Name)
		}
		if err := s.finish(ctx, campaignID, tracker, result, started); err != nil {
			return nil, err
		}
		return result, nil
	}

	if tactics.Choice.Escape {
		if held := current.Escapable(); len(held) > 0 {
			if err := s.escape(ctx, campaignID, tracker, current, monster, held[0], result); err != nil {
				return nil, err
			}
			if err := s.finish(ctx, campaignID, tracker, result, started); err != nil {
				return nil, err
			}
			return result, nil
		}
	}

	if tactics.Action == nil || tactics.Target == nil {
		result.Skipped, result.SkipReason = true, "no usable action was available"
		if err := s.finish(ctx, campaignID, tracker, result, started); err != nil {
			return nil, err
		}
		return result, nil
	}

	sequence := attackSequence(monster, *tactics.Action)
	if len(sequence) == 0 {
		result.Skipped, result.SkipReason = true, fmt.Sprintf("%s has no attack it can roll", tactics.Action.Name)
		if err := s.finish(ctx, campaignID, tracker, result, started); err != nil {
			return nil, err
		}
		return result, nil
	}

	// One action, however many attacks it contains.
	if _, err := current.Spend(models.CostAction); err != nil {
		result.Skipped, result.SkipReason = true, err.Error()
		if err := s.finish(ctx, campaignID, tracker, result, started); err != nil {
			return nil, err
		}
		return result, nil
	}
	result.Action = tactics.Action.Name
	result.Multiattack = tactics.Action.IsMultiattack()

	// The target is resolved against the encounter's own slice, so damage
	// lands on the combatant the tracker is tracking rather than on a copy.
	target := find(encounter, tactics.Target.CombatantID)
	if target == nil {
		return nil, models.Invalid("%s is not in this encounter", tactics.Target.Name)
	}

	saves := s.saveModifiers(ctx, campaignID)
	for _, action := range sequence {
		// An attack that has dropped its target moves on rather than swinging
		// at a body. It moves to someone still standing: finishing off the
		// dying is a choice this policy does not make for the monster.
		if target.IsOut() {
			if target = nextTarget(encounter, current); target == nil {
				break
			}
		}

		attack, err := s.engine.MonsterAttackWith(current, action, target, rules.MonsterAttackOptions{
			TargetSave: saves.forTarget(target), Now: encounter.CombatState.Stamp(),
		})
		// A store failure behind the target's save outranks the refusal it
		// caused.
		if saves.err != nil {
			return nil, saves.err
		}
		if err != nil {
			return nil, err
		}
		result.Attacks = append(result.Attacks, attack)

		if err := s.persistTarget(ctx, campaignID, target); err != nil {
			return nil, err
		}
		// Each hit is its own instance of damage, and so its own threat to a
		// held spell.
		if attack.Damage != nil && attack.Damage.Dealt > 0 {
			if err := s.threatenConcentration(ctx, campaignID, encounter, target, attack.Damage.Dealt, result); err != nil {
				return nil, err
			}
			tracker.RecordDamage(current.Name, target.Name, attack.Damage.Dealt, attack.Damage.Type)
		}
	}

	if len(result.Attacks) == 0 {
		result.Skipped, result.SkipReason = true, "there is no one left standing to attack"
		if err := s.finish(ctx, campaignID, tracker, result, started); err != nil {
			return nil, err
		}
		return result, nil
	}
	result.Attack = &result.Attacks[0]
	result.Target = result.Attacks[0].Target

	narration, err := s.narrator.NarrateAction(ctx, &ai.NarrationRequest{
		Facts:   combinedFacts(result.Attacks, tactics.Action.Name),
		Context: fmt.Sprintf("round %d of a fight", tracker.Round()),
	})
	if err != nil {
		return nil, err
	}
	result.Narration = narration.Text
	result.TokensUsed += narration.TokensUsed
	result.Cost += narration.Cost
	tracker.RecordNarration(narration.Text)

	if err := s.finish(ctx, campaignID, tracker, result, started); err != nil {
		return nil, err
	}
	return result, nil
}

// OpportunityAttack resolves a declared reaction: the reactor strikes a creature
// that left its reach.
//
// Declared, because nothing here models where anyone stands, and because a
// player's reaction is the player's choice to make. It spends the reactor's
// reaction and advances no one's turn -- a reaction happens inside someone
// else's.
func (s *Service) OpportunityAttack(
	ctx context.Context,
	campaignID, encounterID, reactorID, targetID, weaponName string,
) (*Result, error) {
	started := time.Now()

	encounter, err := s.encounters.GetEncounterByEncounterID(ctx, campaignID, encounterID)
	if err != nil {
		return nil, err
	}
	if encounter == nil {
		return nil, models.NotFound("encounter")
	}
	tracker := combat.NewTracker(encounter)
	if tracker.Phase() != models.PhaseActive {
		return nil, models.Invalid("the encounter is %s; reactions happen during a fight", tracker.Phase())
	}
	if err := s.refresh(ctx, campaignID, encounter); err != nil {
		return nil, err
	}

	reactor, target := find(encounter, reactorID), find(encounter, targetID)
	switch {
	case reactor == nil:
		return nil, models.Invalid("%q is not in this encounter", reactorID)
	case target == nil:
		return nil, models.Invalid("%q is not in this encounter", targetID)
	case target.IsOut():
		return nil, models.Invalid("%s is no longer in the fight", target.Name)
	case reactor.Side() == target.Side():
		return nil, models.Invalid("an opportunity attack is made against an enemy, and %s is on %s's side",
			target.Name, reactor.Name)
	}

	result := &Result{Round: tracker.Round(), Actor: reactor.Name, Target: target.Name, Action: "Opportunity Attack"}
	var attack rules.AttackResult

	switch reactor.SourceType {
	case models.SourceMonster:
		monster, err := s.monsters.GetMonsterByMonsterID(ctx, campaignID, reactor.SourceID)
		if err != nil {
			return nil, err
		}
		if monster == nil {
			return nil, models.NotFound("monster " + reactor.SourceID)
		}
		saves := s.saveModifiers(ctx, campaignID)
		attack, err = s.engine.MonsterOpportunityAttackWith(reactor, monster, target, rules.MonsterAttackOptions{
			TargetSave: saves.forTarget(target), Now: encounter.CombatState.Stamp(),
		})
		// A store failure behind the target's save outranks the refusal it
		// caused.
		if saves.err != nil {
			return nil, saves.err
		}
		if err != nil {
			return nil, err
		}

	case models.SourceCharacter:
		character, err := s.characters.GetCharacterByCharacterID(ctx, campaignID, reactor.SourceID)
		if err != nil {
			return nil, err
		}
		if character == nil {
			return nil, models.NotFound("character " + reactor.SourceID)
		}
		weapon, ok := meleeWeapon(character, weaponName)
		if !ok {
			return nil, models.Invalid("%s has no melee weapon to make an opportunity attack with", character.Name)
		}
		now := encounter.CombatState.Stamp()
		attack, err = s.engine.CharacterOpportunityAttack(character, reactor, weapon, target,
			rules.AttackOptions{SneakAttackAvailable: reactor.CanSneakAttack(now)})
		if err != nil {
			return nil, err
		}
		if attack.SneakAttack {
			reactor.UseSneakAttack(now)
		}

	default:
		return nil, models.Invalid("%s cannot take reactions here", reactor.Name)
	}

	result.Attacks = []rules.AttackResult{attack}
	result.Attack = &result.Attacks[0]

	if err := s.persistTarget(ctx, campaignID, target); err != nil {
		return nil, err
	}
	if attack.Damage != nil && attack.Damage.Dealt > 0 {
		if err := s.threatenConcentration(ctx, campaignID, encounter, target, attack.Damage.Dealt, result); err != nil {
			return nil, err
		}
		tracker.RecordDamage(reactor.Name, target.Name, attack.Damage.Dealt, attack.Damage.Type)
	}

	// Saved before narration, for the same reason a turn is: the damage is
	// already on the statblock, and losing the spent reaction would let it be
	// taken again.
	result.EffectsEnded = append(result.EffectsEnded, encounter.SweepEffects()...)
	if err := s.encounters.SaveEncounterState(ctx, campaignID, encounter); err != nil {
		return nil, err
	}

	narration, err := s.narrator.NarrateAction(ctx, &ai.NarrationRequest{
		Facts:   attack.Facts(),
		Context: fmt.Sprintf("an opportunity attack during round %d", tracker.Round()),
	})
	if err != nil {
		return nil, err
	}
	result.Narration = narration.Text
	result.TokensUsed, result.Cost = narration.TokensUsed, narration.Cost
	tracker.RecordNarration(narration.Text)

	if outcome, decided := tracker.EndIfDecided(); decided {
		result.Outcome = outcome
	}
	award, err := s.payExperience(ctx, campaignID, encounter, result.Outcome)
	if err != nil {
		return nil, err
	}
	result.XP = award
	if err := s.logTurn(ctx, encounter, result); err != nil {
		return nil, err
	}
	if err := s.encounters.SaveEncounterState(ctx, campaignID, encounter); err != nil {
		return nil, err
	}
	result.Elapsed = time.Since(started)
	return result, nil
}

// meleeWeapon finds a character's melee weapon by name, or their first one.
func meleeWeapon(character *models.Character, name string) (models.InventoryItem, bool) {
	candidates := append(append([]models.InventoryItem(nil), character.Equipment.Weapons...), character.Inventory...)
	for _, item := range candidates {
		if item.Weapon == nil || item.Weapon.RangeNormal > 0 {
			continue
		}
		if name == "" || strings.EqualFold(item.Name, name) {
			return item, true
		}
	}
	return models.InventoryItem{}, false
}

// finish logs the turn, advances the order, ends a decided fight and saves.
//
// Everything after the attack happens here so a skipped turn and a resolved one
// leave the encounter in the same shape.
func (s *Service) finish(
	ctx context.Context,
	campaignID string,
	tracker *combat.Tracker,
	result *Result,
	started time.Time,
) error {
	encounter := tracker.Encounter()

	// The turn ends before it is logged, so the log carries what its end
	// brought: the save that broke Hold Person is part of the goblin's turn.
	if current, ok := tracker.Current(); ok {
		end, err := s.endTurn(ctx, campaignID, encounter, current, result.Fleeing)
		if err != nil {
			return err
		}
		if !end.IsEmpty() {
			result.EndOfTurn = &end
		}
	}
	result.EffectsEnded = append(result.EffectsEnded, encounter.SweepEffects()...)

	if result.Action == "rawat" || result.Action == "jaga" || result.Attack != nil || result.Skipped || result.DeathSave != nil || result.Fled ||
		result.Fleeing || result.Escape != nil {
		if err := s.logTurn(ctx, encounter, result); err != nil {
			return err
		}
	}

	// A fight is checked for a winner before the turn passes, so a killing
	// blow ends the encounter rather than handing initiative to a corpse.
	if outcome, decided := tracker.EndIfDecided(); decided {
		result.Outcome = outcome
	} else if next, ok := tracker.NextTurn(); ok {
		result.NextCombatant = next.Name
		// "Until your next turn" runs out as that turn begins, which is now.
		result.EffectsEnded = append(result.EffectsEnded,
			encounter.ExpireAtTurnStart(next.CombatantID, encounter.CombatState.Stamp())...)
	}

	// A won fight pays the party, once, before the encounter is written down.
	award, err := s.payExperience(ctx, campaignID, encounter, result.Outcome)
	if err != nil {
		return err
	}
	result.XP = award

	if err := s.encounters.SaveEncounterState(ctx, campaignID, encounter); err != nil {
		return err
	}
	result.Elapsed = time.Since(started)
	return nil
}

// threatenConcentration makes a damaged caster hold their spell or lose it.
//
// Losing it lifts whatever the spell imposed. Without that step a dropped Hold
// Person leaves its victim paralysed for the rest of the campaign, which is
// worse than never having enforced concentration at all.
func (s *Service) threatenConcentration(
	ctx context.Context,
	campaignID string,
	encounter *models.CombatEncounter,
	target *models.Combatant,
	damage int,
	result *Result,
) error {
	if target.SourceType != models.SourceCharacter {
		return nil
	}

	character, err := s.characters.GetCharacterByCharacterID(ctx, campaignID, target.SourceID)
	if err != nil {
		return err
	}
	if character == nil || !character.IsConcentrating() {
		return nil
	}

	// The sheet has to agree with the combatant before the save is rolled:
	// being knocked out ends concentration without one.
	character.CombatStats.HitPoints = target.HitPoints
	character.Conditions = target.Conditions

	check, err := s.engine.ConcentrationCheck(character, damage)
	if err != nil {
		return err
	}
	// Only a check that did something is worth reporting: a caster who was not
	// concentrating, or took no damage, rolled nothing.
	if check.Check != nil || check.Broken {
		result.ConcentrationChecks = append(result.ConcentrationChecks, check)
		if result.Concentration == nil {
			first := check
			result.Concentration = &first
		}
	}

	// Ending the spell ends what it imposed -- on everyone, and only what it
	// imposed: a creature webbed by this caster and entangled by another stays
	// restrained.
	if check.Broken {
		held := models.Concentration{Spell: check.Spell, Condition: check.Condition, Targets: check.Targets}
		result.EffectsEnded = append(result.EffectsEnded, encounter.LiftSpell(target.CombatantID, held)...)
	}
	return s.characters.UpdateSpellSlots(ctx, target.SourceID, character.Spells)
}

// refresh reloads every combatant's hit points from its source document.
//
// A combatant with no source -- an ad-hoc creature that lives only in the
// encounter -- is left alone: there is nothing to refresh it from.
func (s *Service) refresh(ctx context.Context, campaignID string, encounter *models.CombatEncounter) error {
	for i := range encounter.Combatants {
		c := &encounter.Combatants[i]
		switch c.SourceType {
		case models.SourceMonster:
			monster, err := s.monsters.GetMonsterByMonsterID(ctx, campaignID, c.SourceID)
			if err != nil {
				return err
			}
			if monster != nil {
				c.SyncHitPoints(monster.HitPoints)
				// Encounters saved before creature types were recorded learn
				// them here, so Hold Person refuses a wolf in those too.
				if c.CreatureType == "" {
					c.CreatureType = monster.Type
				}
			}
		case models.SourceCharacter:
			character, err := s.characters.GetCharacterByCharacterID(ctx, campaignID, c.SourceID)
			if err != nil {
				return err
			}
			if character != nil {
				c.SyncHitPoints(character.CombatStats.HitPoints)
				if c.CreatureType == "" {
					c.CreatureType = models.CreatureHumanoid
				}
			}
		}
	}
	return nil
}

// persistTarget writes the target's hit points back to whatever it came from.
func (s *Service) persistTarget(ctx context.Context, campaignID string, target *models.Combatant) error {
	switch target.SourceType {
	case models.SourceCharacter:
		// Death saves travel with the hit points: failures rolled in a fight
		// used to stay in the encounter and never reach the sheet.
		return s.characters.UpdateVitals(ctx, campaignID, target.SourceID, target.HitPoints, target.DeathSaves)
	case models.SourceMonster:
		return s.monsters.UpdateHitPoints(ctx, campaignID, target.SourceID, target.HitPoints)
	default:
		// A combatant with no source is an ad-hoc creature that lives only in
		// the encounter, and the encounter is saved anyway.
		return nil
	}
}

// logTurn appends the turn to the campaign's memory.
func (s *Service) logTurn(ctx context.Context, encounter *models.CombatEncounter, result *Result) error {
	// Standalone encounters have no session journal.
	if encounter.SessionID == "" {
		return nil
	}
	summary := result.SkipReason
	switch {
	case len(result.Attacks) > 0:
		parts := make([]string, 0, len(result.Attacks))
		for _, a := range result.Attacks {
			parts = append(parts, a.Summary())
		}
		summary = strings.Join(parts, "; then ")
	case result.Fled, result.Fleeing:
		summary = result.Narration
	case result.Escape != nil:
		summary = result.Escape.Summary()
	}
	if result.StoodUp {
		summary = fmt.Sprintf("%s gets up; %s", result.Actor, summary)
	}
	if result.EndOfTurn != nil {
		summary = strings.TrimPrefix(summary+"; "+result.EndOfTurn.Summary(), "; ")
	}

	event := &models.StoryEvent{
		CampaignID: encounter.CampaignID,
		SessionID:  encounter.SessionID,
		EventType:  "combat_action",
		Trigger: models.EventTrigger{
			Type: "ai_initiated", Intent: result.Action, Target: result.Target,
		},
		Narrative: models.NarrativeInfo{
			AIGeneratedText:  result.Narration,
			DMInterpretation: summary,
		},
		Timestamp: time.Now().UTC(),
	}
	if err := s.events.AppendEvent(ctx, event); err != nil {
		return err
	}
	result.Event = event
	return nil
}

// sides splits the encounter into the actor's allies and its enemies.
func sides(encounter *models.CombatEncounter, actor *models.Combatant) (allies, enemies []models.Combatant) {
	for i := range encounter.Combatants {
		c := &encounter.Combatants[i]
		if c.CombatantID == actor.CombatantID || c.IsOut() {
			continue
		}
		if c.Side() == actor.Side() {
			allies = append(allies, *c)
		} else {
			enemies = append(enemies, *c)
		}
	}
	return allies, enemies
}

// attackSequence expands the chosen action into the attacks it makes.
//
// A multiattack becomes each named part, as many times as it says; any part the
// engine cannot roll -- a Frightful Presence, say -- is left out rather than
// failing the whole turn.
func attackSequence(monster *models.Monster, chosen models.MonsterAction) []models.MonsterAction {
	if !chosen.IsMultiattack() {
		if chosen.AttackBonus == nil {
			return nil
		}
		return []models.MonsterAction{chosen}
	}

	var sequence []models.MonsterAction
	for _, part := range chosen.Multiattack {
		action, ok := monster.Action(part.ActionName)
		if !ok || action.AttackBonus == nil {
			continue
		}
		for i := 0; i < part.Count; i++ {
			sequence = append(sequence, action)
		}
	}
	return sequence
}

// nextTarget is the first enemy of the actor still in the fight.
func nextTarget(encounter *models.CombatEncounter, actor *models.Combatant) *models.Combatant {
	for i := range encounter.Combatants {
		c := &encounter.Combatants[i]
		if c.Side() != actor.Side() && !c.IsOut() {
			return c
		}
	}
	return nil
}

// combinedFacts describes a whole turn's attacks for one narration.
//
// One narration per turn rather than one per attack: a multiattack is a single
// flurry to describe, and paying for a provider call per claw would double the
// cost of every owlbear.
func combinedFacts(attacks []rules.AttackResult, label string) map[string]string {
	last := attacks[len(attacks)-1]
	facts := last.Facts()
	if len(attacks) == 1 {
		return facts
	}

	hits, dealt, critical := 0, 0, false
	var weapons, summaries, targets []string
	seen := map[string]bool{}
	for _, a := range attacks {
		if a.Hit() {
			hits++
		}
		if a.Outcome == models.AttackCritical {
			critical = true
		}
		if a.Damage != nil {
			dealt += a.Damage.Dealt
		}
		weapons = append(weapons, a.Weapon)
		summaries = append(summaries, a.Summary())
		if !seen[a.Target] {
			seen[a.Target] = true
			targets = append(targets, a.Target)
		}
	}

	facts["weapon"] = fmt.Sprintf("%s (%s)", label, strings.Join(weapons, ", "))
	facts["target"] = strings.Join(targets, " and ")
	facts["outcome"] = fmt.Sprintf("%d of %d attacks hit", hits, len(attacks))
	facts["hit"] = yesNo(hits > 0)
	facts["critical"] = yesNo(critical)
	facts["damage_total"] = strconv.Itoa(dealt)
	facts["fact_summary"] = strings.Join(summaries, "; then ")
	return facts
}

func yesNo(b bool) string {
	if b {
		return "yes"
	}
	return "no"
}

// find returns the encounter's own copy of a combatant, so damage lands on the
// creature the tracker is tracking.
func find(encounter *models.CombatEncounter, combatantID string) *models.Combatant {
	for i := range encounter.Combatants {
		if encounter.Combatants[i].CombatantID == combatantID {
			return &encounter.Combatants[i]
		}
	}
	return nil
}
