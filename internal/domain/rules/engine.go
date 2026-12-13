// Package rules resolves D&D 5e actions.
//
// The engine is authoritative: it decides what happened. Everything it returns
// is a statement of fact, and the narration layer's job is to describe those
// facts, never to change or contradict them. That boundary is why every result
// type carries a Facts map -- it is the exact set of values a prompt may use.
package rules

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/dnd-campaign/manager/internal/domain/dice"
	"github.com/dnd-campaign/manager/internal/domain/models"
)

// Engine resolves checks, saves and attacks.
type Engine struct {
	roller *dice.Roller
}

// NewEngine creates an engine backed by a roller.
func NewEngine(roller *dice.Roller) *Engine {
	if roller == nil {
		roller = dice.New()
	}
	return &Engine{roller: roller}
}

// Roller exposes the underlying roller for callers that need a raw roll.
func (e *Engine) Roller() *dice.Roller { return e.roller }

// CheckKind distinguishes the three d20 tests that share a shape.
type CheckKind string

const (
	KindAbilityCheck CheckKind = "ability_check"
	KindSkillCheck   CheckKind = "skill_check"
	KindSavingThrow  CheckKind = "saving_throw"
)

// CheckResult is the outcome of an ability check, skill check or saving throw.
type CheckResult struct {
	Kind    CheckKind      `json:"kind"`
	Actor   string         `json:"actor"`
	Ability models.Ability `json:"ability"`
	Skill   models.Skill   `json:"skill,omitempty"`

	Modifier int              `json:"modifier"`
	Roll     models.D20Result `json:"roll"`
	DC       int              `json:"dc"`

	Outcome models.CheckOutcome `json:"outcome"`
	// Margin is how far the total cleared or missed the DC, which is what
	// separates "just barely" from "comfortably".
	Margin int `json:"margin"`

	// AutomaticFailure marks a save that was never in doubt: a paralysed or
	// unconscious creature fails Strength and Dexterity saves without rolling.
	// It is reported rather than hidden so the narration can say the creature
	// could not even try, instead of describing a roll that did not decide
	// anything.
	AutomaticFailure bool `json:"automatic_failure,omitempty"`

	// LegendaryResistance marks a failed save the creature chose to succeed
	// instead. Reported, because a boss shrugging off Hold Person is the scene.
	LegendaryResistance bool `json:"legendary_resistance,omitempty"`
}

// Succeeded reports whether the check met its DC.
func (r CheckResult) Succeeded() bool { return r.Outcome == models.OutcomeSuccess }

// Summary is a one-line statement of what happened, in the engine's words.
//
// The narration layer may dress this up but must not contradict it.
func (r CheckResult) Summary() string {
	label := string(r.Ability)
	if r.Skill != "" {
		label = string(r.Skill)
	}

	kind := strings.ReplaceAll(string(r.Kind), "_", " ")

	// A save that was never rolled must not be described as a roll. The
	// narration repeats this sentence faithfully, so an invented die becomes an
	// invented scene.
	if r.LegendaryResistance {
		return fmt.Sprintf("%s fails a DC %d %s %s but uses legendary resistance to succeed instead",
			r.Actor, r.DC, label, kind)
	}
	if r.AutomaticFailure {
		return fmt.Sprintf("%s automatically fails a DC %d %s %s and cannot resist",
			r.Actor, r.DC, label, kind)
	}

	verb := "fails"
	if r.Succeeded() {
		verb = "succeeds on"
	}

	return fmt.Sprintf("%s %s a DC %d %s %s (rolled %s = %d)",
		r.Actor, verb, r.DC, label, kind, formatRolls(r.Roll), r.Roll.Total)
}

