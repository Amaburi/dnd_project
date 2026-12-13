package models

import (
	"fmt"
	"strings"
)

// How conditions end.
//
// A condition on its own is a flag: it says a creature is paralysed and nothing
// about why, or what would free it. That was enough to resolve a turn and not
// enough to run a fight, because every spell that imposes a condition ends it
// differently -- Hold Person on a repeated save, Web on a Strength check the
// victim spends its action on, Hypnotic Pattern the moment the creature is hurt,
// Ray of Sickness at the end of the caster's next turn -- and a flag that could
// only be lifted by concentration breaking left every one of them wrong.
//
// Conditions stays the flat truth every check reads. Effects are the reasons
// behind it: a condition is removed when the last effect imposing it ends, so a
// creature held by two casters stays held when one of them loses the spell.

// GrappleSource is the source an effect imposed by a grapple carries.
const GrappleSource = "grapple"

// CreatureHumanoid is the creature type Hold Person and Charm Person require.
// Every playable race is humanoid.
const CreatureHumanoid = "humanoid"

// ConditionEffect is one reason a combatant has a condition, and the ways it
// can end.
type ConditionEffect struct {
	Condition Condition `json:"condition" bson:"condition"`

	// Source is what imposed it -- a spell's name, GrappleSource, a monster's
	// action. SourceID is the combatant who did: the caster, the grappler.
	Source   string `json:"source" bson:"source"`
	SourceID string `json:"source_id,omitempty" bson:"source_id,omitempty"`

	// DC is what a repeated save or an escape check is made against.
	DC int `json:"dc,omitempty" bson:"dc,omitempty"`

	// SaveAbility is the save a repeat is made with.
	SaveAbility Ability `json:"save_ability,omitempty" bson:"save_ability,omitempty"`

	// RepeatSave is Hold Person's clause: another save at the end of each of
	// the affected creature's turns, ending the effect on a success.
	RepeatSave bool `json:"repeat_save,omitempty" bson:"repeat_save,omitempty"`

	// RepeatSaveWhenFleeing is Fear's: the save comes only at the end of a turn
	// the creature spent fleeing, which is what breaking line of sight means
	// when nothing records where anyone stands.
	RepeatSaveWhenFleeing bool `json:"repeat_save_when_fleeing,omitempty" bson:"repeat_save_when_fleeing,omitempty"`

	// EscapeAbility is Web's and Entangle's: the creature can use its action
	// to make a check with this ability against DC, and succeeding frees it.
	// EscapeAbilityAlt is the other ability a spell allows -- black tentacles
	// are torn off with Strength or squirmed out of with Dexterity -- and the
	// creature uses whichever serves it better.
	EscapeAbility    Ability `json:"escape_ability,omitempty" bson:"escape_ability,omitempty"`
	EscapeAbilityAlt Ability `json:"escape_ability_alt,omitempty" bson:"escape_ability_alt,omitempty"`

	// EscapeGrapple is a grapple's: escaping is an action and an Athletics or
	// Acrobatics check, the creature's choice -- against DC when the grappler
	// printed an escape DC, as a monster does, and contested by the grappler's
	// Athletics when it did not, as a character does.
	EscapeGrapple bool `json:"escape_grapple,omitempty" bson:"escape_grapple,omitempty"`

	// EndsOnDamage ends the effect when the creature takes any damage.
	EndsOnDamage bool `json:"ends_on_damage,omitempty" bson:"ends_on_damage,omitempty"`

	// EndsAtSourceTurnEnd ends the effect when its source's next turn ends --
	// not the turn it was imposed on, which is still going. EndsAtSourceTurnStart
	// is the shorter clause: Sunbeam blinds "until your next turn", which is a
	// whole turn less than "until the end of your next turn".
	EndsAtSourceTurnEnd   bool `json:"ends_at_source_turn_end,omitempty" bson:"ends_at_source_turn_end,omitempty"`
	EndsAtSourceTurnStart bool `json:"ends_at_source_turn_start,omitempty" bson:"ends_at_source_turn_start,omitempty"`

	// SpeedZero holds the creature in place without a condition that says so.
	SpeedZero bool `json:"speed_zero,omitempty" bson:"speed_zero,omitempty"`

	// CompelsFlight is Fear's other half: the creature must Dash away from its
	// source on each of its turns.
	CompelsFlight bool `json:"compels_flight,omitempty" bson:"compels_flight,omitempty"`

	// Concentration marks an effect that lasts only while its caster holds the
	// spell.
	Concentration bool `json:"concentration,omitempty" bson:"concentration,omitempty"`

	AppliedAt TurnStamp `json:"applied_at" bson:"applied_at"`
}

