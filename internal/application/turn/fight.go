package turn

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/dnd-campaign/manager/internal/domain/combat"
	"github.com/dnd-campaign/manager/internal/domain/models"
	"github.com/dnd-campaign/manager/internal/domain/rules"
)

// fight is the encounter a turn happens inside, when there is one.
//
// It exists because the player's turn and the monster's turn used to be two
// systems that shared nothing but source documents. The action endpoint never
// asked whose turn it was, never spent an action, and applied conditions to a
// throwaway copy of the monster -- so a goblin held by Hold Person acted
// normally on its own turn, because the encounter never heard about it.
//
// The authority rule, stated once:
//
//   - hit points belong to the source document (the monster, the sheet)
//   - conditions, the action economy and legendary uses belong to the
//     encounter's combatant
//
// A nil *fight is a turn outside any encounter. Every method is nil-safe, so
// exploring a room needs no branch at every call site and has no economy.
type fight struct {
	encounter *models.CombatEncounter
	tracker   *combat.Tracker
	actor     *models.Combatant
}

// loadFight finds the encounter the character is fighting in.
//
// A character who is not a combatant in the active encounter is outside it: a
// party member in the next room is not bound by the goblins' initiative order.
func (s *Service) loadFight(ctx context.Context, req *Request, actor *models.Character) (*fight, error) {
	if s.Encounters == nil {
		return nil, nil
	}
	encounter, err := s.Encounters.GetActiveEncounter(ctx, req.CampaignID)
	if err != nil || encounter == nil {
		return nil, err
	}
	tracker := combat.NewTracker(encounter)
	if tracker.Phase() != models.PhaseActive {
		return nil, nil
	}

	for i := range encounter.Combatants {
		c := &encounter.Combatants[i]
		if c.SourceType != models.SourceCharacter || c.SourceID != actor.CharacterID {
			continue
		}
		// The sheet is authoritative for hit points; the combatant for the
		// conditions the fight imposed. The character is judged by both.
		c.SyncHitPoints(actor.CombatStats.HitPoints)
		actor.Conditions = unionConditions(actor.Conditions, c.Conditions)
		return &fight{encounter: encounter, tracker: tracker, actor: c}, nil
	}
	return nil, nil
}

func unionConditions(a, b []models.Condition) []models.Condition {
	out := append([]models.Condition(nil), a...)
	for _, c := range b {
		found := false
		for _, held := range out {
			if held == c {
				found = true
				break
			}
		}
		if !found {
			out = append(out, c)
		}
	}
	return out
}

// actorID is the acting character's combatant id, or their character id
// outside a fight -- what an effect they impose records as its source.
func (f *fight) actorID(actor *models.Character) string {
	if f == nil {
		return actor.CharacterID
	}
	return f.actor.CombatantID
}

func (f *fight) now() models.TurnStamp {
	if f == nil {
		return models.TurnStamp{}
	}
	return f.encounter.CombatState.Stamp()
}

// combatant is the encounter's own copy of a source, or nil if it is not in
// the fight.
func (f *fight) combatant(sourceID string) *models.Combatant {
	if f == nil {
		return nil
	}
	for i := range f.encounter.Combatants {
		if f.encounter.Combatants[i].SourceID == sourceID {
			return &f.encounter.Combatants[i]
		}
	}
	return nil
}

// isOut reports a source that is in the fight and no longer part of it.
func (f *fight) isOut(sourceID string) bool {
	c := f.combatant(sourceID)
	return c != nil && c.IsOut()
}

// target is the combatant a monster should be resolved as: the encounter's
// own when it is fighting, so conditions and legendary uses persist, and a
// throwaway otherwise. Either way its hit points come from the statblock.
func (f *fight) target(monster *models.Monster) *models.Combatant {
	if c := f.combatant(monster.MonsterID); c != nil {
		c.SyncHitPoints(monster.HitPoints)
		// An encounter saved before creature types were recorded learns them
		// here, so Hold Person refuses its wolves too.
		if c.CreatureType == "" {
			c.CreatureType = monster.Type
		}
		return c
	}
	throwaway := monster.ToCombatant(monster.MonsterID)
	throwaway.HitPoints = monster.HitPoints
	return &throwaway
}

// ally is the same for a party member.
func (f *fight) ally(character *models.Character) *models.Combatant {
	if c := f.combatant(character.CharacterID); c != nil {
		c.SyncHitPoints(character.CombatStats.HitPoints)
		return c
	}
	// Outside the fight the sheet is all there is, so the throwaway derives its
	// state from it: a character at 0 hit points is dying, and a dead one is
	// beyond a potion.
	throwaway := character.ToCombatant(character.CharacterID)
	throwaway.SyncHitPoints(character.CombatStats.HitPoints)
	if character.IsDead() {
		throwaway.Status = models.CombatantDead
	}
	return &throwaway
}