// Facts returns the values a narration prompt may reference.
//
// Nothing outside this map is established, so a prompt built from it cannot
// invent a result the engine did not produce.
func (r CheckResult) Facts() map[string]string {
	skill := string(r.Skill)
	if skill == "" {
		skill = "-"
	}

	// No die was cast, so none is reported. "none" is the honest value; a 0
	// would read as a roll and the narration would describe it.
	natural, allRolls, total := "none", "none", "none"
	rollMode := string(r.Roll.Mode)
	if !r.AutomaticFailure {
		natural = strconv.Itoa(r.Roll.Natural)
		allRolls = formatRolls(r.Roll)
		total = strconv.Itoa(r.Roll.Total)
	}
	if rollMode == "" {
		rollMode = string(models.RollNormal)
	}

	return map[string]string{
		"check_kind":        string(r.Kind),
		"actor":             r.Actor,
		"ability":           string(r.Ability),
		"skill":             skill,
		"dc":                strconv.Itoa(r.DC),
		"roll_mode":         rollMode,
		"natural":           natural,
		"all_rolls":         allRolls,
		"modifier":          withSign(r.Modifier),
		"total":             total,
		"outcome":           string(r.Outcome),
		"margin":            strconv.Itoa(r.Margin),
		"was_close":         boolText(abs(r.Margin) <= 2),
		"automatic_failure": boolText(r.AutomaticFailure),
		"legendary":         boolText(r.LegendaryResistance),
		"fact_summary":      r.Summary(),
	}
}

// AttackResult is the outcome of one attack.
type AttackResult struct {
	Attacker string `json:"attacker"`
	Target   string `json:"target"`
	Weapon   string `json:"weapon"`

	AttackBonus int              `json:"attack_bonus"`
	Roll        models.D20Result `json:"roll"`
	TargetAC    int              `json:"target_ac"`
	CritRange   int              `json:"crit_range"`

	Outcome models.AttackOutcome `json:"outcome"`
	Damage  *DamageResult        `json:"damage,omitempty"`

	// SneakAttack reports that a rogue's Sneak Attack landed with this hit,
	// and SneakAttackDamage is its share of Damage.Dealt before resistance.
	// A caller spends the once-per-turn use only when this is true.
	SneakAttack       bool `json:"sneak_attack,omitempty"`
	SneakAttackDamage int  `json:"sneak_attack_damage,omitempty"`

	Cover   models.Cover `json:"cover,omitempty"`
	OffHand bool         `json:"off_hand,omitempty"`

	// Rider is what a monster's hit imposed beyond damage: the wolf's trip.
	Rider *RiderResult `json:"rider,omitempty"`

	// TargetStatus is the target's state after the attack resolved, so a
	// narration knows whether it just dropped someone.
	TargetStatus models.CombatantStatus `json:"target_status"`
	TargetHP     models.HitPoints       `json:"target_hit_points"`
}

// Hit reports whether the attack connected.
func (r AttackResult) Hit() bool { return r.Outcome.Hit() }

// DamageResult is what a hit actually cost the target.
type DamageResult struct {
	Expression string                `json:"expression"`
	Rolls      []int                 `json:"rolls"`
	Modifier   int                   `json:"modifier"`
	Rolled     int                   `json:"rolled"`
	Type       models.DamageType     `json:"type"`
	Critical   bool                  `json:"critical"`
	Affinity   models.DamageAffinity `json:"affinity"`
	// Dealt is what the target lost after resistance or immunity. It differs
	// from Rolled often enough that reporting only one loses the explanation.
	Dealt int `json:"dealt"`
}

// Summary is a one-line statement of the attack, in the engine's words.
func (r AttackResult) Summary() string {
	switch r.Outcome {
	case models.AttackFumble:
		return fmt.Sprintf("%s misses %s outright with %s (natural 1)", r.Attacker, r.Target, r.Weapon)
	case models.AttackMiss:
		return fmt.Sprintf("%s misses %s with %s (rolled %d against AC %d)",
			r.Attacker, r.Target, r.Weapon, r.Roll.Total, r.TargetAC)
	}

	text := fmt.Sprintf("%s hits %s with %s (rolled %d against AC %d)",
		r.Attacker, r.Target, r.Weapon, r.Roll.Total, r.TargetAC)
	if r.Outcome == models.AttackCritical {
		text = fmt.Sprintf("%s scores a critical hit on %s with %s (natural %d)",
			r.Attacker, r.Target, r.Weapon, r.Roll.Natural)
	}
	if r.Damage != nil {
		text += fmt.Sprintf(" for %d %s damage", r.Damage.Dealt, r.Damage.Type)
		if r.SneakAttack {
			text += fmt.Sprintf(", %d of it from Sneak Attack", r.SneakAttackDamage)
		}
		switch r.Damage.Affinity {
		case models.AffinityResistant:
			text += " (resisted, halved)"
		case models.AffinityImmune:
			text += " (immune, no damage)"
		case models.AffinityVulnerable:
			text += " (vulnerable, doubled)"
		}
	}
	switch r.TargetStatus {
	case models.CombatantDead:
		text += fmt.Sprintf("; %s dies", r.Target)
	case models.CombatantDying:
		text += fmt.Sprintf("; %s drops to 0 hit points and is dying", r.Target)
	}
	if r.Rider != nil {
		text += "; " + r.Rider.sentence(r.Target)
	}
	return text
}

