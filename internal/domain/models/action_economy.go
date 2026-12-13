package models

import (
	"fmt"
	"strings"
)

// The action economy.
//
// Combatant carried ActionUsed, BonusActionUsed and ReactionUsed from the start,
// and StartTurn reset them -- but nothing ever read them, so a combatant could
// attack as many times in a turn as anyone asked. These are the reads.

// ActionCost is what doing something spends.
type ActionCost string

const (
	CostAction      ActionCost = "action"
	CostBonusAction ActionCost = "bonus_action"
	CostReaction    ActionCost = "reaction"

	// CostObject is the one free object interaction a turn includes. A second
	// one is the Use an Object action.
	CostObject ActionCost = "object_interaction"

	CostMovement ActionCost = "movement"
	CostFree     ActionCost = "free"

	// CostLonger is a casting time of a minute or more: not something that
	// fits in a six-second turn at all.
	CostLonger ActionCost = "longer"
)

// Valid reports whether c is recognised. Empty is valid and means an action.
func (c ActionCost) Valid() bool {
	switch c {
	case "", CostAction, CostBonusAction, CostReaction, CostObject, CostMovement, CostFree, CostLonger:
		return true
	}
	return false
}

// TurnStamp identifies one turn of one round.
//
// "Once per turn" in 5e means *any* turn, not only your own: a rogue who sneak
// attacks on their turn can do it again with an opportunity attack on the
// goblin's. A flag reset at the start of your own turn gets that wrong, and a
// stamp compared with the current turn gets it right.
type TurnStamp struct {
	Round int `json:"round" bson:"round"`
	Turn  int `json:"turn" bson:"turn"`
}

// Stamp is the turn the encounter is currently on.
func (s CombatState) Stamp() TurnStamp { return TurnStamp{Round: s.Round, Turn: s.Turn} }

// SpellCastRecord is enough about a cast to apply the bonus action spell rule.
type SpellCastRecord struct {
	Spell         string    `json:"spell" bson:"spell"`
	At            TurnStamp `json:"at" bson:"at"`
	ActionCantrip bool      `json:"action_cantrip" bson:"action_cantrip"`
	BonusAction   bool      `json:"bonus_action" bson:"bonus_action"`
}

// CanSpend reports whether the combatant has a resource left, and why not.
func (c *Combatant) CanSpend(cost ActionCost) (bool, string) {
	switch cost {
	case CostFree, "":
		return true, ""
	case CostMovement:
		return c.CanMove()
	case CostLonger:
		return false, "that takes a minute or longer, not a combat turn"
	}

	// Actions, bonus actions and reactions all need a creature able to act.
	if ok, reason := c.CanAct(); !ok {
		return false, reason
	}

	switch cost {
	case CostAction:
		if c.ActionUsed && c.ExtraActions == 0 {
			return false, fmt.Sprintf("%s has already used their action this turn", c.Name)
		}
	case CostBonusAction:
		if c.BonusActionUsed {
			return false, fmt.Sprintf("%s has already used their bonus action this turn", c.Name)
		}
	case CostReaction:
		if c.ReactionUsed {
			return false, fmt.Sprintf("%s has already used their reaction this round", c.Name)
		}
	case CostObject:
		if c.ObjectInteractionUsed && c.ActionUsed && c.ExtraActions == 0 {
			return false, fmt.Sprintf(
				"%s has used their free object interaction and their action this turn", c.Name)
		}
	default:
		return false, fmt.Sprintf("unknown action cost %q", cost)
	}
	return true, ""
}

// Spend takes a resource and reports what was actually consumed.
//
// They differ only for an object interaction: the first is free, and the second
// is the Use an Object action.
func (c *Combatant) Spend(cost ActionCost) (ActionCost, error) {
	if ok, reason := c.CanSpend(cost); !ok {
		return "", Invalid("%s", reason)
	}

	switch cost {
	case CostAction:
		c.takeAction()
	case CostBonusAction:
		c.BonusActionUsed = true
	case CostReaction:
		c.ReactionUsed = true
	case CostObject:
		if !c.ObjectInteractionUsed {
			c.ObjectInteractionUsed = true
			return CostObject, nil
		}
		c.takeAction()
		return CostAction, nil
	}
	return cost, nil
}

