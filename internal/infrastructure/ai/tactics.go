package ai

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/dnd-campaign/manager/internal/domain/models"
)

// TacticsRequest asks what a monster does on its turn.
type TacticsRequest struct {
	Monster  *models.Monster
	Self     models.Combatant
	Enemies  []models.Combatant
	Allies   []models.Combatant
	Round    int
	Scene    string
	Recently string
}

// TacticalChoice is what the model proposes a monster does.
//
// Like a player's intent, this is a *proposal*. The engine still resolves it,
// so a model that picks an action the statblock does not have, or a target
// already dead, changes nothing about what actually happens.
type TacticalChoice struct {
	ActionName string `json:"action"`
	TargetName string `json:"target"`
	Rationale  string `json:"rationale"`

	// Retreat marks a creature that would rather leave than fight on, which a
	// wounded animal should be allowed to do.
	Retreat bool `json:"retreat"`

	// Escape spends the turn breaking free of a web or a grapple. It is only
	// honoured for a creature that something is actually holding.
	Escape bool `json:"escape"`
}

// TacticsResponse is a validated choice plus what it cost.
type TacticsResponse struct {
	Choice TacticalChoice

	// Action and Target are the resolved statblock entry and combatant, set
	// only when the choice survived validation.
	Action *models.MonsterAction
	Target *models.Combatant

	// Fallback is set when the model's choice was unusable and a sensible
	// default was substituted rather than the turn being skipped.
	Fallback     bool
	FallbackNote string

	TokensUsed     int
	Cost           float64
	ProcessingTime time.Duration
}

// ChooseTactics asks the model how a monster should spend its turn.
func (s *Service) ChooseTactics(ctx context.Context, req *TacticsRequest) (*TacticsResponse, error) {
	startTime := time.Now()

	if req.Monster == nil {
		return nil, models.Invalid("a statblock is required")
	}

	living := livingTargets(req.Enemies)
	if len(living) == 0 {
		return nil, models.Invalid("there is nothing left to act against")
	}

	actions := attackActions(req.Monster)
	if len(actions) == 0 {
		return nil, models.Invalid("%s has no actions to take", req.Monster.Name)
	}

	messages, err := s.promptBuilder.BuildPrompt("enemy_tactics", map[string]string{
		"monster_name": req.Monster.Name,
		"monster_type": orPlaceholder(req.Monster.Type, "creature"),
		"self_status":  combatantLine(req.Self),
		"traits":       traitNames(req.Monster),
		"actions":      actionMenu(actions),
		"escape":       escapeMenu(req.Self),
		"enemies":      combatantList(living),
		"allies":       combatantList(livingTargets(req.Allies)),
		"round":        fmt.Sprintf("%d", maxInt(req.Round, 1)),
		"scene":        orPlaceholder(req.Scene, "no additional context"),
		"recently":     orPlaceholder(req.Recently, "nothing of note"),
	})
	if err != nil {
		return nil, fmt.Errorf("failed to build prompt: %w", err)
	}

	// Tactics are a decision, not prose: low temperature and JSON, the same
	// treatment intent extraction gets.
	resp, err := s.client.ChatCompletion(ctx, &ChatRequest{
		Messages:       messages,
		Model:          s.config.Model,
		Temperature:    Float(GetTemperature("enemy_tactics")),
		MaxTokens:      300,
		ResponseFormat: decisionFormat(s.config, "tactics"),
	})
	if err != nil {
		return nil, fmt.Errorf("AI request failed: %w", err)
	}
	if len(resp.Choices) == 0 {
		return nil, fmt.Errorf("no response from AI")
	}

	choice, err := ParseTacticalChoice(resp.Choices[0].Message.Content)
	if err != nil {
		return nil, err
	}

	// An offer of escape nothing was holding the creature to is no choice at all.
	if choice.Escape && len(req.Self.Escapable()) == 0 {
		choice.Escape = false
	}

	out := &TacticsResponse{
		Choice:         choice,
		TokensUsed:     resp.Usage.TotalTokens,
		Cost:           s.calculateCost(resp.Usage),
		ProcessingTime: time.Since(startTime),
	}

	// A monster whose turn is skipped because the model named a nonexistent
	// action is worse than one that simply attacks: fall back rather than
	// stall the fight.
	action, ok := findAction(actions, choice.ActionName)
	if !ok {
		out.Fallback = true
		out.FallbackNote = fmt.Sprintf("%q is not an action %s has; using %s",
			choice.ActionName, req.Monster.Name, actions[0].Name)
		action = actions[0]
		out.Choice.ActionName = action.Name
	}
	out.Action = &action

	target, ok := findCombatant(living, choice.TargetName)
	if !ok {
		out.Fallback = true
		if out.FallbackNote == "" {
			out.FallbackNote = fmt.Sprintf("%q is not a living target; using %s",
				choice.TargetName, living[0].Name)
		}
		target = living[0]
		out.Choice.TargetName = target.Name
	}
	out.Target = &target

	return out, nil
}

// ParseTacticalChoice reads the JSON object a model returned.
func ParseTacticalChoice(content string) (TacticalChoice, error) {
	payload := extractJSONObject(content)
	if payload == "" {
		return TacticalChoice{}, models.Invalid("no JSON object found in the model's reply")
	}

	var choice TacticalChoice
	if err := json.Unmarshal([]byte(payload), &choice); err != nil {
		return TacticalChoice{}, models.Invalid("could not parse the model's reply as a tactical choice: %v", err)
	}

	choice.ActionName = strings.TrimSpace(choice.ActionName)
	choice.TargetName = strings.TrimSpace(choice.TargetName)
	return choice, nil
}