// fromSameSource reports whether two effects came from the same thing, which is
// what "the spell ends on this creature" ends together.
func (e ConditionEffect) fromSameSource(other ConditionEffect) bool {
	return strings.EqualFold(e.Source, other.Source) && e.SourceID == other.SourceID
}

// EndedEffect is an effect that has ended, and why.
type EndedEffect struct {
	CombatantID string          `json:"combatant_id"`
	Combatant   string          `json:"combatant"`
	Effect      ConditionEffect `json:"effect"`
	Reason      string          `json:"reason"`
}

// Summary is the sentence a narration must not contradict.
func (e EndedEffect) Summary() string {
	return fmt.Sprintf("%s is no longer %s (%s): %s", e.Combatant, e.Effect.Condition, e.Effect.Source, e.Reason)
}

// AddEffect imposes an effect and its condition, unless the combatant is
// immune to the condition. It reports whether the effect took.
//
// The same source imposing the same condition again refreshes the effect
// rather than stacking a copy, which would otherwise need ending twice.
func (c *Combatant) AddEffect(effect ConditionEffect) bool {
	if !effect.Condition.Valid() || c.ImmuneToCondition(effect.Condition) {
		return false
	}
	c.AddCondition(effect.Condition)
	for i, have := range c.Effects {
		if have.Condition == effect.Condition && have.fromSameSource(effect) {
			c.Effects[i] = effect
			return true
		}
	}
	c.Effects = append(c.Effects, effect)
	return true
}

// HasEffect reports whether this exact effect -- condition, source and source
// -- is on the combatant.
func (c *Combatant) HasEffect(effect ConditionEffect) bool {
	for _, have := range c.Effects {
		if have.Condition == effect.Condition && have.fromSameSource(effect) {
			return true
		}
	}
	return false
}

// EffectsFrom returns the effects one source imposed on this combatant.
func (c *Combatant) EffectsFrom(source, sourceID string) []ConditionEffect {
	probe := ConditionEffect{Source: source, SourceID: sourceID}
	var out []ConditionEffect
	for _, e := range c.Effects {
		if e.fromSameSource(probe) {
			out = append(out, e)
		}
	}
	return out
}

// EndEffectsFrom ends everything one source imposed on this combatant and
// returns what ended.
func (c *Combatant) EndEffectsFrom(source, sourceID string) []ConditionEffect {
	probe := ConditionEffect{Source: source, SourceID: sourceID}
	return c.endWhere(func(e ConditionEffect) bool { return e.fromSameSource(probe) })
}

// ImposedByEffect reports whether any effect still imposes a condition.
func (c *Combatant) ImposedByEffect(cond Condition) bool {
	for _, e := range c.Effects {
		if e.Condition == cond {
			return true
		}
	}
	return false
}

// endWhere ends every matching effect, then removes each ended condition that
// no remaining effect still imposes.
func (c *Combatant) endWhere(match func(ConditionEffect) bool) []ConditionEffect {
	var ended, kept []ConditionEffect
	for _, e := range c.Effects {
		if match(e) {
			ended = append(ended, e)
		} else {
			kept = append(kept, e)
		}
	}
	if len(ended) == 0 {
		return nil
	}
	c.Effects = kept
	for _, e := range ended {
		if !c.ImposedByEffect(e.Condition) {
			c.removeCondition(e.Condition)
		}
	}
	return ended
}