// takeAction uses the turn's action, or an extra one once that is gone.
func (c *Combatant) takeAction() {
	if c.ActionUsed && c.ExtraActions > 0 {
		c.ExtraActions--
	}
	c.ActionUsed = true
	c.AttacksRemaining = 0
}

// CanActionSurge reports whether Action Surge is still unused this turn. The
// sheet decides whether any uses remain; this is only the once-per-turn rule.
func (c *Combatant) CanActionSurge(now TurnStamp) bool {
	return c.ActionSurgeUsedAt == nil || *c.ActionSurgeUsedAt != now
}

// UseActionSurge grants the extra action and stamps the turn.
func (c *Combatant) UseActionSurge(now TurnStamp) {
	stamp := now
	c.ActionSurgeUsedAt = &stamp
	c.ExtraActions++
}

// ActionSurgeName is the feature the uses are tracked under on the sheet.
const ActionSurgeName = "Action Surge"

// ActionSurgeUses is how many Action Surges a fighter has per short rest.
func (c *Character) ActionSurgeUses() int {
	switch fighter := c.BasicInfo.LevelIn(ClassFighter); {
	case fighter >= 17:
		return 2
	case fighter >= 2:
		return 1
	}
	return 0
}

// actionSurgeFeature finds the sheet's Action Surge entry, adding one if the
// sheet predates tracking it. The uses are derived from level either way, so a
// sheet that never listed the feature still gets the right number.
func (c *Character) actionSurgeFeature() *Feature {
	uses := c.ActionSurgeUses()
	for i := range c.FeaturesAndAbilities {
		if strings.EqualFold(c.FeaturesAndAbilities[i].Name, ActionSurgeName) {
			f := &c.FeaturesAndAbilities[i]
			f.UsesPerDay = &uses
			f.Recharge = RechargeShortRest
			return f
		}
	}
	c.FeaturesAndAbilities = append(c.FeaturesAndAbilities, Feature{
		Name:        ActionSurgeName,
		Description: "On your turn, take one additional action.",
		UsesPerDay:  &uses, Recharge: RechargeShortRest,
	})
	return &c.FeaturesAndAbilities[len(c.FeaturesAndAbilities)-1]
}

// ActionSurgeRemaining is how many uses are left before the next rest.
func (c *Character) ActionSurgeRemaining() int {
	if c.ActionSurgeUses() == 0 {
		return 0
	}
	f := c.actionSurgeFeature()
	if left := *f.UsesPerDay - f.UsesSpent; left > 0 {
		return left
	}
	return 0
}

// SpendActionSurge takes one use from the sheet.
func (c *Character) SpendActionSurge() error {
	if c.ActionSurgeUses() == 0 {
		return Invalid("%s has no Action Surge", c.Name)
	}
	if c.ActionSurgeRemaining() == 0 {
		return Invalid("%s has used Action Surge and needs a short rest", c.Name)
	}
	c.actionSurgeFeature().UsesSpent++
	return nil
}

// SpendAttack spends one attack of the Attack action.
//
// The first attack commits the action; Extra Attack's further attacks ride on
// it without spending another. weaponItemID and lightMelee record what the
// attack was made with, because two-weapon fighting depends on it.
func (c *Combatant) SpendAttack(attacksPerAction int, weaponItemID string, lightMelee bool) error {
	if ok, reason := c.CanAct(); !ok {
		return Invalid("%s", reason)
	}

	switch {
	case c.AttacksRemaining > 0:
		c.AttacksRemaining--
	case c.ActionUsed && c.ExtraActions == 0:
		return Invalid("%s has already used their action this turn", c.Name)
	default:
		if attacksPerAction < 1 {
			attacksPerAction = 1
		}
		c.takeAction()
		c.TookAttackAction = true
		c.AttacksRemaining = attacksPerAction - 1
	}

	if lightMelee && weaponItemID != "" {
		c.LightMeleeAttackItems = append(c.LightMeleeAttackItems, weaponItemID)
	}
	return nil
}