// Facts returns the values a narration prompt may reference.
func (r AttackResult) Facts() map[string]string {
	facts := map[string]string{
		"attacker":      r.Attacker,
		"target":        r.Target,
		"weapon":        r.Weapon,
		"roll_mode":     string(r.Roll.Mode),
		"natural":       strconv.Itoa(r.Roll.Natural),
		"all_rolls":     formatRolls(r.Roll),
		"attack_bonus":  withSign(r.AttackBonus),
		"attack_total":  strconv.Itoa(r.Roll.Total),
		"target_ac":     strconv.Itoa(r.TargetAC),
		"outcome":       string(r.Outcome),
		"hit":           boolText(r.Hit()),
		"critical":      boolText(r.Outcome == models.AttackCritical),
		"target_status": string(r.TargetStatus),
		"target_hp":     fmt.Sprintf("%d/%d", r.TargetHP.Current, r.TargetHP.Maximum),
		"fact_summary":  r.Summary(),

		// Present but empty on a miss, so every template variable always has
		// a value and BuildPrompt never rejects the call.
		"damage_total":      "0",
		"damage_type":       "-",
		"damage_expression": "-",
		"damage_affinity":   string(models.AffinityNormal),

		"sneak_attack": boolText(r.SneakAttack),
		"cover":        coverText(r.Cover),
		"off_hand":     boolText(r.OffHand),
		"rider":        "none",
	}
	if r.Rider != nil {
		facts["rider"] = r.Rider.sentence(r.Target)
	}

	if r.Damage != nil {
		facts["damage_total"] = strconv.Itoa(r.Damage.Dealt)
		facts["damage_type"] = string(r.Damage.Type)
		facts["damage_expression"] = r.Damage.Expression
		facts["damage_affinity"] = string(r.Damage.Affinity)
	}
	return facts
}

// ---------------------------------------------------------------------------
// Resolution
// ---------------------------------------------------------------------------

// SkillCheck resolves a skill check for a character.
//
// The character's own state -- exhaustion, armour that hampers Stealth --
// is folded into the roll mode alongside whatever the situation adds.
func (e *Engine) SkillCheck(c *models.Character, skill models.Skill, dc int, situational models.RollMode) CheckResult {
	modifier := c.SkillModifier(skill)
	mode := c.SkillRollMode(skill).Combine(situational)
	roll := e.roller.D20(modifier, mode)

	return CheckResult{
		Kind: KindSkillCheck, Actor: c.Name,
		Ability: skill.Ability(), Skill: skill,
		Modifier: modifier, Roll: roll, DC: dc,
		Outcome: models.ResolveCheck(roll, dc),
		Margin:  roll.Total - dc,
	}
}

// AbilityCheck resolves a raw ability check, with no skill attached.
func (e *Engine) AbilityCheck(c *models.Character, ability models.Ability, dc int, situational models.RollMode) CheckResult {
	modifier := c.AbilityModifier(ability)
	mode := c.AbilityCheckRollMode().Combine(situational)
	roll := e.roller.D20(modifier, mode)

	return CheckResult{
		Kind: KindAbilityCheck, Actor: c.Name, Ability: ability,
		Modifier: modifier, Roll: roll, DC: dc,
		Outcome: models.ResolveCheck(roll, dc),
		Margin:  roll.Total - dc,
	}
}

// SavingThrow resolves a saving throw for a character.
func (e *Engine) SavingThrow(c *models.Character, ability models.Ability, dc int, situational models.RollMode) CheckResult {
	modifier := c.SavingThrowModifier(ability)
	mode := c.SavingThrowRollMode(ability).Combine(situational)
	roll := e.roller.D20(modifier, mode)

	return CheckResult{
		Kind: KindSavingThrow, Actor: c.Name, Ability: ability,
		Modifier: modifier, Roll: roll, DC: dc,
		Outcome: models.ResolveCheck(roll, dc),
		Margin:  roll.Total - dc,
	}
}

