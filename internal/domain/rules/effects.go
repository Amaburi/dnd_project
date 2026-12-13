package rules

import (
	"fmt"
	"strings"

	"github.com/dnd-campaign/manager/internal/domain/models"
)

// How conditions end, resolved.
//
// models.ConditionEffect records how each condition ends; this file rolls the
// dice that end them: a repeated save at the end of a turn, a check to break
// free, a rider's save when a bite lands.

// combatantSave rolls a combatant's saving throw.
//
// A helpless creature fails Strength and Dexterity saves without rolling, and
// the roll is skipped rather than made and discarded: discarding it would
// consume a die from a scripted sequence and make an outcome look decided by
// the dice when it was not. Otherwise the creature's own state is folded in
// alongside whatever the situation adds.
func (e *Engine) combatantSave(target *models.Combatant, ability models.Ability, modifier, dc int, situational models.RollMode) CheckResult {
	save := CheckResult{
		Kind: KindSavingThrow, Actor: target.Name, Ability: ability,
		Modifier: modifier, DC: dc,
	}
	if target.AutoFailsSave(ability) {
		save.Outcome, save.AutomaticFailure = models.OutcomeFailure, true
		return save
	}
	roll := e.roller.D20(modifier, target.SaveMode(ability).Combine(situational))
	save.Roll = roll
	save.Outcome = models.ResolveCheck(roll, dc)
	save.Margin = roll.Total - dc
	return save
}

// resistLegendary turns a failed save into a success when the creature has a
// use left and the save is worth one.
func resistLegendary(target *models.Combatant, save *CheckResult, worthIt bool) {
	if save.Succeeded() || !worthIt || target.LegendaryResistanceRemaining < 1 {
		return
	}
	if target.UseLegendaryResistance() {
		save.Outcome = models.OutcomeSuccess
		save.LegendaryResistance = true
	}
}

// saveClause describes a saving throw in a sentence about someone else's
// action.
func saveClause(target string, save CheckResult) string {
	switch {
	case save.LegendaryResistance:
		return fmt.Sprintf("%s fails the DC %d %s save but uses legendary resistance to succeed instead",
			target, save.DC, save.Ability)
	case save.AutomaticFailure:
		return fmt.Sprintf("%s cannot resist and automatically fails the DC %d %s save",
			target, save.DC, save.Ability)
	case save.Succeeded():
		return fmt.Sprintf("%s succeeds on a DC %d %s save", target, save.DC, save.Ability)
	default:
		return fmt.Sprintf("%s fails a DC %d %s save", target, save.DC, save.Ability)
	}
}

// CastRefusal reports why a spell cannot be aimed at this target in these
// circumstances, before anything is spent or rolled.
//
// The casting methods ask it first. It is exported so a caller can ask too: a
// turn has to end the caster's previous concentration spell before the new one
// lands, and must not end it for a cast that was never going to happen.
func CastRefusal(def models.SpellDefinition, target *models.Combatant, opts CastOptions) error {
	if target == nil {
		return models.Invalid("%s needs a target", def.Name)
	}
	// Total cover stops a spell that picks its target; one that fills an area
	// reaches around the obstacle.
	if opts.Cover.BlocksTargeting() && !(def.Resolution == models.SpellResolutionSave && def.Area) {
		return models.Invalid("%s is behind total cover and cannot be targeted", target.Name)
	}
	// An unknown creature type is not refused: an encounter saved before
	// types were recorded has none, and refusing every spell in it would be
	// worse than trusting the table.
	if def.HumanoidOnly && target.CreatureType != "" && !strings.EqualFold(target.CreatureType, models.CreatureHumanoid) {
		return models.Invalid("%s affects only humanoids, and %s is a %s", def.Name, target.Name, target.CreatureType)
	}
	for _, excluded := range def.ExcludesTypes {
		if target.CreatureType != "" && strings.EqualFold(target.CreatureType, excluded) {
			return models.Invalid("%s has no effect on %s", def.Name, excluded)
		}
	}
	if def.Effect.HitSaveAbility != "" && opts.TargetSave == nil {
		return models.Invalid("%s calls for %s's %s saving throw on a hit, and none was given",
			def.Name, target.Name, def.Effect.HitSaveAbility)
	}
	return nil
}