// CanOffHandAttack reports whether a bonus action attack with this weapon is
// allowed, and why not.
//
// PHB two-weapon fighting: you must have taken the Attack action and attacked
// with a light melee weapon, and the bonus attack must be with a *different*
// light melee weapon. Two daggers are two weapons, including a stack of two.
func (c *Combatant) CanOffHandAttack(weapon InventoryItem) (bool, string) {
	if weapon.Weapon == nil || !weapon.Weapon.HasProperty(PropertyLight) || weapon.Weapon.RangeNormal > 0 {
		return false, fmt.Sprintf("%s is not a light melee weapon", weapon.Name)
	}
	if !c.TookAttackAction || len(c.LightMeleeAttackItems) == 0 {
		return false, "an off-hand attack needs the Attack action taken with a light melee weapon first"
	}
	if ok, reason := c.CanSpend(CostBonusAction); !ok {
		return false, reason
	}

	for _, used := range c.LightMeleeAttackItems {
		if used != weapon.ItemID {
			return true, ""
		}
	}
	if weapon.Quantity >= 2 {
		return true, ""
	}
	return false, fmt.Sprintf("the off-hand attack needs a different light weapon than the %s", weapon.Name)
}

// CanCastSpell reports whether casting this spell now is allowed, and why not.
//
// Beyond the action it costs, PHB applies one rule easy to forget: after
// casting a bonus action spell, the only other spell that turn may be a cantrip
// with a casting time of one action. Order does not matter, so a levelled
// action spell cast first forbids a bonus action spell after it too.
func (c *Combatant) CanCastSpell(def SpellDefinition, now TurnStamp) (bool, string) {
	cost := def.CastingCost()
	if cost == CostLonger {
		return false, fmt.Sprintf("%s takes a minute or longer to cast, not a combat turn", def.Name)
	}
	if ok, reason := c.CanSpend(cost); !ok {
		return false, reason
	}

	actionCantrip := def.IsCantrip() && cost == CostAction
	for _, cast := range c.SpellCasts {
		if cast.At != now {
			continue
		}
		switch {
		case cost == CostBonusAction && !cast.ActionCantrip:
			return false, fmt.Sprintf(
				"%s was already cast this turn; a bonus action spell leaves room only for a one-action cantrip",
				cast.Spell)
		case cast.BonusAction && !actionCantrip:
			return false, fmt.Sprintf(
				"%s was cast as a bonus action this turn; the only other spell allowed is a one-action cantrip",
				cast.Spell)
		}
	}
	return true, ""
}

// RecordSpellCast notes a cast for the bonus action spell rule. Records from
// other turns are dropped, since only this turn's can restrict anything.
func (c *Combatant) RecordSpellCast(def SpellDefinition, now TurnStamp) {
	kept := c.SpellCasts[:0]
	for _, cast := range c.SpellCasts {
		if cast.At == now {
			kept = append(kept, cast)
		}
	}
	cost := def.CastingCost()
	c.SpellCasts = append(kept, SpellCastRecord{
		Spell: def.Name, At: now,
		ActionCantrip: def.IsCantrip() && cost == CostAction,
		BonusAction:   cost == CostBonusAction,
	})
}

// CanSneakAttack reports whether Sneak Attack is still available this turn.
func (c *Combatant) CanSneakAttack(now TurnStamp) bool {
	return c.SneakAttackUsedAt == nil || *c.SneakAttackUsedAt != now
}

// UseSneakAttack spends Sneak Attack for this turn.
func (c *Combatant) UseSneakAttack(now TurnStamp) {
	stamp := now
	c.SneakAttackUsedAt = &stamp
}