// endSources ends every effect from the same sources as the matching ones.
//
// A spell ends on a creature as a whole: Hypnotic Pattern's charm and its
// incapacitation go together, whichever of them the triggering rule was
// written against.
func (c *Combatant) endSources(match func(ConditionEffect) bool) []ConditionEffect {
	var sources []ConditionEffect
	for _, e := range c.Effects {
		if match(e) {
			sources = append(sources, e)
		}
	}
	if len(sources) == 0 {
		return nil
	}
	return c.endWhere(func(e ConditionEffect) bool {
		for _, s := range sources {
			if e.fromSameSource(s) {
				return true
			}
		}
		return false
	})
}

// removeCondition clears a condition outright.
func (c *Combatant) removeCondition(cond Condition) {
	// A fresh slice, not an in-place filter: Conditions is sometimes shared
	// with a character sheet for the length of a check.
	kept := make([]Condition, 0, len(c.Conditions))
	for _, have := range c.Conditions {
		if have != cond {
			kept = append(kept, have)
		}
	}
	c.Conditions = kept
}

// endOnDamage ends whatever ends when the creature is hurt.
func (c *Combatant) endOnDamage() []ConditionEffect {
	return c.endSources(func(e ConditionEffect) bool { return e.EndsOnDamage })
}

// speedZeroEffect returns the effect holding the creature at speed 0, if any.
func (c *Combatant) speedZeroEffect() (ConditionEffect, bool) {
	for _, e := range c.Effects {
		if e.SpeedZero {
			return e, true
		}
	}
	return ConditionEffect{}, false
}

// CompelledToFlee returns the effect forcing the creature to run, if any.
func (c *Combatant) CompelledToFlee() (ConditionEffect, bool) {
	for _, e := range c.Effects {
		if e.CompelsFlight {
			return e, true
		}
	}
	return ConditionEffect{}, false
}

// StandUpCost is the movement standing from prone takes: half the creature's
// speed.
func (c *Combatant) StandUpCost() int { return c.Speed / 2 }

// StandUp gets a prone creature to its feet.
//
// It costs half the creature's speed, and it is refused outright at speed 0 or
// with too little movement left -- a grappled creature knocked prone stays on
// the ground until it breaks free.
func (c *Combatant) StandUp() error {
	if !c.HasCondition(ConditionProne) {
		return Invalid("%s is not prone", c.Name)
	}
	if ok, reason := c.CanMove(); !ok {
		return Invalid("%s, so cannot stand up", reason)
	}
	if c.Speed <= 0 {
		return Invalid("%s has a speed of 0 and cannot stand up", c.Name)
	}
	cost := c.StandUpCost()
	if c.MovementRemaining < cost {
		return Invalid("standing up costs %s %d feet of movement and only %d remain",
			c.Name, cost, c.MovementRemaining)
	}

	c.MovementRemaining -= cost
	c.endWhere(func(e ConditionEffect) bool { return e.Condition == ConditionProne })
	c.removeCondition(ConditionProne)
	return nil
}

// CanHoldGrapple reports whether a combatant can keep a creature grappled. A
// grapple ends when the grappler is incapacitated, and a creature that has
// fallen or fled is holding nothing.
func (c *Combatant) CanHoldGrapple() bool {
	if c.IsOut() {
		return false
	}
	_, incapacitated := firstPreventing(c.Conditions, Condition.PreventsAction)
	return !incapacitated
}

// SweepEffects ends every grapple on this combatant whose grappler can no
// longer hold it, and returns what ended.
func (c *Combatant) SweepEffects(canHold func(sourceID string) bool) []ConditionEffect {
	return c.endWhere(func(e ConditionEffect) bool {
		return e.isGrapple() && !canHold(e.SourceID)
	})
}

// isGrapple reports an effect that is held by a creature rather than a spell.
func (e ConditionEffect) isGrapple() bool { return e.EscapeGrapple || e.Source == GrappleSource }