// imposeSpell puts a landed spell's effects on its target.
//
// The first effect is the spell's own condition and the rest ride on it --
// Hypnotic Pattern incapacitates "while charmed by this spell" -- so a creature
// immune to the first is untouched by the others. A corpse is not charmed.
func imposeSpell(def models.SpellDefinition, target *models.Combatant, dc int, opts CastOptions, result *CastResult) {
	if def.Condition == "" || target.Status == models.CombatantDead {
		return
	}
	for i, effect := range def.EffectsOn(opts.CasterID, dc, opts.Now) {
		if !target.AddEffect(effect) {
			if i == 0 {
				return
			}
			continue
		}
		result.Effects = append(result.Effects, effect)
	}
	result.ConditionApplied = len(result.Effects) > 0
}

// --- getting free ----------------------------------------------------------------

// Escapee is what a creature brings to getting free.
type Escapee struct {
	// Ability is the creature's modifier for a raw ability check, which is
	// what breaking a web takes.
	Ability func(models.Ability) int

	// Athletics and Acrobatics are its modifiers for escaping a grapple, and
	// it uses whichever is better.
	Athletics  int
	Acrobatics int

	// Mode is the creature's own state on a check: exhaustion, poison, fear.
	Mode models.RollMode
}

// Holder is the grappler an escape is contested against.
type Holder struct {
	Name      string
	Athletics int
	Mode      models.RollMode
}

// CharacterEscapee reads a character sheet for an escape.
func CharacterEscapee(c *models.Character) Escapee {
	return Escapee{
		Ability:    c.AbilityModifier,
		Athletics:  c.SkillModifier(models.SkillAthletics),
		Acrobatics: c.SkillModifier(models.SkillAcrobatics),
		Mode:       c.AbilityCheckRollMode(),
	}
}

// MonsterEscapee reads a statblock, and the combatant's state, for an escape.
func MonsterEscapee(m *models.Monster, self *models.Combatant) Escapee {
	return Escapee{
		Ability:    m.AbilityScores.Modifier,
		Athletics:  m.CheckModifier(models.SkillAthletics),
		Acrobatics: m.CheckModifier(models.SkillAcrobatics),
		Mode:       self.CheckMode(),
	}
}

// CharacterHolder reads a grappling character's Athletics.
func CharacterHolder(c *models.Character) Holder {
	return Holder{Name: c.Name, Athletics: c.SkillModifier(models.SkillAthletics), Mode: c.SkillRollMode(models.SkillAthletics)}
}

// MonsterHolder reads a grappling monster's Athletics.
func MonsterHolder(m *models.Monster, self *models.Combatant) Holder {
	return Holder{Name: self.Name, Athletics: m.CheckModifier(models.SkillAthletics), Mode: self.CheckMode()}
}

// EscapeResult is a creature's attempt to get free of something holding it.
type EscapeResult struct {
	Creature  string           `json:"creature"`
	Source    string           `json:"source"`
	Condition models.Condition `json:"condition"`

	Check CheckResult `json:"check"`
	// Opposed is the grappler's Athletics, when getting free is a contest.
	Opposed *CheckResult `json:"opposed,omitempty"`

	Succeeded bool                     `json:"succeeded"`
	Ended     []models.ConditionEffect `json:"ended,omitempty"`
}

// Summary is the sentence the narration must not contradict.
func (r EscapeResult) Summary() string {
	if r.Opposed != nil {
		if r.Succeeded {
			return fmt.Sprintf("%s breaks free of %s's grapple (%d against %d)",
				r.Creature, r.Opposed.Actor, r.Check.Roll.Total, r.Opposed.Roll.Total)
		}
		return fmt.Sprintf("%s fails to break %s's grapple (%d against %d) and is still grappled",
			r.Creature, r.Opposed.Actor, r.Check.Roll.Total, r.Opposed.Roll.Total)
	}
	held := describeHold(r.Condition, r.Source)
	if r.Succeeded {
		return fmt.Sprintf("%s breaks free and is no longer %s (%s)", r.Creature, held, r.Check.Summary())
	}
	return fmt.Sprintf("%s struggles and is still %s (%s)", r.Creature, held, r.Check.Summary())
}

