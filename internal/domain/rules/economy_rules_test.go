package rules

import (
	"strings"
	"testing"

	"github.com/dnd-campaign/manager/internal/domain/models"
)

func dagger(id string) models.InventoryItem {
	return models.InventoryItem{
		ItemID: id, Key: "dagger", Name: "Dagger", Kind: models.ItemWeapon, Quantity: 1,
		Weapon: &models.WeaponProperties{
			Category: models.WeaponSimple, DamageDice: "1d4",
			DamageType: models.DamagePiercing,
			Properties: []models.WeaponProperty{models.PropertyFinesse, models.PropertyLight},
		},
	}
}

func greataxe() models.InventoryItem {
	return models.InventoryItem{
		ItemID: "ga", Key: "greataxe", Name: "Greataxe", Kind: models.ItemWeapon, Quantity: 1,
		Weapon: &models.WeaponProperties{
			Category: models.WeaponMartial, DamageDice: "1d12",
			DamageType: models.DamageSlashing,
			Properties: []models.WeaponProperty{models.PropertyHeavy, models.PropertyTwoHanded},
		},
	}
}

// --- Sneak Attack ------------------------------------------------------------

// Sneak Attack is a rogue's entire damage output. With advantage and a finesse
// weapon it adds its dice; without it a rogue is a commoner with a knife.
func TestSneakAttackAddsItsDiceWithAdvantage(t *testing.T) {
	// Advantage from a restrained target: 15 and 15 to hit, 4 on the rapier,
	// then 6, 6, 6 for a 5th level rogue's 3d6.
	e := scripted(15, 15, 4, 6, 6, 6)
	target := helpless(models.ConditionRestrained, 10, 200)

	attack, err := e.WeaponAttackWith(rogue(), rapier(), target, AttackOptions{SneakAttackAvailable: true})
	if err != nil {
		t.Fatalf("WeaponAttackWith: %v", err)
	}
	if !attack.SneakAttack {
		t.Fatal("no Sneak Attack with advantage and a finesse weapon")
	}
	if attack.SneakAttackDamage != 18 {
		t.Errorf("sneak attack dealt %d, want 18 from 3d6 at maximum", attack.SneakAttackDamage)
	}
	// Rapier 4 + DEX 4, plus 18: one attack, one total.
	if attack.Damage.Dealt != 26 {
		t.Errorf("total damage = %d, want 26", attack.Damage.Dealt)
	}
}

// An ally beside the target is the other way in -- but not with disadvantage.
func TestSneakAttackWithAnAllyBesideTheTarget(t *testing.T) {
	e := scripted(15, 4, 3, 3, 3)
	attack, err := e.WeaponAttackWith(rogue(), rapier(), dummy(10, 200),
		AttackOptions{SneakAttackAvailable: true, AllyBesideTarget: true})
	if err != nil {
		t.Fatalf("WeaponAttackWith: %v", err)
	}
	if !attack.SneakAttack {
		t.Error("an ally beside the target did not enable Sneak Attack")
	}

	// Poisoned rogue: disadvantage cancels the ally route.
	poisoned := rogue()
	poisoned.Conditions = []models.Condition{models.ConditionPoisoned}
	e2 := scripted(19, 19, 4, 3, 3, 3)
	attack2, err := e2.WeaponAttackWith(poisoned, rapier(), dummy(10, 200),
		AttackOptions{SneakAttackAvailable: true, AllyBesideTarget: true})
	if err != nil {
		t.Fatalf("WeaponAttackWith: %v", err)
	}
	if attack2.SneakAttack {
		t.Error("Sneak Attack triggered on an attack made with disadvantage")
	}
}

// No finesse, no Sneak Attack, however much advantage there is.
func TestSneakAttackNeedsAFinesseOrRangedWeapon(t *testing.T) {
	e := scripted(15, 15, 6, 6, 6, 6)
	attack, err := e.WeaponAttackWith(rogue(), greataxe(), helpless(models.ConditionRestrained, 10, 200),
		AttackOptions{SneakAttackAvailable: true})
	if err != nil {
		t.Fatalf("WeaponAttackWith: %v", err)
	}
	if attack.SneakAttack {
		t.Error("Sneak Attack triggered with a greataxe")
	}
}