// AttacksPerAction is how many attacks the Attack action makes.
//
// Extra Attack from several classes does not stack (PHB multiclassing), but a
// fighter's own improvements at 11 and 20 still count, so this takes the best.
// Warlock's Thirsting Blade is an invocation and invocations are not modelled.
func (c *Character) AttacksPerAction() int {
	best := 1
	consider := func(n int) {
		if n > best {
			best = n
		}
	}

	switch fighter := c.BasicInfo.LevelIn(ClassFighter); {
	case fighter >= 20:
		consider(4)
	case fighter >= 11:
		consider(3)
	case fighter >= 5:
		consider(2)
	}
	for _, class := range []Class{ClassBarbarian, ClassMonk, ClassPaladin, ClassRanger} {
		if c.BasicInfo.LevelIn(class) >= 5 {
			consider(2)
		}
	}
	for _, cl := range c.BasicInfo.Classes {
		if cl.Class == ClassBard && strings.EqualFold(cl.Subclass, "valor") && cl.Level >= 6 {
			consider(2)
		}
	}
	return best
}

// HasCunningAction reports a rogue of 2nd level or higher, who may Dash or
// Disengage as a bonus action. It matters the moment the economy is enforced: a
// rogue who could not disengage as a bonus action would lose their attack to it.
func (c *Character) HasCunningAction() bool { return c.BasicInfo.LevelIn(ClassRogue) >= 2 }

// SneakAttackDice is how many d6 a rogue's Sneak Attack rolls: one at first
// level and one more at every odd level after.
func (c *Character) SneakAttackDice() int {
	level := c.BasicInfo.LevelIn(ClassRogue)
	if level <= 0 {
		return 0
	}
	return (level + 1) / 2
}

// Rank orders sizes, for rules that compare them: a grapple target may be at
// most one size larger than the grappler.
func (s CreatureSize) Rank() int {
	switch s {
	case SizeTiny:
		return 0
	case SizeSmall:
		return 1
	case SizeMedium, "":
		return 2
	case SizeLarge:
		return 3
	case SizeHuge:
		return 4
	case SizeGargantuan:
		return 5
	}
	return 2
}

// CheckMode is the roll mode a combatant's own state gives its ability checks:
// poisoned, frightened and exhaustion all hamper them.
func (c *Combatant) CheckMode() RollMode {
	mode := RollNormal
	if ExhaustionEffectsFor(c.Exhaustion).DisadvantageOnAbilityChecks {
		mode = mode.Combine(RollDisadvantage)
	}
	if anyCondition(c.Conditions, clumsyCheckConditions) {
		mode = mode.Combine(RollDisadvantage)
	}
	return mode
}

// Cover is how much of a creature an obstacle hides.
type Cover string

const (
	CoverNone          Cover = ""
	CoverHalf          Cover = "half"
	CoverThreeQuarters Cover = "three_quarters"
	CoverTotal         Cover = "total"
)

// Valid reports whether c is recognised.
func (c Cover) Valid() bool {
	switch c {
	case CoverNone, CoverHalf, CoverThreeQuarters, CoverTotal:
		return true
	}
	return false
}

// ACBonus is what cover adds to armour class against an attack.
func (c Cover) ACBonus() int {
	switch c {
	case CoverHalf:
		return 2
	case CoverThreeQuarters:
		return 5
	}
	return 0
}

// DexSaveBonus is what cover adds to a Dexterity saving throw.
func (c Cover) DexSaveBonus() int { return c.ACBonus() }

// BlocksTargeting reports total cover, which is not a bonus: a creature behind
// it simply cannot be targeted directly by an attack or a spell.
func (c Cover) BlocksTargeting() bool { return c == CoverTotal }

// CheckModifier is a monster's bonus for a skill check: the statblock's listed
// skill if it has one, and the plain ability modifier otherwise.
func (m *Monster) CheckModifier(skill Skill) int {
	if bonus, ok := m.Skills[skill]; ok {
		return bonus
	}
	return m.AbilityScores.Modifier(skill.Ability())
}

// ShouldUseLegendaryResistance decides whether a boss spends a use.
//
// RAW this is the creature's choice, and a DM makes it by asking whether the
// spell would end the fight. This is that judgement written down: resist
// anything that imposes a condition, and anything of third level or higher.
// Never a cantrip or a first-level damage spell -- three uses a day spent on
// Sacred Flame is a boss that loses to the first Hold Person.
func ShouldUseLegendaryResistance(def SpellDefinition) bool {
	return def.Condition != "" || def.Level >= 3
}