// Facts is the complete set of values a narration prompt may reference.
func (r EscapeResult) Facts() map[string]string {
	facts := r.Check.Facts()
	facts["fact_summary"] = r.Summary()
	return facts
}

func describeHold(condition models.Condition, source string) string {
	if source == "" || source == models.GrappleSource {
		return string(condition)
	}
	return fmt.Sprintf("%s by %s", condition, source)
}

// Escape spends nothing and rolls a creature's attempt to get free.
//
// Web and Entangle are a raw ability check against the caster's DC. A grapple
// is Athletics or Acrobatics, the creature's choice: against the escape DC a
// monster prints, or contested by the grappler's Athletics when there is none
// -- where a tie leaves things as they were, which is still grappled.
//
// Spending the action is the caller's, as it is for an attack.
func (e *Engine) Escape(creature *models.Combatant, effect models.ConditionEffect, who Escapee, holder *Holder) (EscapeResult, error) {
	if ok, reason := creature.CanAct(); !ok {
		return EscapeResult{}, models.Invalid("%s", reason)
	}
	if !creature.HasEffect(effect) {
		return EscapeResult{}, models.Invalid("%s is not %s", creature.Name, describeHold(effect.Condition, effect.Source))
	}

	result := EscapeResult{Creature: creature.Name, Source: effect.Source, Condition: effect.Condition}

	switch {
	case effect.EscapeAbility != "":
		// Where a spell allows two abilities, the creature uses the better --
		// which is what a player does and what a DM lets a monster do.
		ability, modifier := effect.EscapeAbility, 0
		if who.Ability != nil {
			modifier = who.Ability(effect.EscapeAbility)
			if effect.EscapeAbilityAlt != "" {
				if alt := who.Ability(effect.EscapeAbilityAlt); alt > modifier {
					ability, modifier = effect.EscapeAbilityAlt, alt
				}
			}
		}
		roll := e.roller.D20(modifier, who.Mode)
		result.Check = CheckResult{
			Kind: KindAbilityCheck, Actor: creature.Name, Ability: ability,
			Modifier: modifier, Roll: roll, DC: effect.DC,
			Outcome: models.ResolveCheck(roll, effect.DC), Margin: roll.Total - effect.DC,
		}
		result.Succeeded = result.Check.Succeeded()

	case effect.EscapeGrapple:
		skill, modifier, ability := models.SkillAthletics, who.Athletics, models.AbilityStrength
		if who.Acrobatics > who.Athletics {
			skill, modifier, ability = models.SkillAcrobatics, who.Acrobatics, models.AbilityDexterity
		}
		if effect.DC <= 0 && holder == nil {
			return EscapeResult{}, models.Invalid("escaping this grapple is a contest, and there is no grappler to contest it")
		}

		roll := e.roller.D20(modifier, who.Mode)
		check := CheckResult{
			Kind: KindSkillCheck, Actor: creature.Name, Ability: ability, Skill: skill,
			Modifier: modifier, Roll: roll,
		}
		if effect.DC > 0 {
			check.DC = effect.DC
			check.Outcome = models.ResolveCheck(roll, effect.DC)
			check.Margin = roll.Total - effect.DC
			result.Succeeded = check.Succeeded()
		} else {
			held := e.roller.D20(holder.Athletics, holder.Mode)
			result.Succeeded = roll.Total > held.Total
			check.DC, check.Margin = held.Total, roll.Total-held.Total
			check.Outcome = outcomeOf(result.Succeeded)
			result.Opposed = &CheckResult{
				Kind: KindSkillCheck, Actor: holder.Name, Ability: models.AbilityStrength, Skill: models.SkillAthletics,
				Modifier: holder.Athletics, Roll: held, DC: roll.Total,
				Outcome: outcomeOf(!result.Succeeded), Margin: held.Total - roll.Total,
			}
		}
		result.Check = check

	default:
		return EscapeResult{}, models.Invalid("being %s cannot be escaped with an action; it ends another way",
			describeHold(effect.Condition, effect.Source))
	}

	if result.Succeeded {
		result.Ended = creature.EndEffectsFrom(effect.Source, effect.SourceID)
	}
	return result, nil
}

