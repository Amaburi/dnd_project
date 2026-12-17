package encounter

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/dnd-campaign/manager/internal/domain/combat"
	"github.com/dnd-campaign/manager/internal/domain/models"
	"github.com/dnd-campaign/manager/internal/domain/rules"
	"github.com/dnd-campaign/manager/internal/infrastructure/ai"
)

// ErrCannotAdvance reports an encounter with no next turn to give: not
// started, already over, or with nobody left who takes turns.
var ErrCannotAdvance = errors.New("the encounter cannot advance")

// saveLookup finds combatants' saving throw modifiers from their source
// documents, reading each at most once per turn.
//
// A rules callback cannot return an error, so the first store failure is kept
// here and the caller checks it once the engine is done.
type saveLookup struct {
	ctx        context.Context
	campaignID string
	service    *Service
	monsters   map[string]*models.Monster
	characters map[string]*models.Character
	err        error
}

func (s *Service) saveModifiers(ctx context.Context, campaignID string) *saveLookup {
	return &saveLookup{
		ctx: ctx, campaignID: campaignID, service: s,
		monsters: map[string]*models.Monster{}, characters: map[string]*models.Character{},
	}
}

// modifier is a rules.SaveModifierFunc.
func (l *saveLookup) modifier(c *models.Combatant, ability models.Ability) (int, bool) {
	switch c.SourceType {
	case models.SourceCompanion:
		return c.InitiativeModifier, true
	case models.SourceMonster:
		if m := l.monster(c.SourceID); m != nil {
			return m.SavingThrowModifier(ability), true
		}
	case models.SourceCharacter:
		if ch := l.character(c.SourceID); ch != nil {
			return ch.SavingThrowModifier(ability), true
		}
	}
	return 0, false
}

// forTarget is the save a rider asks of one target, or nil when the target has
// no source to read it from -- which the engine refuses, rather than guessing 0.
func (l *saveLookup) forTarget(c *models.Combatant) func(models.Ability) int {
	if _, ok := l.modifier(c, models.AbilityStrength); !ok {
		return nil
	}
	return func(a models.Ability) int {
		bonus, _ := l.modifier(c, a)
		return bonus
	}
}

func (l *saveLookup) monster(id string) *models.Monster {
	if m, seen := l.monsters[id]; seen {
		return m
	}
	m, err := l.service.monsters.GetMonsterByMonsterID(l.ctx, l.campaignID, id)
	if err != nil && l.err == nil {
		l.err = err
	}
	l.monsters[id] = m
	return m
}

func (l *saveLookup) character(id string) *models.Character {
	if ch, seen := l.characters[id]; seen {
		return ch
	}
	ch, err := l.service.characters.GetCharacterByCharacterID(l.ctx, l.campaignID, id)
	if err != nil && l.err == nil {
		l.err = err
	}
	l.characters[id] = ch
	return ch
}

// endTurn resolves what happens as a combatant's turn closes.
func (s *Service) endTurn(
	ctx context.Context,
	campaignID string,
	encounter *models.CombatEncounter,
	current *models.Combatant,
	fled bool,
) (rules.EndOfTurn, error) {
	saves := s.saveModifiers(ctx, campaignID)
	end := s.engine.EndTurnEffects(encounter, current, fled, saves.modifier)
	return end, saves.err
}

// escape spends a monster's turn breaking free of what holds it.
func (s *Service) escape(
	ctx context.Context,
	campaignID string,
	tracker *combat.Tracker,
	current *models.Combatant,
	monster *models.Monster,
	effect models.ConditionEffect,
	result *Result,
) error {
	if ok, reason := current.CanSpend(models.CostAction); !ok {
		result.Skipped, result.SkipReason = true, reason
		return nil
	}

	// A grapple with no printed escape DC is a contest, and the grappler's
	// Athletics comes from their own sheet or statblock.
	var holder *rules.Holder
	if effect.EscapeGrapple && effect.DC <= 0 {
		found, err := s.holder(ctx, campaignID, tracker.Encounter(), effect.SourceID)
		if err != nil {
			return err
		}
		holder = found
	}

	escape, err := s.engine.Escape(current, effect, rules.MonsterEscapee(monster, current), holder)
	if err != nil {
		if errors.Is(err, models.ErrValidation) {
			result.Skipped, result.SkipReason = true, err.Error()
			return nil
		}
		return err
	}
	if _, err := current.Spend(models.CostAction); err != nil {
		return err
	}
	result.Escape, result.Action = &escape, "Escape"

	narration, err := s.narrator.NarrateCheck(ctx, &ai.NarrationRequest{
		Facts:   escape.Facts(),
		Context: fmt.Sprintf("round %d of a fight", tracker.Round()),
	})
	if err != nil {
		return err
	}
	result.Narration = narration.Text
	result.TokensUsed += narration.TokensUsed
	result.Cost += narration.Cost
	tracker.RecordNarration(narration.Text)
	return nil
}