// Escapable returns the effects the creature could spend its action getting
// free of, the restraining ones first: restrained costs a creature its attacks
// and its defence, grappled only its movement.
func (c *Combatant) Escapable() []ConditionEffect {
	var restraining, holding []ConditionEffect
	for _, e := range c.Effects {
		if e.EscapeAbility == "" && !e.EscapeGrapple {
			continue
		}
		if e.Condition == ConditionRestrained {
			restraining = append(restraining, e)
		} else {
			holding = append(holding, e)
		}
	}
	return append(restraining, holding...)
}

// Combatant finds a combatant in the encounter by id.
func (enc *CombatEncounter) Combatant(combatantID string) *Combatant {
	for i := range enc.Combatants {
		if enc.Combatants[i].CombatantID == combatantID {
			return &enc.Combatants[i]
		}
	}
	return nil
}

// SweepEffects ends every effect in the encounter whose source can no longer
// sustain it. Run it before an encounter is saved: a grappler knocked out on
// one turn must not be holding anyone on the next.
func (enc *CombatEncounter) SweepEffects() []EndedEffect {
	canHold := func(id string) bool {
		grappler := enc.Combatant(id)
		return grappler != nil && grappler.CanHoldGrapple()
	}
	var ended []EndedEffect
	for i := range enc.Combatants {
		c := &enc.Combatants[i]
		for _, e := range c.SweepEffects(canHold) {
			ended = append(ended, EndedEffect{
				CombatantID: c.CombatantID, Combatant: c.Name, Effect: e,
				Reason: "the grappler can no longer hold on",
			})
		}
	}
	return ended
}

// ExpireAtTurnEnd ends everything imposed "until the end of the source's next
// turn" whose time has come, as the turn of combatant endingID closes at now.
//
// The source's own turn ending is the ordinary case -- any turn but the one the
// effect was imposed on, which is still going. A source that will never take
// that turn again, dead or fled or gone, would otherwise leave its effect in
// place for ever, so for one of those the effect ends once the turn it would
// have taken is past.
func (enc *CombatEncounter) ExpireAtTurnEnd(endingID string, now TurnStamp) []EndedEffect {
	var ended []EndedEffect
	for i := range enc.Combatants {
		c := &enc.Combatants[i]
		expired := c.endWhere(func(e ConditionEffect) bool {
			if !e.EndsAtSourceTurnEnd {
				return false
			}
			if e.SourceID == endingID {
				return now != e.AppliedAt
			}
			source := enc.Combatant(e.SourceID)
			if source != nil && source.Status != CombatantDead && source.Status != CombatantFled {
				return false
			}
			return now.Round > e.AppliedAt.Round+1 ||
				(now.Round == e.AppliedAt.Round+1 && now.Turn >= e.AppliedAt.Turn)
		})
		for _, e := range expired {
			ended = append(ended, EndedEffect{
				CombatantID: c.CombatantID, Combatant: c.Name, Effect: e,
				Reason: "it lasted until the end of its source's next turn",
			})
		}
	}
	return ended
}

// ExpireAtTurnStart ends everything imposed "until the source's next turn",
// as that turn begins.
//
// The turn the effect was imposed on does not count: it is the turn the spell
// was cast on, and the clause is about the one after it.
func (enc *CombatEncounter) ExpireAtTurnStart(startingID string, now TurnStamp) []EndedEffect {
	var ended []EndedEffect
	for i := range enc.Combatants {
		c := &enc.Combatants[i]
		expired := c.endWhere(func(e ConditionEffect) bool {
			return e.EndsAtSourceTurnStart && e.SourceID == startingID && now != e.AppliedAt
		})
		for _, e := range expired {
			ended = append(ended, EndedEffect{
				CombatantID: c.CombatantID, Combatant: c.Name, Effect: e,
				Reason: "it lasted only until its source's next turn",
			})
		}
	}
	return ended
}

