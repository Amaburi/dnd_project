package turn

import (
	"strings"

	"github.com/dnd-campaign/manager/internal/domain/models"
	"github.com/dnd-campaign/manager/internal/domain/rules"
)

// engineVerdict is the engine's own sentence, stored beside the prose so a
// later reader can see what actually happened rather than only how it was told.
func engineVerdict(r *Result) string {
	verdict := ""
	switch {
	case r.Attack != nil:
		verdict = r.Attack.Summary()
	case r.Escape != nil:
		verdict = r.Escape.Summary()
	case r.ItemUse != nil:
		verdict = r.ItemUse.Summary()
	case r.Check != nil:
		verdict = r.Check.Summary()
	}
	if r.StoodUp {
		verdict = strings.TrimSuffix("gets up; "+verdict, "; ")
	}
	for _, e := range r.EffectsEnded {
		verdict = strings.TrimPrefix(verdict+"; "+e.Summary(), "; ")
	}
	return verdict
}

func checkDice(check rules.CheckResult) *models.DiceResults {
	return &models.DiceResults{
		RollType: string(check.Kind),
		Skill:    check.Skill,
		Ability:  check.Ability,
		Roll:     check.Roll,
		DC:       check.DC,
		Outcome:  string(check.Outcome),
	}
}

func attackDice(attack rules.AttackResult) *models.DiceResults {
	return &models.DiceResults{
		RollType: "attack",
		Roll:     attack.Roll,
		DC:       attack.TargetAC,
		Outcome:  string(attack.Outcome),
	}
}

func attackChanges(attack *rules.AttackResult, target *models.Monster) models.GameStateChanges {
	changes := models.GameStateChanges{
		CharactersInvolved: []string{attack.Attacker, attack.Target},
	}
	if attack.Damage != nil && attack.Damage.Dealt > 0 {
		changes.HPChanges = []models.HPChange{{
			CharacterID: target.MonsterID,
			Amount:      -attack.Damage.Dealt,
			NewHP:       target.HitPoints.Current,
		}}
	}
	return changes
}

// actionRefusal reports why the character may not do what they just tried,
// or "" if they may.
//
// The three capabilities are kept apart because 5e keeps them apart: an
// incapacitated character can still speak, a grappled one can still swing, and
// a saving throw is not an action at all -- an unconscious creature still makes
// them, and that is the whole of a dying character's turn.
func actionRefusal(actor *models.Character, action models.IntentAction) string {
	var (
		allowed bool
		reason  string
	)

	switch action {
	case models.IntentSavingThrow, models.IntentUnclear:
		return ""
	case models.IntentTalk:
		allowed, reason = actor.CanSpeak()
	case models.IntentMove:
		allowed, reason = actor.CanMove()
	default:
		allowed, reason = actor.CanAct()
	}

	if allowed {
		return ""
	}
	return reason
}

func castChanges(cast *rules.CastResult, targetID string) models.GameStateChanges {
	changes := models.GameStateChanges{
		CharactersInvolved: []string{cast.Caster, cast.Target},
	}
	if cast.Damage != nil && cast.Damage.Dealt > 0 {
		changes.HPChanges = []models.HPChange{{
			CharacterID: targetID,
			Amount:      -cast.Damage.Dealt,
			NewHP:       cast.TargetHP.Current,
		}}
	}
	if cast.Healing > 0 {
		changes.HPChanges = append(changes.HPChanges, models.HPChange{
			CharacterID: targetID,
			Amount:      cast.Healing,
			NewHP:       cast.TargetHP.Current,
		})
	}
	if cast.ConditionApplied {
		changes.ConditionsApplied = []models.Condition{cast.Condition}
	}
	return changes
}

func narrativeEventType(action models.IntentAction) string {
	switch action {
	case models.IntentTalk:
		return "dialogue"
	case models.IntentMove:
		return "exploration"
	default:
		return "narrative"
	}
}