// holder reads the Athletics of whoever holds a grapple.
func (s *Service) holder(ctx context.Context, campaignID string, encounter *models.CombatEncounter, combatantID string) (*rules.Holder, error) {
	grappler := find(encounter, combatantID)
	if grappler == nil {
		return nil, nil
	}
	switch grappler.SourceType {
	case models.SourceCharacter:
		character, err := s.characters.GetCharacterByCharacterID(ctx, campaignID, grappler.SourceID)
		if err != nil || character == nil {
			return nil, err
		}
		h := rules.CharacterHolder(character)
		return &h, nil
	case models.SourceMonster:
		monster, err := s.monsters.GetMonsterByMonsterID(ctx, campaignID, grappler.SourceID)
		if err != nil || monster == nil {
			return nil, err
		}
		h := rules.MonsterHolder(monster, grappler)
		return &h, nil
	}
	return nil, nil
}

// AdvanceResult is what passing a turn along brought.
type AdvanceResult struct {
	Round int    `json:"round"`
	Ended string `json:"ended"`

	EndOfTurn    *rules.EndOfTurn     `json:"end_of_turn,omitempty"`
	EffectsEnded []models.EndedEffect `json:"effects_ended,omitempty"`

	NextCombatant string `json:"next_combatant,omitempty"`
	Outcome       string `json:"outcome,omitempty"`

	// XP is what a fight won on this turn paid the party.
	XP *models.XPAward `json:"xp,omitempty"`

	Event     *models.StoryEvent      `json:"event,omitempty"`
	Encounter *models.CombatEncounter `json:"-"`
}

// AdvanceTurn ends the current turn and passes initiative on.
//
// This is how a player's turn ends. It used to be a bare tracker call in the
// handler, so nothing happened at the end of a player's turn at all: a character
// held by Hold Person never saved again, and a Ray of Sickness a player cast
// never wore off. It runs the same end-of-turn rules a monster's turn does.
func (s *Service) AdvanceTurn(ctx context.Context, campaignID, encounterID string) (*AdvanceResult, error) {
	encounter, err := s.encounters.GetEncounterByEncounterID(ctx, campaignID, encounterID)
	if err != nil {
		return nil, err
	}
	if encounter == nil {
		return nil, models.NotFound("encounter")
	}
	tracker := combat.NewTracker(encounter)
	if tracker.Phase() != models.PhaseActive {
		return nil, ErrCannotAdvance
	}
	if active, ok := tracker.Current(); ok && active.SourceType == models.SourceCompanion {
		return nil, ErrCannotAdvance
	}
	if err := s.refresh(ctx, campaignID, encounter); err != nil {
		return nil, err
	}

	out := &AdvanceResult{Round: tracker.Round(), Encounter: encounter}
	if current, ok := tracker.Current(); ok {
		out.Ended = current.Name
		end, err := s.endTurn(ctx, campaignID, encounter, current, false)
		if err != nil {
			return nil, err
		}
		if !end.IsEmpty() {
			out.EndOfTurn = &end
		}
	}
	out.EffectsEnded = encounter.SweepEffects()

	if outcome, decided := tracker.EndIfDecided(); decided {
		out.Outcome = outcome
	} else {
		next, ok := tracker.NextTurn()
		if !ok {
			return nil, ErrCannotAdvance
		}
		out.NextCombatant = next.Name
		out.EffectsEnded = append(out.EffectsEnded,
			encounter.ExpireAtTurnStart(next.CombatantID, encounter.CombatState.Stamp())...)
		if outcome, decided := tracker.EndIfDecided(); decided {
			out.Outcome = outcome
		}
	}

	// A fight that ended here pays the party, once.
	award, err := s.payExperience(ctx, campaignID, encounter, out.Outcome)
	if err != nil {
		return nil, err
	}
	out.XP = award

	// A turn end that changed something belongs in the campaign's memory; one
	// that changed nothing is noise.
	if out.EndOfTurn != nil || len(out.EffectsEnded) > 0 {
		var parts []string
		if out.EndOfTurn != nil {
			parts = append(parts, out.EndOfTurn.Summary())
		}
		for _, e := range out.EffectsEnded {
			parts = append(parts, e.Summary())
		}
		logged := &Result{Round: out.Round, Actor: out.Ended, SkipReason: strings.Join(parts, "; ")}
		if err := s.logTurn(ctx, encounter, logged); err != nil {
			return nil, err
		}
		out.Event = logged.Event
	}

	if err := s.encounters.SaveEncounterState(ctx, campaignID, encounter); err != nil {
		return nil, err
	}
	return out, nil
}