// A miss is not a Sneak Attack, and the caller must be told it was not used so
// it stays available for the rest of the turn.
func TestAMissDoesNotSpendSneakAttack(t *testing.T) {
	e := scripted(1, 1)
	attack, err := e.WeaponAttackWith(rogue(), rapier(), helpless(models.ConditionRestrained, 10, 200),
		AttackOptions{SneakAttackAvailable: true})
	if err != nil {
		t.Fatalf("WeaponAttackWith: %v", err)
	}
	if attack.SneakAttack {
		t.Error("a natural 1 used Sneak Attack")
	}
}

// Critical hits double every die, Sneak Attack's included.
func TestSneakAttackDiceDoubleOnACritical(t *testing.T) {
	e := scripted(20, 20, 1, 1, 1, 1, 1, 1, 1, 1)
	attack, err := e.WeaponAttackWith(rogue(), rapier(), helpless(models.ConditionRestrained, 10, 200),
		AttackOptions{SneakAttackAvailable: true})
	if err != nil {
		t.Fatalf("WeaponAttackWith: %v", err)
	}
	if !attack.SneakAttack {
		t.Fatal("no Sneak Attack on a critical")
	}
	// Six d6 on a critical, all showing 1.
	if attack.SneakAttackDamage != 6 {
		t.Errorf("sneak attack dealt %d, want 6 from 6d6 of ones", attack.SneakAttackDamage)
	}
}

// The plain wrapper has no class features: existing callers and their scripted
// dice must not change behaviour.
func TestWeaponAttackWithoutOptionsHasNoSneakAttack(t *testing.T) {
	e := scripted(15, 15, 4)
	attack, err := e.WeaponAttack(rogue(), rapier(), helpless(models.ConditionRestrained, 10, 200), models.RollNormal)
	if err != nil {
		t.Fatalf("WeaponAttack: %v", err)
	}
	if attack.SneakAttack {
		t.Error("the plain wrapper applied Sneak Attack")
	}
}

// --- cover -------------------------------------------------------------------

func TestCoverRaisesTheTargetsArmourClass(t *testing.T) {
	// A 12 plus the rogue's +7 is 19: enough for AC 15, not for 15+5.
	e := scripted(12, 4)
	open, err := e.WeaponAttackWith(rogue(), rapier(), dummy(15, 50), AttackOptions{})
	if err != nil {
		t.Fatalf("WeaponAttackWith: %v", err)
	}
	if !open.Hit() {
		t.Fatalf("19 missed AC 15 in the open: %s", open.Summary())
	}

	e2 := scripted(12, 4)
	covered, err := e2.WeaponAttackWith(rogue(), rapier(), dummy(15, 50),
		AttackOptions{Cover: models.CoverThreeQuarters})
	if err != nil {
		t.Fatalf("WeaponAttackWith: %v", err)
	}
	if covered.Hit() {
		t.Error("19 hit AC 15 behind three-quarters cover")
	}
	if covered.TargetAC != 20 {
		t.Errorf("reported AC %d, want 20", covered.TargetAC)
	}
}

func TestTotalCoverCannotBeTargeted(t *testing.T) {
	e := engine(71)
	if _, err := e.WeaponAttackWith(rogue(), rapier(), dummy(10, 50),
		AttackOptions{Cover: models.CoverTotal}); err == nil {
		t.Error("a creature behind total cover was attacked")
	}

	c := caster()
	fireBolt, _ := models.SpellByName("Fire Bolt")
	if _, err := e.CastSpellWith(c, fireBolt, 0, dummy(10, 50),
		CastOptions{Cover: models.CoverTotal}); err == nil {
		t.Error("Fire Bolt hit a creature behind total cover")
	}

	// An area still reaches it.
	c.Spells.Slots = []models.SpellSlot{{Level: 3, Total: 2}}
	fireball, _ := models.SpellByName("Fireball")
	if _, err := e.CastSpellVersusSaveWith(c, fireball, 3, dummy(10, 50), 0,
		CastOptions{Cover: models.CoverTotal}); err != nil {
		t.Errorf("Fireball could not reach behind total cover: %v", err)
	}
	// A single target does not.
	holdPerson, _ := models.SpellByName("Hold Person")
	c.Spells.Slots = []models.SpellSlot{{Level: 2, Total: 2}}
	if _, err := e.CastSpellVersusSaveWith(c, holdPerson, 2, dummy(10, 50), 0,
		CastOptions{Cover: models.CoverTotal}); err == nil {
		t.Error("Hold Person targeted a creature behind total cover")
	}
}

