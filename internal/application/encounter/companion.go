package encounter

import (
	"context"
	"fmt"
	"os"
	"sort"
	"time"

	"github.com/dnd-campaign/manager/internal/cast"
	"github.com/dnd-campaign/manager/internal/domain/combat"
	"github.com/dnd-campaign/manager/internal/domain/models"
	"github.com/dnd-campaign/manager/internal/domain/rules"
	"github.com/dnd-campaign/manager/internal/infrastructure/ai"
)

type option struct {
	move   string
	score  int
	target *models.Combatant
}

// Utility scores are local. Only close target choices can reach the advisor.
// The provider never supplies a roll, a stat, an inventory change or a new target.
func choices(actor *models.Combatant, e *models.CombatEncounter) []option {
	k := actor.Kit
	danger := 100 - 100*actor.HitPoints.Current/max(1, actor.HitPoints.Maximum)
	guard := danger
	if k.Order == "jaga" {
		guard += 85
	}
	if k.Skill == "Tangkis" {
		guard += 12
	}
	if k.Order == "habisi" {
		guard -= 40
	}
	options := []option{{"jaga", guard, actor}}
	for i := range e.Combatants {
		t := &e.Combatants[i]
		if t.IsOut() || t.HitPoints.Current <= 0 {
			continue
		}
		missing := 100 - 100*t.HitPoints.Current/max(1, t.HitPoints.Maximum)
		if t.Side() == models.SideParty {
			if k.Pack["Perban"] <= 0 || missing < 30 || t.SourceType != models.SourceCompanion && t.SourceType != models.SourceCharacter {
				continue
			}
			score := missing
			if k.Skill == "Rawat" {
				score += 55
			}
			if k.Order == "habisi" {
				score -= 30
			}
			if t == actor {
				score += 10
			}
			options = append(options, option{"rawat", score, t})
			continue
		}
		if t.SourceType != models.SourceMonster {
			continue
		}
		score := 56 + missing/3 + max(0, 18-t.ArmorClass)
		if k.Order == "habisi" {
			score += 35
		}
		if cast.Outlook(actor.Name) == "nekat" {
			score += 10
		}
		if k.Skill == "Bidik" {
			score += 5
		}
		options = append(options, option{"serang", score, t})
	}
	sort.SliceStable(options, func(i, j int) bool { return options[i].score > options[j].score })
	return options
}

func (s *Service) advise(ctx context.Context, actor *models.Combatant, options []option, action models.MonsterAction, round int, out *Result) option {
	best := options[0]
	if os.Getenv("ASH_COMPANION_AI") != "1" || s.narrator == nil || best.move != "serang" {
		return best
	}
	var candidates []models.Combatant
	for _, o := range options {
		if o.move == best.move && o.score >= best.score-5 {
			candidates = append(candidates, *o.target)
		}
	}
	if len(candidates) < 2 {
		return best
	}
	timed, cancel := context.WithTimeout(ctx, 6*time.Second)
	defer cancel()
	req := &ai.TacticsRequest{Self: *actor, Monster: &models.Monster{Name: actor.Name, Type: "companion", Actions: []models.MonsterAction{action}}, Round: round, Scene: "Party member. Personality: " + cast.Outlook(actor.Name) + ". Order: " + actor.Kit.Order + ". Pick one listed hostile.", Enemies: candidates}
	response, err := s.narrator.ChooseTactics(timed, req)
	if response != nil {
		out.TokensUsed = response.TokensUsed
		out.Cost = response.Cost
	}
	if err == nil && response != nil && !response.Fallback && response.Target != nil && response.Action != nil && response.Action.Name == action.Name {
		for _, o := range options {
			if o.move == best.move && o.score >= best.score-5 && o.target.CombatantID == response.Target.CombatantID {
				out.Rationale = "AI + utility"
				return o
			}
		}
	}
	out.Fallback = true
	out.FallbackNote = "Local targeting retained"
	return best
}

func (s *Service) companion(ctx context.Context, id string, tr *combat.Tracker, actor *models.Combatant, out *Result, start time.Time) (*Result, error) {
	if actor.Kit == nil {
		return nil, models.Invalid("missing companion kit")
	}
	e := tr.Encounter()
	action := cast.Weapon(actor.Name, actor.Kit)
	out.Rationale = "Utility"
	choice := s.advise(ctx, actor, choices(actor, e), action, tr.Round(), out)
	t := choice.target
	out.Target = t.Name
	out.Action = choice.move
	switch choice.move {
	case "jaga":
		actor.Dodging = true
		out.Narration = actor.Name + " berjaga dan menghindari serangan."
	case "rawat":
		before := t.HitPoints.Current
		amount := 5
		if actor.Kit.Skill == "Rawat" {
			amount = 8
		}
		if actor.Kit.Offhand == "Mortar" {
			amount += 2
		}
		if actor.Kit.Charm == "Mutiara" {
			amount++
		}
		t.Heal(amount)
		actor.Kit.Pack["Perban"]--
		if t.SourceType == models.SourceCharacter {
			e.CompanionTarget = t
		}
		out.Narration = fmt.Sprintf("%s merawat %s (+%d HP).", actor.Name, t.Name, t.HitPoints.Current-before)
	case "serang":
		if actor.Kit.Order == "habisi" && t.HitPoints.Current*2 <= t.HitPoints.Maximum {
			*action.AttackBonus += 3
		}
		attack, err := s.engine.MonsterAttackWith(actor, action, t, rules.MonsterAttackOptions{Now: e.CombatState.Stamp()})
		if err != nil {
			return nil, err
		}
		out.Attack = &attack
		out.Attacks = []rules.AttackResult{attack}
		out.Narration = attack.Summary()
		if attack.Damage != nil && attack.Damage.Dealt > 0 {
			tr.RecordDamage(actor.Name, t.Name, attack.Damage.Dealt, action.DamageType)
			e.CompanionTarget = t
		}
	}
	tr.RecordNarration(out.Narration)
	out.SkipReason = out.Narration
	if err := s.finish(ctx, id, tr, out, start); err != nil {
		return nil, err
	}
	return out, nil
}