// persistVitals writes a combatant's hit points and death saves back to the
// sheet they came from, and keeps the in-memory sheet in step.
func (s *Service) persistVitals(ctx context.Context, campaignID string, c *models.Character, from *models.Combatant) error {
	c.CombatStats.HitPoints = from.HitPoints
	c.CombatStats.DeathSaves = from.DeathSaves
	return s.characters.UpdateVitals(ctx, campaignID, c.CharacterID, from.HitPoints, from.DeathSaves)
}

// costOf is what an intent spends in a fight.
func costOf(actor *models.Character, intent models.Intent, def *models.SpellDefinition, f *fight) models.ActionCost {
	switch intent.Action {
	case models.IntentAttack:
		if intent.Maneuver == models.ManeuverOffHand {
			return models.CostBonusAction
		}
		return models.CostAction
	case models.IntentCastSpell:
		if def == nil {
			return models.CostAction
		}
		return def.CastingCost()
	case models.IntentCombatAction:
		return combatActionCost(actor, intent.CombatAction, f)
	case models.IntentMove:
		return models.CostMovement
	case models.IntentSkillCheck, models.IntentUseItem:
		// The Search, Hide and Use an Object actions all cost the action.
		return models.CostAction
	case models.IntentInteract:
		switch intent.Interaction {
		case models.InteractSearch, models.InteractUnlock, models.InteractBreak:
			return models.CostAction
		}
		return models.CostObject
	}
	// Talking, saving throws, and anything with no mechanical weight are free.
	return models.CostFree
}

// combatActionCost prefers a rogue's bonus action for Dash and Disengage.
// Cunning Action is strictly better when the bonus action is free: it keeps the
// action for an attack.
func combatActionCost(actor *models.Character, kind models.CombatActionKind, f *fight) models.ActionCost {
	if kind == models.CombatStandUp {
		return models.CostMovement
	}
	if (kind == models.CombatDash || kind == models.CombatDisengage) && actor.HasCunningAction() {
		if f == nil {
			return models.CostBonusAction
		}
		if ok, _ := f.actor.CanSpend(models.CostBonusAction); ok {
			return models.CostBonusAction
		}
	}
	return models.CostAction
}

// gate reports why the intent cannot happen now, or "" if it can.
//
// It checks and spends nothing: a refusal must not cost the action, and neither
// must a turn the engine goes on to refuse for its own reasons (no slots, no
// target). Spending happens after resolution, in commit.
func (f *fight) gate(actor *models.Character, intent models.Intent, def *models.SpellDefinition) string {
	if f == nil {
		return ""
	}

	// Action Surge costs nothing, which is why it is checked before the free
	// path: it still only happens on your own turn, once, with a use left.
	if intent.Action == models.IntentCombatAction && intent.CombatAction == models.CombatActionSurge {
		if current, ok := f.tracker.Current(); ok && current.CombatantID != f.actor.CombatantID {
			return fmt.Sprintf("It is %s's turn, not %s's.", current.Name, actor.Name)
		}
		if ok, reason := f.actor.CanAct(); !ok {
			return reason
		}
		if actor.ActionSurgeRemaining() == 0 {
			if actor.ActionSurgeUses() == 0 {
				return fmt.Sprintf("%s has no Action Surge", actor.Name)
			}
			return fmt.Sprintf("%s has used Action Surge and needs a short rest", actor.Name)
		}
		if !f.actor.CanActionSurge(f.now()) {
			return "Action Surge can be used only once on a turn"
		}
		return ""
	}

	cost := costOf(actor, intent, def, f)
	if cost == models.CostFree {
		return ""
	}

	// Everything but a reaction happens on your own turn.
	if cost != models.CostReaction {
		if current, ok := f.tracker.Current(); ok && current.CombatantID != f.actor.CombatantID {
			return fmt.Sprintf("It is %s's turn, not %s's. Wait for your turn, or do something that costs nothing.",
				current.Name, actor.Name)
		}
	}

	switch intent.Action {
	case models.IntentAttack:
		if intent.Maneuver == models.ManeuverOffHand {
			if weapon, err := weaponFor(actor, intent.Weapon); err == nil {
				if ok, reason := f.actor.CanOffHandAttack(weapon); !ok {
					return reason
				}
			}
			return ""
		}
		if f.actor.AttacksRemaining > 0 {
			if ok, reason := f.actor.CanAct(); !ok {
				return reason
			}
			return ""
		}
		if ok, reason := f.actor.CanSpend(models.CostAction); !ok {
			return reason
		}

	case models.IntentCastSpell:
		if def != nil {
			if ok, reason := f.actor.CanCastSpell(*def, f.now()); !ok {
				return reason
			}
			return ""
		}
		fallthrough

	default:
		if ok, reason := f.actor.CanSpend(cost); !ok {
			return reason
		}
	}
	return ""
}