// Cover helps a Dexterity save -- except against Sacred Flame, which says so.
func TestCoverHelpsDexteritySaves(t *testing.T) {
	c := caster()
	c.Spells.Slots = []models.SpellSlot{{Level: 3, Total: 4}}
	fireball, _ := models.SpellByName("Fireball")

	e := scripted(10, 1, 1, 1, 1, 1, 1, 1, 1)
	result, err := e.CastSpellVersusSaveWith(c, fireball, 3, dummy(10, 200), 0,
		CastOptions{Cover: models.CoverHalf})
	if err != nil {
		t.Fatalf("CastSpellVersusSaveWith: %v", err)
	}
	if result.Save.Modifier != 2 {
		t.Errorf("save modifier = %+d, want +2 from half cover", result.Save.Modifier)
	}

	sacredFlame, _ := models.SpellByName("Sacred Flame")
	e2 := scripted(10, 1)
	flame, err := e2.CastSpellVersusSaveWith(c, sacredFlame, 0, dummy(10, 200), 0,
		CastOptions{Cover: models.CoverHalf})
	if err != nil {
		t.Fatalf("CastSpellVersusSaveWith: %v", err)
	}
	if flame.Save.Modifier != 0 {
		t.Errorf("Sacred Flame's save got %+d from cover, which it ignores", flame.Save.Modifier)
	}
}

// --- two-weapon fighting -----------------------------------------------------

// The off-hand attack adds no positive ability modifier to damage.
func TestOffHandDamageDropsTheAbilityModifier(t *testing.T) {
	e := scripted(15, 3)
	attack, err := e.WeaponAttackWith(rogue(), dagger("d2"), dummy(10, 50), AttackOptions{OffHand: true})
	if err != nil {
		t.Fatalf("WeaponAttackWith: %v", err)
	}
	if attack.Damage == nil {
		t.Fatal("the off-hand attack missed")
	}
	if attack.Damage.Dealt != 3 {
		t.Errorf("off-hand dealt %d, want 3: the die alone, no DEX", attack.Damage.Dealt)
	}
}

// --- legendary resistance ----------------------------------------------------

// The method existed and nothing called it, so bosses never resisted anything.
func TestABossResistsAFightEndingSpell(t *testing.T) {
	c := caster()
	c.Spells.Slots = []models.SpellSlot{{Level: 2, Total: 4}}
	holdPerson, _ := models.SpellByName("Hold Person")

	boss := dummy(15, 200)
	boss.LegendaryResistanceRemaining = 3

	e := scripted(1)
	result, err := e.CastSpellVersusSave(c, holdPerson, 2, boss, 0)
	if err != nil {
		t.Fatalf("CastSpellVersusSave: %v", err)
	}
	if !result.Save.Succeeded() {
		t.Fatal("a boss with legendary resistance failed Hold Person")
	}
	if !result.Save.LegendaryResistance {
		t.Error("the result does not say legendary resistance was used")
	}
	if boss.LegendaryResistanceRemaining != 2 {
		t.Errorf("%d uses left, want 2", boss.LegendaryResistanceRemaining)
	}
	if boss.HasCondition(models.ConditionParalyzed) {
		t.Error("the boss is paralysed despite resisting")
	}
	if !strings.Contains(result.Save.Summary(), "legendary") {
		t.Errorf("the summary hides it: %q", result.Save.Summary())
	}
}