func outcomeOf(succeeded bool) models.CheckOutcome {
	if succeeded {
		return models.OutcomeSuccess
	}
	return models.OutcomeFailure
}

// --- the end of a turn -------------------------------------------------------------

// EffectSave is a repeated saving throw against something holding a creature.
type EffectSave struct {
	CombatantID string           `json:"combatant_id"`
	Source      string           `json:"source"`
	Condition   models.Condition `json:"condition"`
	Check       CheckResult      `json:"check"`
	Ended       bool             `json:"ended"`
}

// EndOfTurn is everything tried, and everything that ended, as a turn closed.
type EndOfTurn struct {
	Saves []EffectSave         `json:"saves,omitempty"`
	Ended []models.EndedEffect `json:"ended,omitempty"`
}

// IsEmpty reports a turn end that changed nothing and rolled nothing.
func (r EndOfTurn) IsEmpty() bool { return len(r.Saves) == 0 && len(r.Ended) == 0 }

// Summary is the engine's account of the turn's end, for the log.
func (r EndOfTurn) Summary() string {
	var parts []string
	for _, s := range r.Saves {
		parts = append(parts, fmt.Sprintf("%s against %s", s.Check.Summary(), s.Source))
	}
	for _, e := range r.Ended {
		parts = append(parts, e.Summary())
	}
	return strings.Join(parts, "; ")
}

// SaveModifierFunc finds a combatant's saving throw modifier from its source
// document. ok is false when there is no source to ask, and then no save is
// rolled rather than one against a modifier of 0.
type SaveModifierFunc func(c *models.Combatant, ability models.Ability) (modifier int, ok bool)

// EndTurnEffects resolves what happens as current's turn ends.
//
// The creature saves again against every effect that allows it -- once per
// source, since a spell that imposes two conditions ends as a whole -- and
// anything imposed "until the end of its next turn" by anyone runs out.
//
// fled reports a turn spent fleeing, which is when Fear allows its save.
func (e *Engine) EndTurnEffects(enc *models.CombatEncounter, current *models.Combatant, fled bool, modifier SaveModifierFunc) EndOfTurn {
	var out EndOfTurn

	if current.Status != models.CombatantDead {
		tried := map[string]bool{}
		for _, effect := range append([]models.ConditionEffect(nil), current.Effects...) {
			if !effect.RepeatSave && !(effect.RepeatSaveWhenFleeing && fled) {
				continue
			}
			key := strings.ToLower(effect.Source) + "\x00" + effect.SourceID
			if tried[key] || !current.HasEffect(effect) {
				continue
			}
			tried[key] = true

			bonus, ok := modifier(current, effect.SaveAbility)
			if !ok {
				continue
			}
			check := e.combatantSave(current, effect.SaveAbility, bonus, effect.DC, models.RollNormal)
			// A repeated save is against a condition, which is what legendary
			// resistance is kept for.
			resistLegendary(current, &check, true)

			save := EffectSave{
				CombatantID: current.CombatantID, Source: effect.Source,
				Condition: effect.Condition, Check: check,
			}
			if check.Succeeded() {
				save.Ended = true
				reason := fmt.Sprintf("%s succeeded on its %s save", current.Name, effect.SaveAbility)
				for _, ended := range current.EndEffectsFrom(effect.Source, effect.SourceID) {
					out.Ended = append(out.Ended, models.EndedEffect{
						CombatantID: current.CombatantID, Combatant: current.Name, Effect: ended, Reason: reason,
					})
				}
			}
			out.Saves = append(out.Saves, save)
		}
	}

	out.Ended = append(out.Ended, enc.ExpireAtTurnEnd(current.CombatantID, enc.CombatState.Stamp())...)
	return out
}