// spendAttack takes one attack of the Attack action, or the bonus action for an
// off-hand attack, and records Sneak Attack if the hit used it.
func (f *fight) spendAttack(actor *models.Character, intent models.Intent, weapon models.InventoryItem, attack *rules.AttackResult) error {
	if f == nil {
		return nil
	}
	if intent.Maneuver == models.ManeuverOffHand {
		if _, err := f.actor.Spend(models.CostBonusAction); err != nil {
			return err
		}
	} else {
		lightMelee := weapon.Weapon != nil && weapon.Weapon.HasProperty(models.PropertyLight) && weapon.Weapon.RangeNormal == 0
		if err := f.actor.SpendAttack(actor.AttacksPerAction(), weapon.ItemID, lightMelee); err != nil {
			return err
		}
	}
	if attack != nil && attack.SneakAttack {
		f.actor.UseSneakAttack(f.now())
	}
	return nil
}

// spendCast takes a spell's casting time and records it for the bonus action
// spell rule.
func (f *fight) spendCast(def models.SpellDefinition) error {
	if f == nil {
		return nil
	}
	if _, err := f.actor.Spend(def.CastingCost()); err != nil {
		return err
	}
	f.actor.RecordSpellCast(def, f.now())
	return nil
}

// spend takes a plain cost.
func (f *fight) spend(cost models.ActionCost) error {
	if f == nil || cost == models.CostFree || cost == models.CostMovement {
		return nil
	}
	_, err := f.actor.Spend(cost)
	return err
}

// commit saves the encounter.
//
// It runs straight after the economy is spent and before anything is narrated:
// damage has already been written to the statblock by then, so a narration
// failure that also lost the spent action would let the player swing again at
// a monster that already took the hit.
func (s *Service) commit(ctx context.Context, req *Request, f *fight) error {
	if f == nil || s.Encounters == nil {
		return nil
	}
	// A grappler dropped by an opportunity attack mid-move lets go before the
	// fight is written down.
	f.encounter.SweepEffects()
	return s.Encounters.SaveEncounterState(ctx, req.CampaignID, f.encounter)
}

// resolveCombatAction takes Dash, Disengage or Dodge.
func (s *Service) resolveCombatAction(actor *models.Character, intent models.Intent, f *fight) (models.ActionCost, string) {
	if f == nil {
		// Outside a fight these are just things a character does.
		return models.CostFree, ""
	}

	if intent.CombatAction == models.CombatActionSurge {
		if err := actor.SpendActionSurge(); err != nil {
			return "", err.Error()
		}
		f.actor.UseActionSurge(f.now())
		return models.CostFree, ""
	}

	if intent.CombatAction == models.CombatStandUp {
		if refusal := f.standUp(actor); refusal != "" {
			return "", refusal
		}
		return models.CostMovement, ""
	}

	cost := combatActionCost(actor, intent.CombatAction, f)
	if _, err := f.actor.Spend(cost); err != nil {
		return "", err.Error()
	}
	switch intent.CombatAction {
	case models.CombatDash:
		f.actor.MovementRemaining += f.actor.Speed
	case models.CombatDisengage:
		f.actor.Disengaged = true
	case models.CombatDodge:
		f.actor.Dodging = true
	}
	return cost, ""
}

// resolveMove spends movement and lets every monster whose reach the character
// leaves take its opportunity attack.
//
// The monster is the DM's to play, and a creature able to punish a retreat does.
// Who is left behind is declared by the player's sentence, not measured: nothing
// here models where anyone stands.
func (s *Service) resolveMove(
	ctx context.Context,
	req *Request,
	actor *models.Character,
	intent models.Intent,
	f *fight,
	byName map[string]*models.Monster,
) ([]rules.AttackResult, string, error) {
	if f == nil {
		return nil, "", nil
	}

	if intent.Feet > 0 {
		if err := s.engine.Move(f.actor, intent.Feet); err != nil {
			return nil, err.Error(), nil
		}
	} else if ok, reason := f.actor.CanMove(); !ok {
		return nil, reason, nil
	}

	// Disengage exists to stop exactly this.
	if f.actor.Disengaged {
		return nil, "", nil
	}

	var attacks []rules.AttackResult
	for _, name := range intent.Leaving {
		monster, ok := byName[strings.ToLower(name)]
		if !ok {
			continue
		}
		reactor := f.combatant(monster.MonsterID)
		if reactor == nil || reactor.IsOut() {
			continue
		}
		reactor.SyncHitPoints(monster.HitPoints)

		// No reaction left, or no melee attack to make: no opportunity attack.
		// That is the rules declining, not an error.
		// The character resists a rider -- a wolf's trip -- from their own sheet.
		attack, err := s.engine.MonsterOpportunityAttackWith(reactor, monster, f.actor, rules.MonsterAttackOptions{
			TargetSave: actor.SavingThrowModifier, Now: f.now(),
		})
		if err != nil {
			continue
		}
		attacks = append(attacks, attack)
		actor.Conditions = unionConditions(actor.Conditions, f.actor.Conditions)

		// Dropped mid-retreat, the move is over.
		if f.actor.IsDown() {
			break
		}
	}

	if len(attacks) > 0 {
		if err := s.persistVitals(ctx, req.CampaignID, actor, f.actor); err != nil {
			return nil, "", err
		}
	}
	return attacks, "", nil
}

