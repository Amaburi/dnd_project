package rules

import (
	"fmt"
	"strings"

	"github.com/dnd-campaign/manager/internal/domain/models"
)

// ContestResult is a grapple or shove: two checks, and whether the attacker won.
type ContestResult struct {
	Kind     string `json:"kind"` // grapple, shove_prone, shove_away
	Attacker string `json:"attacker"`
	Target   string `json:"target"`

	AttackerCheck CheckResult  `json:"attacker_check"`
	TargetCheck   *CheckResult `json:"target_check,omitempty"`

	// TargetSkill is whichever of Athletics and Acrobatics the target resisted
	// with. The rules let the target choose, and a target chooses the better.
	TargetSkill models.Skill `json:"target_skill,omitempty"`

	Succeeded bool `json:"succeeded"`

	// Automatic marks a grapple on an incapacitated creature, which succeeds
	// without a contest.
	Automatic bool `json:"automatic,omitempty"`

	Condition        models.Condition `json:"condition,omitempty"`
	ConditionApplied bool             `json:"condition_applied,omitempty"`
	Pushed           bool             `json:"pushed,omitempty"`

	TargetStatus models.CombatantStatus `json:"target_status"`
}

// Summary is the sentence the narration must not contradict.
func (r ContestResult) Summary() string {
	verb := map[string]string{
		"grapple":     "grapple",
		"shove_prone": "knock prone",
		"shove_away":  "shove away",
	}[r.Kind]

	if r.Automatic {
		return fmt.Sprintf("%s grapples %s, who is in no state to resist", r.Attacker, r.Target)
	}
	if !r.Succeeded {
		return fmt.Sprintf("%s tries to %s %s and fails (%d against %d)",
			r.Attacker, verb, r.Target, r.AttackerCheck.Roll.Total, r.targetTotal())
	}

	text := fmt.Sprintf("%s manages to %s %s (%d against %d)",
		r.Attacker, verb, r.Target, r.AttackerCheck.Roll.Total, r.targetTotal())
	if r.Condition != "" && !r.ConditionApplied {
		text += fmt.Sprintf(", but %s is immune to being %s", r.Target, r.Condition)
	}
	return text
}

func (r ContestResult) targetTotal() int {
	if r.TargetCheck == nil {
		return 0
	}
	return r.TargetCheck.Roll.Total
}

// Facts is the complete set of values a narration prompt may reference.
func (r ContestResult) Facts() map[string]string {
	check := r.AttackerCheck.Facts()
	// An automatic grapple rolled nothing, and a natural 0 would read as a roll.
	if r.Automatic {
		check["natural"], check["all_rolls"], check["total"] = "none", "none", "none"
	}
	check["actor"] = r.Attacker
	check["target"] = r.Target
	check["contest"] = r.Kind
	check["outcome"] = map[bool]string{true: "success", false: "failure"}[r.Succeeded]
	check["fact_summary"] = r.Summary()
	return check
}

// Grapple is PHB's special melee attack to seize a creature.
//
// A Strength (Athletics) check contested by the target's Strength (Athletics)
// or Dexterity (Acrobatics). The target must be no more than one size larger,
// and an incapacitated target is grappled without a contest. A tie leaves
// things as they were, which means the grappler did not win.
//
// Not modelled: needing a free hand, and being within reach -- nothing here
// knows what a character is holding in which hand, or where anyone stands.
func (e *Engine) Grapple(
	attacker *models.Character,
	grapplerID string,
	target *models.Combatant,
	targetSize models.CreatureSize,
	targetAthletics, targetAcrobatics int,
) (ContestResult, error) {
	if err := checkContestSize(attacker, target, targetSize); err != nil {
		return ContestResult{}, err
	}

	result := ContestResult{
		Kind: "grapple", Attacker: attacker.Name, Target: target.Name,
		Condition: models.ConditionGrappled,
	}

	if ok, _ := target.CanAct(); !ok && target.Status != models.CombatantDead {
		result.Succeeded, result.Automatic = true, true
		result.AttackerCheck = CheckResult{Kind: KindSkillCheck, Actor: attacker.Name,
			Ability: models.AbilityStrength, Skill: models.SkillAthletics, Outcome: models.OutcomeSuccess}
	} else {
		e.contest(attacker, target, targetAthletics, targetAcrobatics, &result)
	}

	// The grapple remembers who holds it: it ends when they cannot, and the
	// creature escapes by contesting them.
	if result.Succeeded {
		result.ConditionApplied = target.AddEffect(models.ConditionEffect{
			Condition: models.ConditionGrappled, Source: models.GrappleSource,
			SourceID: grapplerID, EscapeGrapple: true,
		})
	}
	result.TargetStatus = target.Status
	return result, nil
}

// Shove is PHB's special melee attack to knock a creature prone or push it
// 5 feet away. Same contest and size limit as a grapple, without the automatic
// success against the incapacitated.
func (e *Engine) Shove(
	attacker *models.Character,
	target *models.Combatant,
	targetSize models.CreatureSize,
	targetAthletics, targetAcrobatics int,
	knockProne bool,
) (ContestResult, error) {
	if err := checkContestSize(attacker, target, targetSize); err != nil {
		return ContestResult{}, err
	}

	result := ContestResult{Kind: "shove_away", Attacker: attacker.Name, Target: target.Name}
	if knockProne {
		result.Kind, result.Condition = "shove_prone", models.ConditionProne
	}

	e.contest(attacker, target, targetAthletics, targetAcrobatics, &result)

	if result.Succeeded {
		if knockProne {
			applied, err := e.ApplyCondition(target, models.ConditionProne)
			if err != nil {
				return ContestResult{}, err
			}
			result.ConditionApplied = applied
		} else {
			result.Pushed = true
		}
	}
	result.TargetStatus = target.Status
	return result, nil
}