// A cantrip is not worth a use.
func TestABossDoesNotWasteResistanceOnACantrip(t *testing.T) {
	c := caster()
	sacredFlame, _ := models.SpellByName("Sacred Flame")
	boss := dummy(15, 200)
	boss.LegendaryResistanceRemaining = 3

	e := scripted(1, 4)
	result, err := e.CastSpellVersusSave(c, sacredFlame, 0, boss, 0)
	if err != nil {
		t.Fatalf("CastSpellVersusSave: %v", err)
	}
	if result.Save.LegendaryResistance || boss.LegendaryResistanceRemaining != 3 {
		t.Error("a boss spent legendary resistance on Sacred Flame")
	}
}

// Out of uses, the boss simply fails.
func TestABossOutOfResistanceFails(t *testing.T) {
	c := caster()
	c.Spells.Slots = []models.SpellSlot{{Level: 2, Total: 4}}
	holdPerson, _ := models.SpellByName("Hold Person")
	boss := dummy(15, 200)

	result, err := scripted(1).CastSpellVersusSave(c, holdPerson, 2, boss, 0)
	if err != nil {
		t.Fatalf("CastSpellVersusSave: %v", err)
	}
	if result.Save.Succeeded() {
		t.Error("a boss with no uses left succeeded")
	}
}

// --- grapple and shove -------------------------------------------------------

func fighterSheet() *models.Character {
	c := &models.Character{
		Name: "Brakka", Type: models.CharacterPlayer,
		BasicInfo: models.BasicInfo{
			Race: models.RaceHuman, Subrace: "standard", Background: models.BackgroundSoldier,
			Classes: []models.ClassLevel{{Class: models.ClassFighter, Subclass: "champion", Level: 5}},
		},
		AbilityScores: models.AbilityScores{Strength: 18, Dexterity: 12, Constitution: 14},
		Skills:        models.SkillProficiencies{models.SkillAthletics: models.ProficiencyProficient},
	}
	c.ApplyClassDefaults()
	return c
}

func TestAGrappleWonAppliesGrappled(t *testing.T) {
	// Attacker 15 + 7, target 5 + 2.
	e := scripted(15, 5)
	target := dummy(12, 30)

	result, err := e.Grapple(fighterSheet(), "cb-brakka", target, models.SizeMedium, 2, 1)
	if err != nil {
		t.Fatalf("Grapple: %v", err)
	}
	if !result.Succeeded || !result.ConditionApplied {
		t.Fatalf("result = %+v, want a successful grapple", result)
	}
	if !target.HasCondition(models.ConditionGrappled) {
		t.Error("the target is not grappled")
	}
	// The target contests with whichever of Athletics or Acrobatics is better.
	if result.TargetSkill != models.SkillAthletics {
		t.Errorf("target contested with %s, want its better Athletics", result.TargetSkill)
	}
}

// A tie leaves things as they were, which means the attacker did not win.
func TestAContestTieIsTheStatusQuo(t *testing.T) {
	// Attacker 10 + 7 = 17; target 10 + 7 = 17.
	e := scripted(10, 10)
	target := dummy(12, 30)
	result, err := e.Shove(fighterSheet(), target, models.SizeMedium, 7, 0, true)
	if err != nil {
		t.Fatalf("Shove: %v", err)
	}
	if result.Succeeded || target.HasCondition(models.ConditionProne) {
		t.Error("a tied contest knocked the target prone")
	}
}

// You grapple an incapacitated creature without a contest.
func TestGrapplingTheIncapacitatedSucceedsAutomatically(t *testing.T) {
	e := scripted(1, 20)
	target := helpless(models.ConditionStunned, 12, 30)
	result, err := e.Grapple(fighterSheet(), "cb-brakka", target, models.SizeMedium, 10, 10)
	if err != nil {
		t.Fatalf("Grapple: %v", err)
	}
	if !result.Succeeded || !result.Automatic {
		t.Errorf("result = %+v, want an automatic success", result)
	}
}

// No grappling a dragon: the target may be at most one size larger.
func TestTheTargetMayBeAtMostOneSizeLarger(t *testing.T) {
	e := engine(72)
	if _, err := e.Grapple(fighterSheet(), "cb-brakka", dummy(15, 300), models.SizeHuge, 0, 0); err == nil {
		t.Error("a medium fighter grappled a huge creature")
	}
	if _, err := e.Shove(fighterSheet(), dummy(15, 300), models.SizeLarge, 0, 0, true); err != nil {
		t.Errorf("a medium fighter could not shove a large creature: %v", err)
	}
}