// standUp gets a prone character to their feet in the fight, and out of the
// prone the character's own checks read for the rest of the turn.
//
// Outside a fight there is no speed to spend and nothing to refuse.
func (f *fight) standUp(actor *models.Character) string {
	if f == nil {
		return ""
	}
	if err := f.actor.StandUp(); err != nil {
		return err.Error()
	}
	kept := actor.Conditions[:0:0]
	for _, c := range actor.Conditions {
		if c != models.ConditionProne {
			kept = append(kept, c)
		}
	}
	actor.Conditions = kept
	return ""
}

// resolveEscape spends the character's action breaking free of whatever holds
// them fastest: a web or vines before a grapple.
func (s *Service) resolveEscape(
	ctx context.Context,
	req *Request,
	actor *models.Character,
	f *fight,
	byName map[string]*models.Monster,
	party map[string]*models.Character,
) (*rules.EscapeResult, string, error) {
	held := f.actor.Escapable()
	if len(held) == 0 {
		return nil, fmt.Sprintf("%s is not grappled or restrained by anything they can break free of.", actor.Name), nil
	}
	effect := held[0]

	// A grapple with no printed escape DC is a contest against whoever holds it.
	var holder *rules.Holder
	if effect.EscapeGrapple && effect.DC <= 0 {
		if grappler := f.encounter.Combatant(effect.SourceID); grappler != nil {
			for _, m := range byName {
				if m.MonsterID == grappler.SourceID {
					h := rules.MonsterHolder(m, grappler)
					holder = &h
				}
			}
			for _, c := range party {
				if c.CharacterID == grappler.SourceID {
					h := rules.CharacterHolder(c)
					holder = &h
				}
			}
		}
	}

	escape, err := s.engine.Escape(f.actor, effect, rules.CharacterEscapee(actor), holder)
	if err != nil {
		if errors.Is(err, models.ErrValidation) {
			return nil, err.Error(), nil
		}
		return nil, "", err
	}
	if _, err := f.actor.Spend(models.CostAction); err != nil {
		return nil, "", err
	}
	return &escape, "", nil
}

// resolveManeuver grapples or shoves.
func (s *Service) resolveManeuver(
	req *Request,
	actor *models.Character,
	intent models.Intent,
	f *fight,
	byName map[string]*models.Monster,
) (*rules.ContestResult, *models.Monster, error) {
	monster, ok := byName[strings.ToLower(intent.Target)]
	if !ok {
		return nil, nil, models.Invalid("%q is not a creature in this campaign", intent.Target)
	}
	target := f.target(monster)

	athletics := monster.CheckModifier(models.SkillAthletics)
	acrobatics := monster.CheckModifier(models.SkillAcrobatics)

	var (
		contest rules.ContestResult
		err     error
	)
	switch intent.Maneuver {
	case models.ManeuverGrapple:
		contest, err = s.engine.Grapple(actor, f.actorID(actor), target, monster.Size, athletics, acrobatics)
	case models.ManeuverShoveProne:
		contest, err = s.engine.Shove(actor, target, monster.Size, athletics, acrobatics, true)
	default:
		contest, err = s.engine.Shove(actor, target, monster.Size, athletics, acrobatics, false)
	}
	if err != nil {
		return nil, nil, err
	}
	return &contest, monster, nil
}

// partyMembers maps the names of characters a spell may be aimed at.
func (s *Service) partyMembers(ctx context.Context, req *Request, actor *models.Character) (map[string]*models.Character, []string, error) {
	everyone, err := s.characters.GetCharactersByCampaign(ctx, req.CampaignID)
	if err != nil {
		return nil, nil, err
	}

	byName := map[string]*models.Character{strings.ToLower(actor.Name): actor}
	names := []string{actor.Name}
	for _, c := range everyone {
		if c == nil || c.CharacterID == actor.CharacterID || c.IsDead() {
			continue
		}
		if _, seen := byName[strings.ToLower(c.Name)]; seen {
			continue
		}
		byName[strings.ToLower(c.Name)] = c
		names = append(names, c.Name)
	}
	return byName, names, nil
}