// MonsterSavingThrow resolves a saving throw for a monster in combat.
func (e *Engine) MonsterSavingThrow(m *models.Monster, ability models.Ability, dc int, situational models.RollMode) CheckResult {
	modifier := m.SavingThrowModifier(ability)
	roll := e.roller.D20(modifier, situational)

	return CheckResult{
		Kind: KindSavingThrow, Actor: m.Name, Ability: ability,
		Modifier: modifier, Roll: roll, DC: dc,
		Outcome: models.ResolveCheck(roll, dc),
		Margin:  roll.Total - dc,
	}
}

// WeaponAttack resolves a character's attack against a combatant.
//
// Damage is applied to the target, so the result reports what the target
// actually lost after resistance rather than what the dice showed.
func (e *Engine) WeaponAttack(
	attacker *models.Character,
	weapon models.InventoryItem,
	target *models.Combatant,
	situational models.RollMode,
) (AttackResult, error) {
	return e.WeaponAttackWith(attacker, weapon, target, AttackOptions{Situational: situational})
}

// AttackOptions are the circumstances of an attack beyond the two creatures.
//
// The zero value is a plain attack with no class features, which is what
// WeaponAttack passes -- deliberately, so a caller that never asked for Sneak
// Attack cannot have its dice consumed by one.
type AttackOptions struct {
	Situational models.RollMode

	// SneakAttackAvailable is the caller asserting the rogue has not used it
	// this turn. The engine cannot know the turn; it only reports whether the
	// hit qualified, and the caller spends the use.
	SneakAttackAvailable bool

	// AllyBesideTarget is Sneak Attack's second route: another enemy of the
	// target within 5 feet of it. Declared, because nothing here models where
	// anyone stands.
	AllyBesideTarget bool

	Cover models.Cover

	// OffHand is two-weapon fighting's bonus attack, which adds no positive
	// ability modifier to its damage. The caller checks it is allowed.
	OffHand bool
}

// WeaponAttackWith resolves a character's attack under stated circumstances.
func (e *Engine) WeaponAttackWith(
	attacker *models.Character,
	weapon models.InventoryItem,
	target *models.Combatant,
	opts AttackOptions,
) (AttackResult, error) {
	// Total cover is not a bonus: the target simply cannot be attacked.
	if opts.Cover.BlocksTargeting() {
		return AttackResult{}, models.Invalid("%s is behind total cover and cannot be targeted", target.Name)
	}

	profile, err := attacker.AttackWith(weapon)
	if err != nil {
		return AttackResult{}, err
	}

	// The target's own state is part of the roll. Before this, conditions were
	// recorded and no attack ever read them: a paralysed goblin was swung at
	// exactly as hard as a standing one.
	melee, close := reachOf(profile)
	mode := profile.Mode.
		Combine(target.DefenderAttackMode(melee)).
		Combine(opts.Situational)

	effectiveAC := target.ArmorClass + opts.Cover.ACBonus()
	roll := e.roller.D20(profile.AttackBonus, mode)
	outcome := models.ResolveAttack(roll, effectiveAC, profile.CritRange)
	outcome = upgradeToCritical(outcome, target, close)

	result := AttackResult{
		Attacker: attacker.Name, Target: target.Name, Weapon: profile.Name,
		AttackBonus: profile.AttackBonus, Roll: roll,
		TargetAC: effectiveAC, CritRange: profile.CritRange,
		Outcome: outcome, Cover: opts.Cover, OffHand: opts.OffHand,
	}

	if outcome.Hit() {
		critical := outcome == models.AttackCritical

		expression := profile.DamageExpression()
		if opts.OffHand {
			expression = offHandExpression(attacker, profile)
		}
		rolls := []weaponRoll{{expression: expression}}

		if sneakAttackQualifies(attacker, weapon, profile, mode, opts) {
			dice := attacker.SneakAttackDice()
			rolls = append(rolls, weaponRoll{expression: fmt.Sprintf("%dd6", dice), sneak: true})
			result.SneakAttack = true
		}

		damage, sneak, err := e.applyWeaponDamage(target, rolls, profile.DamageType, critical)
		if err != nil {
			return AttackResult{}, err
		}
		result.Damage = damage
		result.SneakAttackDamage = sneak
	}

	result.TargetStatus = target.Status
	result.TargetHP = target.HitPoints
	return result, nil
}