// attackActions returns the statblock entries a monster can actually attack
// with, skipping multiattack routines that only refer to others.
// attackActions is the menu the model chooses from.
//
// Multiattack is offered, and offered first. It used to be skipped outright, so
// every monster that should attack twice attacked once and fought at half
// strength. It is listed only when every part names a real attack, and first
// so the fallback for an unusable choice is the monster's best option rather
// than its weakest.
func attackActions(m *models.Monster) []models.MonsterAction {
	var multi, single []models.MonsterAction
	for _, a := range m.Actions {
		switch {
		case a.IsMultiattack():
			if multiattackIsResolvable(m, a) {
				multi = append(multi, a)
			}
		case a.AttackBonus != nil:
			single = append(single, a)
		}
	}
	return append(multi, single...)
}

// multiattackIsResolvable reports whether every part of a multiattack is an
// attack the engine can roll.
func multiattackIsResolvable(m *models.Monster, a models.MonsterAction) bool {
	for _, part := range a.Multiattack {
		named, ok := m.Action(part.ActionName)
		if !ok || named.AttackBonus == nil || part.Count < 1 {
			return false
		}
	}
	return len(a.Multiattack) > 0
}

func findAction(actions []models.MonsterAction, name string) (models.MonsterAction, bool) {
	for _, a := range actions {
		if strings.EqualFold(a.Name, name) {
			return a, true
		}
	}
	return models.MonsterAction{}, false
}

func livingTargets(combatants []models.Combatant) []models.Combatant {
	var out []models.Combatant
	for _, c := range combatants {
		if c.Status == models.CombatantDead || c.Status == models.CombatantFled {
			continue
		}
		out = append(out, c)
	}
	return out
}

func findCombatant(combatants []models.Combatant, name string) (models.Combatant, bool) {
	for _, c := range combatants {
		if strings.EqualFold(c.Name, name) {
			return c, true
		}
	}
	return models.Combatant{}, false
}

func combatantLine(c models.Combatant) string {
	line := fmt.Sprintf("%s, %d/%d hit points, AC %d, status %s",
		c.Name, c.HitPoints.Current, c.HitPoints.Maximum, c.ArmorClass, c.Status)
	// A prone fighter is easier to reach and a restrained one easier to hit;
	// a tactician who cannot see conditions cannot use them.
	if len(c.Conditions) > 0 {
		names := make([]string, len(c.Conditions))
		for i, cond := range c.Conditions {
			names[i] = string(cond)
		}
		line += ", " + strings.Join(names, ", ")
	}
	return line
}

// escapeMenu lists what the creature could spend its turn breaking free of.
func escapeMenu(self models.Combatant) string {
	held := self.Escapable()
	if len(held) == 0 {
		return "(nothing is holding you)"
	}
	lines := make([]string, 0, len(held))
	for _, e := range held {
		switch {
		case e.EscapeAbility != "":
			lines = append(lines, fmt.Sprintf("- %s by %s: a %s check against DC %d", e.Condition, e.Source, e.EscapeAbility, e.DC))
		case e.DC > 0:
			lines = append(lines, fmt.Sprintf("- %s: an Athletics or Acrobatics check against DC %d", e.Condition, e.DC))
		default:
			lines = append(lines, fmt.Sprintf("- %s: a contest against the grappler's Athletics", e.Condition))
		}
	}
	return strings.Join(lines, "\n")
}

func combatantList(combatants []models.Combatant) string {
	if len(combatants) == 0 {
		return "(none)"
	}
	lines := make([]string, 0, len(combatants))
	for _, c := range combatants {
		lines = append(lines, "- "+combatantLine(c))
	}
	return strings.Join(lines, "\n")
}

func actionMenu(actions []models.MonsterAction) string {
	lines := make([]string, 0, len(actions))
	for _, a := range actions {
		if a.IsMultiattack() {
			parts := make([]string, 0, len(a.Multiattack))
			for _, part := range a.Multiattack {
				if part.Count > 1 {
					parts = append(parts, fmt.Sprintf("%s x%d", part.ActionName, part.Count))
				} else {
					parts = append(parts, part.ActionName)
				}
			}
			lines = append(lines, fmt.Sprintf("- %s: makes %s in one turn (usually the best choice)",
				a.Name, strings.Join(parts, ", ")))
			continue
		}
		bonus := 0
		if a.AttackBonus != nil {
			bonus = *a.AttackBonus
		}
		reach := a.ReachFeet
		if a.RangeNormal > 0 {
			reach = a.RangeNormal
		}
		lines = append(lines, fmt.Sprintf("- %s: %+d to hit, %s %s, reach/range %d ft.",
			a.Name, bonus, a.DamageDice, a.DamageType, reach))
	}
	return strings.Join(lines, "\n")
}

func traitNames(m *models.Monster) string {
	if len(m.Traits) == 0 {
		return "(none)"
	}
	names := make([]string, 0, len(m.Traits))
	for _, t := range m.Traits {
		names = append(names, t.Name)
	}
	return strings.Join(names, ", ")
}