// --- riders --------------------------------------------------------------------------

// MonsterAttackOptions are the circumstances of a monster's attack.
type MonsterAttackOptions struct {
	Situational models.RollMode

	// TargetSave gives the target's saving throw modifier, for an attack whose
	// hit calls for one. An attack that needs it and has none is refused
	// before anything is rolled.
	TargetSave func(models.Ability) int

	// Now stamps an effect the attack imposes.
	Now models.TurnStamp
}

// RiderResult is what an attack imposed beyond its damage.
type RiderResult struct {
	Condition models.Condition `json:"condition"`

	// Save is the target's saving throw, for a rider it resists. EscapeDC is
	// set instead for a grapple, which is not resisted but escaped.
	Save     *CheckResult `json:"save,omitempty"`
	EscapeDC int          `json:"escape_dc,omitempty"`

	Applied bool `json:"applied"`

	// Reason explains a rider that did nothing without a save deciding it.
	Reason string `json:"reason,omitempty"`
}

// sentence describes the rider as part of the attack's summary.
func (r RiderResult) sentence(target string) string {
	condition := string(r.Condition)
	if r.Condition == models.ConditionProne {
		condition = "knocked prone"
	}
	switch {
	case r.Reason != "":
		return fmt.Sprintf("%s is not %s: %s", target, condition, r.Reason)
	case r.EscapeDC > 0:
		return fmt.Sprintf("%s is grappled (escape DC %d)", target, r.EscapeDC)
	case r.Save == nil:
		return fmt.Sprintf("%s is %s", target, condition)
	case r.Applied:
		return fmt.Sprintf("%s and is %s", saveClause(target, *r.Save), condition)
	default:
		return fmt.Sprintf("%s and is not %s", saveClause(target, *r.Save), condition)
	}
}

// monsterRider resolves what a landed attack imposes beyond its damage.
func (e *Engine) monsterRider(
	attacker *models.Combatant,
	action models.MonsterAction,
	target *models.Combatant,
	opts MonsterAttackOptions,
) *RiderResult {
	switch {
	case action.GrappleEscapeDC > 0:
		rider := &RiderResult{Condition: models.ConditionGrappled, EscapeDC: action.GrappleEscapeDC}
		rider.Applied = target.AddEffect(models.ConditionEffect{
			Condition: models.ConditionGrappled, Source: models.GrappleSource, SourceID: attacker.CombatantID,
			DC: action.GrappleEscapeDC, EscapeGrapple: true, AppliedAt: opts.Now,
		})
		if !rider.Applied {
			rider.EscapeDC, rider.Reason = 0, "it cannot be grappled"
		}
		return rider

	case action.SaveCondition != "":
		rider := &RiderResult{Condition: action.SaveCondition}
		if target.ImmuneToCondition(action.SaveCondition) {
			rider.Reason = "it is immune"
			return rider
		}
		// A creature already on the ground cannot be knocked down again; a
		// condition that lasts has its own save to escape, so only those
		// are worth a second one.
		if !action.SaveRepeats && target.HasCondition(action.SaveCondition) {
			rider.Reason = "it already is"
			return rider
		}

		save := e.combatantSave(target, action.SaveAbility, opts.TargetSave(action.SaveAbility), action.SaveDC, models.RollNormal)
		resistLegendary(target, &save, true)
		rider.Save = &save
		if save.Succeeded() {
			return rider
		}

		if action.SaveRepeats {
			rider.Applied = target.AddEffect(models.ConditionEffect{
				Condition: action.SaveCondition, Source: action.Name, SourceID: attacker.CombatantID,
				DC: action.SaveDC, SaveAbility: action.SaveAbility, RepeatSave: true, AppliedAt: opts.Now,
			})
		} else {
			rider.Applied = target.AddCondition(action.SaveCondition)
		}
		return rider
	}
	return nil
}