func TestAShoveCanPushInsteadOfTrip(t *testing.T) {
	e := scripted(18, 2)
	target := dummy(12, 30)
	result, err := e.Shove(fighterSheet(), target, models.SizeMedium, 0, 0, false)
	if err != nil {
		t.Fatalf("Shove: %v", err)
	}
	if !result.Succeeded || !result.Pushed {
		t.Errorf("result = %+v, want a push", result)
	}
	if target.HasCondition(models.ConditionProne) {
		t.Error("a push knocked the target prone")
	}
}

// --- opportunity attacks -----------------------------------------------------

func TestAMonsterOpportunityAttackSpendsItsReaction(t *testing.T) {
	bonus := 4
	goblinSheet := &models.Monster{
		Name: "Goblin",
		Actions: []models.MonsterAction{
			{Name: "Shortbow", AttackBonus: &bonus, DamageDice: "1d6+2", DamageType: models.DamagePiercing, RangeNormal: 80},
			{Name: "Scimitar", AttackBonus: &bonus, DamageDice: "1d6+2", DamageType: models.DamageSlashing},
		},
	}
	reactor := &models.Combatant{Name: "Goblin", Status: models.CombatantActive,
		HitPoints: models.HitPoints{Current: 7, Maximum: 7}}
	reactor.StartTurn()

	e := scripted(20, 6, 6)
	target := dummy(12, 30)
	attack, err := e.MonsterOpportunityAttack(reactor, goblinSheet, target)
	if err != nil {
		t.Fatalf("MonsterOpportunityAttack: %v", err)
	}
	// An opportunity attack is a melee attack: the bow is not an option.
	if attack.Weapon != "Scimitar" {
		t.Errorf("attacked with %s, want the melee Scimitar", attack.Weapon)
	}
	if !reactor.ReactionUsed {
		t.Error("the reaction was not spent")
	}
	if _, err := e.MonsterOpportunityAttack(reactor, goblinSheet, target); err == nil {
		t.Error("a second opportunity attack in the same round was allowed")
	}
}

func TestAMonsterWithNoMeleeAttackTakesNoOpportunityAttack(t *testing.T) {
	bonus := 4
	archer := &models.Monster{Name: "Archer", Actions: []models.MonsterAction{
		{Name: "Longbow", AttackBonus: &bonus, DamageDice: "1d8", DamageType: models.DamagePiercing, RangeNormal: 150},
	}}
	reactor := &models.Combatant{Name: "Archer", Status: models.CombatantActive,
		HitPoints: models.HitPoints{Current: 11, Maximum: 11}}
	reactor.StartTurn()

	if _, err := engine(73).MonsterOpportunityAttack(reactor, archer, dummy(12, 30)); err == nil {
		t.Error("an archer took an opportunity attack with a bow")
	}
	if reactor.ReactionUsed {
		t.Error("a refused opportunity attack spent the reaction")
	}
}

func TestACharacterOpportunityAttackUsesAMeleeWeapon(t *testing.T) {
	reactor := &models.Combatant{Name: "Thistle", Status: models.CombatantActive,
		HitPoints: models.HitPoints{Current: 20, Maximum: 20}}
	reactor.StartTurn()

	e := scripted(15, 4)
	if _, err := e.CharacterOpportunityAttack(rogue(), reactor, rapier(), dummy(10, 30), AttackOptions{}); err != nil {
		t.Fatalf("CharacterOpportunityAttack: %v", err)
	}
	if !reactor.ReactionUsed {
		t.Error("the reaction was not spent")
	}

	bowReactor := &models.Combatant{Name: "Thistle", Status: models.CombatantActive,
		HitPoints: models.HitPoints{Current: 20, Maximum: 20}}
	bowReactor.StartTurn()
	if _, err := engine(74).CharacterOpportunityAttack(rogue(), bowReactor, shortbow(), dummy(10, 30), AttackOptions{}); err == nil {
		t.Error("an opportunity attack was made with a bow")
	}
}