// sneakAttackQualifies applies the Sneak Attack rules to one hit.
//
// A finesse or ranged weapon, and either advantage on the roll, or an enemy of
// the target beside it and no disadvantage.
func sneakAttackQualifies(
	attacker *models.Character,
	weapon models.InventoryItem,
	profile models.AttackProfile,
	mode models.RollMode,
	opts AttackOptions,
) bool {
	if !opts.SneakAttackAvailable || attacker.SneakAttackDice() == 0 || weapon.Weapon == nil {
		return false
	}
	if !weapon.Weapon.HasProperty(models.PropertyFinesse) && profile.RangeNormal == 0 {
		return false
	}
	switch {
	case mode == models.RollAdvantage:
		return true
	case opts.AllyBesideTarget && mode != models.RollDisadvantage:
		return true
	}
	return false
}

// offHandExpression is the damage of two-weapon fighting's bonus attack: the
// weapon's dice, with no positive ability modifier.
func offHandExpression(attacker *models.Character, profile models.AttackProfile) string {
	bonus := profile.DamageBonus
	if ability := attacker.AbilityModifier(profile.Ability); ability > 0 {
		bonus -= ability
	}
	switch {
	case bonus > 0:
		return fmt.Sprintf("%s+%d", profile.DamageDice, bonus)
	case bonus < 0:
		return fmt.Sprintf("%s%d", profile.DamageDice, bonus)
	default:
		return profile.DamageDice
	}
}

type weaponRoll struct {
	expression string
	sneak      bool
}

// applyWeaponDamage rolls every damage expression an attack deals and applies
// them to the target as one instance.
//
// One instance matters twice: resistance halves the total rather than each
// part (3 and 3 resisted is 3, not 2), and damage taken while down adds death
// save failures per instance, not per die expression.
func (e *Engine) applyWeaponDamage(
	target *models.Combatant,
	rolls []weaponRoll,
	damageType models.DamageType,
	critical bool,
) (*DamageResult, int, error) {
	result := &DamageResult{Type: damageType, Critical: critical}
	var expressions []string
	sneak := 0

	for _, r := range rolls {
		rolled, err := e.roller.RollDamage(r.expression, critical)
		if err != nil {
			return nil, 0, err
		}
		expressions = append(expressions, rolled.Expression.String())
		result.Rolls = append(result.Rolls, rolled.Rolls...)
		result.Modifier += rolled.Modifier
		result.Rolled += rolled.Total
		if r.sneak {
			sneak += rolled.Total
		}
	}

	result.Expression = strings.Join(expressions, " + ")
	result.Affinity = target.AffinityTo(damageType)
	result.Dealt = target.TakeDamage(result.Rolled, damageType, critical)
	return result, sneak, nil
}

// MonsterAttack resolves a monster's attack action against a combatant.
// The attacker is a Combatant rather than a Monster because conditions live on
// the combatant: a statblock cannot tell you the creature is webbed. Before
// this took one, every condition rule applied to the party and to nobody else.
func (e *Engine) MonsterAttack(
	attacker *models.Combatant,
	action models.MonsterAction,
	target *models.Combatant,
	situational models.RollMode,
) (AttackResult, error) {
	return e.MonsterAttackWith(attacker, action, target, MonsterAttackOptions{Situational: situational})
}