// payExperience pays the party for a fight they have just won.
//
// Experience for defeating monsters was in the tables from the start and
// nothing ever handed any out. "Defeating" includes driving off: a goblin that
// flees was still beaten, and a party cheated of the experience by a coward
// would have every reason to chase it down and finish it.
//
// It pays once. The encounter remembers, so advancing a finished fight again
// does not pay the party a second time.
func (s *Service) payExperience(
	ctx context.Context,
	campaignID string,
	encounter *models.CombatEncounter,
	outcome string,
) (*models.XPAward, error) {
	if outcome != "victory" || encounter.XPAward != nil {
		return nil, nil
	}

	var worth []int
	var defeated, recipients, ids []string
	for i := range encounter.Combatants {
		c := &encounter.Combatants[i]
		if c.Side() == models.SideFoes {
			if c.SourceType != models.SourceMonster {
				continue
			}
			monster, err := s.monsters.GetMonsterByMonsterID(ctx, campaignID, c.SourceID)
			if err != nil {
				return nil, err
			}
			if monster == nil {
				continue
			}
			worth = append(worth, monster.XP())
			defeated = append(defeated, c.Name)
			continue
		}
		// Everyone who was in the fight shares, including whoever is on the
		// floor at the end of it.
		if c.SourceType == models.SourceCharacter {
			recipients = append(recipients, c.Name)
			ids = append(ids, c.SourceID)
		}
	}

	award := models.ShareExperience(worth, len(ids))
	award.Defeated, award.Recipients = defeated, recipients

	if award.Share > 0 {
		for _, id := range ids {
			character, err := s.characters.GetCharacterByCharacterID(ctx, campaignID, id)
			if err != nil {
				return nil, err
			}
			if character == nil {
				continue
			}
			if err := character.AwardXP(award.Share); err != nil {
				return nil, err
			}
			if err := s.characters.UpdateExperience(ctx, id, character.BasicInfo.ExperiencePoints); err != nil {
				return nil, err
			}
			if character.CanLevelUp() {
				award.ReadyToLevel = append(award.ReadyToLevel, character.Name)
			}
		}
	}

	encounter.XPAward = &award
	if err := s.logExperience(ctx, encounter, award); err != nil {
		return nil, err
	}
	return &award, nil
}

// logExperience writes the payout into the campaign's memory, with who is now
// owed a level -- which is the part a table actually cares about.
func (s *Service) logExperience(ctx context.Context, encounter *models.CombatEncounter, award models.XPAward) error {
	// Standalone encounters have no session journal.
	if encounter.SessionID == "" {
		return nil
	}
	summary := award.Summary()
	if len(award.Defeated) > 0 {
		summary = fmt.Sprintf("%s for defeating %s", summary, strings.Join(award.Defeated, ", "))
	}

	event := &models.StoryEvent{
		CampaignID: encounter.CampaignID,
		SessionID:  encounter.SessionID,
		EventType:  "experience",
		Trigger:    models.EventTrigger{Type: "system", Intent: "experience"},
		Narrative:  models.NarrativeInfo{DMInterpretation: summary},
		Timestamp:  time.Now().UTC(),
	}
	return s.events.AppendEvent(ctx, event)
}

// EndEncounter closes a fight by hand and pays for it.
//
// A DM ends a fight the party did not finish with a blow: the goblins are
// talked down, or run, or the scene simply moves on. That is still defeating
// them, so it still pays -- once, which is what the encounter's own record of
// the award is for.
func (s *Service) EndEncounter(ctx context.Context, campaignID, encounterID, outcome string) (*AdvanceResult, error) {
	encounter, err := s.encounters.GetEncounterByEncounterID(ctx, campaignID, encounterID)
	if err != nil {
		return nil, err
	}
	if encounter == nil {
		return nil, models.NotFound("encounter")
	}

	tracker := combat.NewTracker(encounter)
	tracker.End(outcome)

	out := &AdvanceResult{Round: tracker.Round(), Outcome: outcome, Encounter: encounter}
	award, err := s.payExperience(ctx, campaignID, encounter, outcome)
	if err != nil {
		return nil, err
	}
	out.XP = award

	if err := s.encounters.SaveEncounterState(ctx, campaignID, encounter); err != nil {
		return nil, err
	}
	return out, nil
}