// contest rolls both sides and decides the winner. Ties go to the defender.
func (e *Engine) contest(
	attacker *models.Character,
	target *models.Combatant,
	targetAthletics, targetAcrobatics int,
	result *ContestResult,
) {
	attackerModifier := attacker.SkillModifier(models.SkillAthletics)
	attackerMode := attacker.SkillRollMode(models.SkillAthletics)
	attackerRoll := e.roller.D20(attackerModifier, attackerMode)

	skill, modifier, ability := models.SkillAthletics, targetAthletics, models.AbilityStrength
	if targetAcrobatics > targetAthletics {
		skill, modifier, ability = models.SkillAcrobatics, targetAcrobatics, models.AbilityDexterity
	}
	targetRoll := e.roller.D20(modifier, target.CheckMode())

	result.TargetSkill = skill
	result.Succeeded = attackerRoll.Total > targetRoll.Total
	result.AttackerCheck = CheckResult{
		Kind: KindSkillCheck, Actor: attacker.Name,
		Ability: models.AbilityStrength, Skill: models.SkillAthletics,
		Modifier: attackerModifier, Roll: attackerRoll, DC: targetRoll.Total,
		Outcome: map[bool]models.CheckOutcome{true: models.OutcomeSuccess, false: models.OutcomeFailure}[result.Succeeded],
		Margin:  attackerRoll.Total - targetRoll.Total,
	}
	result.TargetCheck = &CheckResult{
		Kind: KindSkillCheck, Actor: target.Name, Ability: ability, Skill: skill,
		Modifier: modifier, Roll: targetRoll, DC: attackerRoll.Total,
		Outcome: map[bool]models.CheckOutcome{true: models.OutcomeFailure, false: models.OutcomeSuccess}[result.Succeeded],
		Margin:  targetRoll.Total - attackerRoll.Total,
	}
}

func checkContestSize(attacker *models.Character, target *models.Combatant, targetSize models.CreatureSize) error {
	if targetSize == "" {
		return nil
	}
	if targetSize.Rank()-attacker.Size().Rank() > 1 {
		return models.Invalid("%s is too large for %s to grapple or shove: the target may be at most one size larger",
			target.Name, attacker.Name)
	}
	return nil
}

// MonsterOpportunityAttack is a monster's reaction to a creature leaving its
// reach: one melee attack, spending the reaction.
//
// It uses the monster's first melee attack. An opportunity attack is a melee
// attack by definition, so a bow is not an option, and a creature with no melee
// attack takes none -- and keeps its reaction.
func (e *Engine) MonsterOpportunityAttack(
	reactor *models.Combatant,
	statblock *models.Monster,
	target *models.Combatant,
) (AttackResult, error) {
	return e.MonsterOpportunityAttackWith(reactor, statblock, target, MonsterAttackOptions{})
}

// MonsterOpportunityAttackWith is MonsterOpportunityAttack under stated
// circumstances. The bite a wolf takes as a reaction trips as well as any other.
func (e *Engine) MonsterOpportunityAttackWith(
	reactor *models.Combatant,
	statblock *models.Monster,
	target *models.Combatant,
	opts MonsterAttackOptions,
) (AttackResult, error) {
	if ok, reason := reactor.CanSpend(models.CostReaction); !ok {
		return AttackResult{}, models.Invalid("%s", reason)
	}

	var melee *models.MonsterAction
	for i := range statblock.Actions {
		a := statblock.Actions[i]
		if a.AttackBonus != nil && a.RangeNormal == 0 && !a.IsMultiattack() {
			melee = &a
			break
		}
	}
	if melee == nil {
		return AttackResult{}, models.Invalid("%s has no melee attack to make an opportunity attack with", reactor.Name)
	}
	// Refused before the reaction is spent, not after.
	if melee.SaveCondition != "" && opts.TargetSave == nil {
		return AttackResult{}, models.Invalid("resolving %s needs %s's %s saving throw, and none was given",
			melee.Name, target.Name, melee.SaveAbility)
	}

	if _, err := reactor.Spend(models.CostReaction); err != nil {
		return AttackResult{}, err
	}
	return e.MonsterAttackWith(reactor, *melee, target, opts)
}

// CharacterOpportunityAttack is a character's reaction to a creature leaving
// their reach: one melee weapon attack, spending the reaction.
//
// Sneak Attack is allowed on it if the rogue has not used it this turn -- it is
// once per turn, and the monster's turn is a different turn from the rogue's.
func (e *Engine) CharacterOpportunityAttack(
	attacker *models.Character,
	reactor *models.Combatant,
	weapon models.InventoryItem,
	target *models.Combatant,
	opts AttackOptions,
) (AttackResult, error) {
	if weapon.Weapon == nil || weapon.Weapon.RangeNormal > 0 {
		return AttackResult{}, models.Invalid(
			"an opportunity attack is a melee attack; %s is not a melee weapon", weapon.Name)
	}
	if ok, reason := reactor.CanSpend(models.CostReaction); !ok {
		return AttackResult{}, models.Invalid("%s", reason)
	}
	if _, err := reactor.Spend(models.CostReaction); err != nil {
		return AttackResult{}, err
	}
	opts.OffHand = false
	return e.WeaponAttackWith(attacker, weapon, target, opts)
}

// weaponLabel renders what an attack was made with for a result that mixes
// several, such as a multiattack.
func weaponLabel(names []string) string {
	return strings.Join(names, ", ")
}