// LiftSpell ends everything a caster's spell imposed, on everyone in the
// encounter, and returns what ended.
//
// held.Targets and held.Condition are the record kept before effects existed.
// A listed target that still has the condition with no effect behind it is
// treated as that older record and freed, which is what ending the spell did
// then -- so an encounter saved before this change does not strand a creature
// paralysed for ever.
func (enc *CombatEncounter) LiftSpell(casterID string, held Concentration) []EndedEffect {
	var ended []EndedEffect
	reason := fmt.Sprintf("%s ended", held.Spell)
	for i := range enc.Combatants {
		c := &enc.Combatants[i]
		for _, e := range c.EndEffectsFrom(held.Spell, casterID) {
			ended = append(ended, EndedEffect{CombatantID: c.CombatantID, Combatant: c.Name, Effect: e, Reason: reason})
		}
	}
	if held.Condition == "" {
		return ended
	}
	for _, id := range held.Targets {
		c := enc.Combatant(id)
		if c == nil || !c.HasCondition(held.Condition) || c.ImposedByEffect(held.Condition) {
			continue
		}
		c.removeCondition(held.Condition)
		ended = append(ended, EndedEffect{
			CombatantID: c.CombatantID, Combatant: c.Name, Reason: reason,
			Effect: ConditionEffect{Condition: held.Condition, Source: held.Spell, SourceID: casterID},
		})
	}
	return ended
}

// SpellEffect is how the condition a spell imposes ends, and what else comes
// with it.
//
// Every field is a clause from a spell's text. The zero value is "lasts until
// the spell does", which is right for a handful of spells and was wrong for
// every one of the rest when it was the only option.
type SpellEffect struct {
	// AlsoImposes are further conditions the spell's condition carries with
	// it: Hypnotic Pattern's charmed creature is also incapacitated.
	AlsoImposes []Condition `json:"also_imposes,omitempty"`

	// HitSaveAbility is for an attack spell whose condition is not automatic
	// on a hit: Ray of Sickness hits, then the target saves or is poisoned.
	HitSaveAbility Ability `json:"hit_save_ability,omitempty"`

	RepeatSave            bool    `json:"repeat_save,omitempty"`
	RepeatSaveWhenFleeing bool    `json:"repeat_save_when_fleeing,omitempty"`
	EscapeAbility         Ability `json:"escape_ability,omitempty"`
	EscapeAbilityAlt      Ability `json:"escape_ability_alt,omitempty"`
	EndsOnDamage          bool    `json:"ends_on_damage,omitempty"`
	EndsAtCasterTurnEnd   bool    `json:"ends_at_caster_turn_end,omitempty"`
	EndsAtCasterTurnStart bool    `json:"ends_at_caster_turn_start,omitempty"`
	SpeedZero             bool    `json:"speed_zero,omitempty"`
	CompelsFlight         bool    `json:"compels_flight,omitempty"`
}

// IsZero reports whether the spell's effect needs no ending of its own.
func (e SpellEffect) IsZero() bool {
	return len(e.AlsoImposes) == 0 && e.HitSaveAbility == "" && !e.RepeatSave &&
		!e.RepeatSaveWhenFleeing && e.EscapeAbility == "" && e.EscapeAbilityAlt == "" &&
		!e.EndsOnDamage && !e.EndsAtCasterTurnEnd && !e.EndsAtCasterTurnStart &&
		!e.SpeedZero && !e.CompelsFlight
}

