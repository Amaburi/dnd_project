package rules

import (
	"fmt"
	"strconv"

	"github.com/dnd-campaign/manager/internal/domain/models"
)

// ItemUseResult is what using one item came to.
type ItemUseResult struct {
	User   string `json:"user"`
	Item   string `json:"item"`
	Target string `json:"target"`

	// Healing is what was actually restored, which is not what the dice showed
	// once the target is near their maximum.
	Healing int `json:"healing,omitempty"`

	// Consumed reports an item the use spent, so the caller takes it off the
	// sheet. A use the engine refuses spends nothing.
	Consumed bool `json:"consumed"`

	TargetHP     models.HitPoints       `json:"target_hit_points"`
	TargetStatus models.CombatantStatus `json:"target_status"`
}

// Summary is the sentence the narration must not contradict.
func (r ItemUseResult) Summary() string {
	text := fmt.Sprintf("%s uses %s", r.User, r.Item)
	if r.Target != "" && r.Target != r.User {
		text += " on " + r.Target
	}
	if r.Healing > 0 {
		text += fmt.Sprintf(", restoring %d hit points", r.Healing)
	}
	if r.TargetStatus == models.CombatantActive && r.Healing > 0 {
		text += fmt.Sprintf(" (%s is at %d of %d)", r.Target, r.TargetHP.Current, r.TargetHP.Maximum)
	}
	return text
}

// Facts is the complete set of values a narration prompt may reference.
func (r ItemUseResult) Facts() map[string]string {
	return map[string]string{
		"user":          r.User,
		"item":          r.Item,
		"target":        orUnknown(r.Target),
		"healing":       strconv.Itoa(r.Healing),
		"consumed":      boolText(r.Consumed),
		"target_hp":     fmt.Sprintf("%d/%d", r.TargetHP.Current, r.TargetHP.Maximum),
		"target_status": string(r.TargetStatus),
		"fact_summary":  r.Summary(),
	}
}

// UseItem drinks a potion, or applies anything else with numbers behind it.
//
// An item with nothing to roll is refused rather than resolved: a torch, a rope
// and an antitoxin are the narrator's business, and inventing an effect for them
// is exactly what the two-call design exists to prevent.
func (e *Engine) UseItem(user *models.Character, item models.InventoryItem, target *models.Combatant) (ItemUseResult, error) {
	effect, known := item.Effect()
	if !known || !effect.Resolvable() {
		return ItemUseResult{}, models.Invalid("there is nothing to roll for %s; describe what it does instead", item.Name)
	}
	if item.Quantity < 1 {
		return ItemUseResult{}, models.Invalid("%s has no %s left", user.Name, item.Name)
	}
	if target == nil {
		return ItemUseResult{}, models.Invalid("%s needs someone to use it on", item.Name)
	}
	if target.Status == models.CombatantDead {
		return ItemUseResult{}, models.Invalid("%s is dead; %s does nothing for them", target.Name, item.Name)
	}

	result := ItemUseResult{User: user.Name, Item: item.Name, Target: target.Name, Consumed: true}

	if !effect.Healing.IsZero() {
		rolled, err := e.roller.RollDamage(effect.Healing.String(), false)
		if err != nil {
			return ItemUseResult{}, err
		}
		// Report what was restored rather than what was rolled: healing stops
		// at the maximum.
		before := target.HitPoints.Current
		if err := e.Heal(target, rolled.Total); err != nil {
			return ItemUseResult{}, err
		}
		result.Healing = target.HitPoints.Current - before
	}

	result.TargetHP, result.TargetStatus = target.HitPoints, target.Status
	return result, nil
}