// MonsterAttackWith resolves a monster's attack under stated circumstances,
// including whatever its hit imposes beyond damage.
//
// The rider used to be prose in the action's description, and prose is never
// rolled: no wolf ever knocked anyone down.
func (e *Engine) MonsterAttackWith(
	attacker *models.Combatant,
	action models.MonsterAction,
	target *models.Combatant,
	opts MonsterAttackOptions,
) (AttackResult, error) {
	if action.AttackBonus == nil {
		return AttackResult{}, models.Invalid("action %q is not an attack", action.Name)
	}
	// Checked before the first die: a rider that cannot be resolved must not
	// leave half an attack behind.
	if action.SaveCondition != "" && opts.TargetSave == nil {
		return AttackResult{}, models.Invalid("resolving %s needs %s's %s saving throw, and none was given",
			action.Name, target.Name, action.SaveAbility)
	}
	situational := opts.Situational

	// A monster action carries a reach or a range; anything with a range is a
	// ranged attack and so cannot land an automatic critical.
	melee := action.RangeNormal == 0
	reach := action.ReachFeet
	if reach == 0 {
		reach = 5
	}
	close := melee && reach <= 5

	mode := attacker.AttackerMode().
		Combine(target.DefenderAttackMode(melee)).
		Combine(situational)

	roll := e.roller.D20(*action.AttackBonus, mode)
	outcome := models.ResolveAttack(roll, target.ArmorClass, models.NaturalCrit)
	outcome = upgradeToCritical(outcome, target, close)

	result := AttackResult{
		Attacker: attacker.Name, Target: target.Name, Weapon: action.Name,
		AttackBonus: *action.AttackBonus, Roll: roll,
		TargetAC: target.ArmorClass, CritRange: models.NaturalCrit,
		Outcome: outcome,
	}

	if outcome.Hit() && action.DamageDice != "" {
		damage, err := e.applyDamage(target, action.DamageDice, action.DamageType,
			outcome == models.AttackCritical)
		if err != nil {
			return AttackResult{}, err
		}
		result.Damage = damage
	}

	// A corpse is not tripped.
	if outcome.Hit() && target.Status != models.CombatantDead {
		result.Rider = e.monsterRider(attacker, action, target, opts)
	}

	result.TargetStatus = target.Status
	result.TargetHP = target.HitPoints
	return result, nil
}

// reachOf reports whether an attack is a melee attack, and whether it is made
// from within five feet.
//
// The distinction matters twice: prone grants advantage in melee and imposes
// disadvantage at range, and an automatic critical against a helpless creature
// needs the attacker close enough to place the blow -- a reach weapon at ten
// feet does not qualify, nor does an arrow.
func reachOf(profile models.AttackProfile) (melee, withinFiveFeet bool) {
	if profile.RangeNormal > 0 {
		return false, false
	}
	reach := profile.Reach
	if reach == 0 {
		reach = 5
	}
	return true, reach <= 5
}

// upgradeToCritical turns a hit on a helpless creature into a critical.
//
// Only a hit: a natural 1 still misses, because an automatic critical is a
// rule about hits and not about everything.
func upgradeToCritical(outcome models.AttackOutcome, target *models.Combatant, withinFiveFeet bool) models.AttackOutcome {
	if outcome == models.AttackHit && target.AutoCriticalOnHit(withinFiveFeet) {
		return models.AttackCritical
	}
	return outcome
}

// applyDamage rolls damage and hands it to the target, recording both what was
// rolled and what was actually dealt.
func (e *Engine) applyDamage(
	target *models.Combatant,
	expression string,
	damageType models.DamageType,
	critical bool,
) (*DamageResult, error) {
	rolled, err := e.roller.RollDamage(expression, critical)
	if err != nil {
		return nil, err
	}

	affinity := target.AffinityTo(damageType)
	dealt := target.TakeDamage(rolled.Total, damageType, critical)

	return &DamageResult{
		Expression: rolled.Expression.String(),
		Rolls:      rolled.Rolls,
		Modifier:   rolled.Modifier,
		Rolled:     rolled.Total,
		Type:       damageType,
		Critical:   critical,
		Affinity:   affinity,
		Dealt:      dealt,
	}, nil
}

// ---------------------------------------------------------------------------

func formatRolls(r models.D20Result) string {
	parts := make([]string, len(r.Rolls))
	for i, roll := range r.Rolls {
		parts[i] = strconv.Itoa(roll)
	}
	joined := strings.Join(parts, ", ")
	if len(r.Rolls) > 1 {
		return fmt.Sprintf("%s keeping %d", joined, r.Natural)
	}
	return joined
}

func withSign(n int) string {
	if n >= 0 {
		return "+" + strconv.Itoa(n)
	}
	return strconv.Itoa(n)
}

func coverText(c models.Cover) string {
	if c == models.CoverNone {
		return "none"
	}
	return string(c)
}

func boolText(b bool) string {
	if b {
		return "yes"
	}
	return "no"
}

func abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}