// validateEffect reports the problems with how a spell's condition ends.
func (s SpellDefinition) validateEffect() []string {
	var problems []string
	e := s.Effect
	if s.Condition == "" {
		if !e.IsZero() {
			problems = append(problems, "an effect describes how a condition ends, but the spell imposes none")
		}
		return problems
	}
	for _, cond := range e.AlsoImposes {
		if !cond.Valid() {
			problems = append(problems, fmt.Sprintf("unknown additional condition %q", cond))
		}
	}
	if e.HitSaveAbility != "" {
		if s.Resolution != SpellResolutionAttack {
			problems = append(problems, "only an attack spell has a save on a hit")
		} else if !e.HitSaveAbility.Valid() {
			problems = append(problems, fmt.Sprintf("unknown hit save ability %q", e.HitSaveAbility))
		}
	}
	if e.EscapeAbility != "" && !e.EscapeAbility.Valid() {
		problems = append(problems, fmt.Sprintf("unknown escape ability %q", e.EscapeAbility))
	}
	if e.EscapeAbilityAlt != "" && !e.EscapeAbilityAlt.Valid() {
		problems = append(problems, fmt.Sprintf("unknown alternative escape ability %q", e.EscapeAbilityAlt))
	}
	if e.EscapeAbilityAlt != "" && e.EscapeAbility == "" {
		problems = append(problems, "an alternative escape ability with no escape to make")
	}
	if (e.RepeatSave || e.RepeatSaveWhenFleeing) && s.repeatSaveAbility() == "" {
		problems = append(problems, "a repeated save needs a save ability to repeat")
	}
	if e.RepeatSaveWhenFleeing && !e.CompelsFlight {
		problems = append(problems, "a save made while fleeing needs an effect that compels flight")
	}
	if s.SaveAdvantageInCombat && s.Resolution != SpellResolutionSave {
		problems = append(problems, "advantage on the save, but the spell allows none")
	}
	return problems
}

// repeatSaveAbility is the save a repeat is made with: the spell's own, or the
// one an attack spell calls for on a hit.
func (s SpellDefinition) repeatSaveAbility() Ability {
	if s.SaveAbility != "" {
		return s.SaveAbility
	}
	return s.Effect.HitSaveAbility
}

// EffectsOn builds the effects a landed spell imposes, one per condition.
func (s SpellDefinition) EffectsOn(casterID string, dc int, now TurnStamp) []ConditionEffect {
	if s.Condition == "" {
		return nil
	}
	conditions := append([]Condition{s.Condition}, s.Effect.AlsoImposes...)
	out := make([]ConditionEffect, 0, len(conditions))
	for _, cond := range conditions {
		out = append(out, ConditionEffect{
			Condition: cond, Source: s.Name, SourceID: casterID, DC: dc,
			SaveAbility:           s.repeatSaveAbility(),
			EscapeAbilityAlt:      s.Effect.EscapeAbilityAlt,
			RepeatSave:            s.Effect.RepeatSave,
			RepeatSaveWhenFleeing: s.Effect.RepeatSaveWhenFleeing,
			EscapeAbility:         s.Effect.EscapeAbility,
			EndsOnDamage:          s.Effect.EndsOnDamage,
			EndsAtSourceTurnEnd:   s.Effect.EndsAtCasterTurnEnd,
			EndsAtSourceTurnStart: s.Effect.EndsAtCasterTurnStart,
			SpeedZero:             s.Effect.SpeedZero,
			CompelsFlight:         s.Effect.CompelsFlight,
			Concentration:         s.Concentration,
			AppliedAt:             now,
		})
	}
	return out
}

// ValidateRider checks what an attack imposes beyond its damage.
func (a MonsterAction) ValidateRider() error {
	if a.GrappleEscapeDC < 0 {
		return Invalid("action %q has a negative escape DC", a.Name)
	}
	if a.GrappleEscapeDC > 0 && a.AttackBonus == nil {
		return Invalid("action %q grapples on a hit but is not an attack", a.Name)
	}
	if a.GrappleEscapeDC > 0 && a.SaveCondition != "" {
		return Invalid("action %q has two riders; an action may carry one", a.Name)
	}
	if a.SaveRepeats && a.SaveCondition == "" {
		return Invalid("action %q repeats a save but imposes no condition to save against", a.Name)
	}
	if a.SaveCondition == "" {
		return nil
	}
	if !a.SaveCondition.Valid() {
		return Invalid("action %q imposes unknown condition %q", a.Name, a.SaveCondition)
	}
	if a.SaveDC < 1 || !a.SaveAbility.Valid() {
		return Invalid("action %q imposes %s but names no save to resist it", a.Name, a.SaveCondition)
	}
	return nil
}
