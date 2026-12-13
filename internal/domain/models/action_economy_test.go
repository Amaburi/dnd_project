package models

import (
	"strings"
	"testing"
)

func fresh() *Combatant {
	c := &Combatant{
		CombatantID: "cb", Name: "Thistle", Status: CombatantActive,
		HitPoints: HitPoints{Current: 20, Maximum: 20}, Speed: 30,
	}
	c.StartTurn()
	return c
}

func classed(entries ...ClassLevel) *Character {
	return &Character{Name: "Hero", BasicInfo: BasicInfo{Classes: entries}}
}

// Extra Attack is what makes a fighter a fighter. Enforcing one action per turn
// without it would halve every martial character from level 5.
func TestAttacksPerActionFollowsExtraAttack(t *testing.T) {
	cases := []struct {
		name string
		c    *Character
		want int
	}{
		{"fighter 4", classed(ClassLevel{Class: ClassFighter, Level: 4}), 1},
		{"fighter 5", classed(ClassLevel{Class: ClassFighter, Level: 5}), 2},
		{"fighter 11", classed(ClassLevel{Class: ClassFighter, Level: 11}), 3},
		{"fighter 20", classed(ClassLevel{Class: ClassFighter, Level: 20}), 4},
		{"barbarian 5", classed(ClassLevel{Class: ClassBarbarian, Level: 5}), 2},
		{"monk 5", classed(ClassLevel{Class: ClassMonk, Level: 5}), 2},
		{"paladin 5", classed(ClassLevel{Class: ClassPaladin, Level: 5}), 2},
		{"ranger 5", classed(ClassLevel{Class: ClassRanger, Level: 5}), 2},
		{"rogue 20", classed(ClassLevel{Class: ClassRogue, Level: 20}), 1},
		{"wizard 20", classed(ClassLevel{Class: ClassWizard, Level: 20}), 1},

		// College of Valor gets it at 6; College of Lore never does.
		{"valor bard 6", classed(ClassLevel{Class: ClassBard, Subclass: "valor", Level: 6}), 2},
		{"valor bard 5", classed(ClassLevel{Class: ClassBard, Subclass: "valor", Level: 5}), 1},
		{"lore bard 20", classed(ClassLevel{Class: ClassBard, Subclass: "lore", Level: 20}), 1},

		// Multiclassing does not stack Extra Attack...
		{"fighter 5 / paladin 5", classed(
			ClassLevel{Class: ClassFighter, Level: 5}, ClassLevel{Class: ClassPaladin, Level: 5}), 2},
		// ...but the fighter's own improvements still count.
		{"fighter 11 / ranger 5", classed(
			ClassLevel{Class: ClassFighter, Level: 11}, ClassLevel{Class: ClassRanger, Level: 5}), 3},
	}
	for _, tc := range cases {
		if got := tc.c.AttacksPerAction(); got != tc.want {
			t.Errorf("%s: %d attacks per action, want %d", tc.name, got, tc.want)
		}
	}
}

// The first attack commits the action; the rest of Extra Attack rides on it.
func TestTheAttackActionCoversExtraAttacks(t *testing.T) {
	c := fresh()

	if err := c.SpendAttack(2, "w1", false); err != nil {
		t.Fatalf("first attack: %v", err)
	}
	if !c.ActionUsed || !c.TookAttackAction {
		t.Error("the first attack did not commit the Attack action")
	}
	if err := c.SpendAttack(2, "w1", false); err != nil {
		t.Errorf("the second attack of Extra Attack was refused: %v", err)
	}
	err := c.SpendAttack(2, "w1", false)
	if err == nil {
		t.Fatal("a third attack was allowed with two attacks per action")
	}
	if !strings.Contains(err.Error(), "action") {
		t.Errorf("the refusal does not explain itself: %v", err)
	}
}

// The bug this closes: ActionUsed was written and never read, so a combatant
// could attack as many times as anyone asked.
func TestOneAttackPerActionWithoutExtraAttack(t *testing.T) {
	c := fresh()
	if err := c.SpendAttack(1, "w1", false); err != nil {
		t.Fatalf("first attack: %v", err)
	}
	if err := c.SpendAttack(1, "w1", false); err == nil {
		t.Error("a second attack was allowed with no Extra Attack")
	}
}

// Taking the Attack action spends the action: you cannot then also Dash.
func TestAnActionIsSpentOnce(t *testing.T) {
	c := fresh()
	if _, err := c.Spend(CostAction); err != nil {
		t.Fatalf("Spend(action): %v", err)
	}
	if _, err := c.Spend(CostAction); err == nil {
		t.Error("a second action was allowed")
	}
	if err := c.SpendAttack(2, "w1", false); err == nil {
		t.Error("attacking after the action was spent on something else was allowed")
	}

	// The bonus action is a separate resource.
	if _, err := c.Spend(CostBonusAction); err != nil {
		t.Errorf("the bonus action was refused after the action: %v", err)
	}
	if _, err := c.Spend(CostBonusAction); err == nil {
		t.Error("a second bonus action was allowed")
	}

	// Free things stay free.
	if _, err := c.Spend(CostFree); err != nil {
		t.Errorf("a free action was refused: %v", err)
	}
}

// A reaction is once per round and comes back at the start of your own turn.
func TestReactionsRefreshOnTheCreaturesOwnTurn(t *testing.T) {
	c := fresh()
	if _, err := c.Spend(CostReaction); err != nil {
		t.Fatalf("Spend(reaction): %v", err)
	}
	if _, err := c.Spend(CostReaction); err == nil {
		t.Error("a second reaction in the same round was allowed")
	}
	c.StartTurn()
	if _, err := c.Spend(CostReaction); err != nil {
		t.Errorf("the reaction did not refresh at the start of the turn: %v", err)
	}
}

// Incapacitated creatures take neither actions nor reactions.
func TestIncapacitatedCreaturesCannotSpendAnything(t *testing.T) {
	c := fresh()
	c.Conditions = []Condition{ConditionStunned}
	for _, cost := range []ActionCost{CostAction, CostBonusAction, CostReaction} {
		if ok, _ := c.CanSpend(cost); ok {
			t.Errorf("a stunned creature could spend %s", cost)
		}
	}
	if err := c.SpendAttack(1, "w1", false); err == nil {
		t.Error("a stunned creature attacked")
	}
}

// One object interaction is free; the second is the Use an Object action.
func TestTheSecondObjectInteractionCostsTheAction(t *testing.T) {
	c := fresh()

	spent, err := c.Spend(CostObject)
	if err != nil || spent != CostObject {
		t.Fatalf("first interaction = (%s, %v), want free", spent, err)
	}
	spent, err = c.Spend(CostObject)
	if err != nil || spent != CostAction {
		t.Fatalf("second interaction = (%s, %v), want the action", spent, err)
	}
	if _, err := c.Spend(CostObject); err == nil {
		t.Error("a third interaction was allowed with the action gone")
	}
}

// Everything per-turn comes back at the start of the creature's turn.
func TestStartTurnResetsTheEconomy(t *testing.T) {
	c := fresh()
	_ = c.SpendAttack(2, "w1", true)
	_, _ = c.Spend(CostBonusAction)
	_, _ = c.Spend(CostObject)
	c.Disengaged = true
	c.Dodging = true
	c.MovementRemaining = 0

	c.StartTurn()

	if c.ActionUsed || c.BonusActionUsed || c.TookAttackAction || c.ObjectInteractionUsed {
		t.Errorf("the economy did not reset: %+v", c)
	}
	if c.AttacksRemaining != 0 || len(c.LightMeleeAttackItems) != 0 {
		t.Error("leftover attacks survived into a new turn")
	}
	if c.Disengaged {
		t.Error("Disengage lasted into the next turn")
	}
	// Dodge lasts until the start of your next turn -- which is now.
	if c.Dodging {
		t.Error("Dodge outlasted the start of the next turn")
	}
	if c.MovementRemaining != c.Speed {
		t.Errorf("movement = %d, want %d", c.MovementRemaining, c.Speed)
	}
}

// Two-weapon fighting needs the Attack action with a light melee weapon, and a
// *different* light weapon in the other hand. Two daggers count.
func TestOffHandAttackNeedsTheAttackActionAndADifferentLightWeapon(t *testing.T) {
	c := fresh()
	dagger := InventoryItem{ItemID: "d1", Name: "Dagger", Quantity: 1,
		Weapon: &WeaponProperties{Properties: []WeaponProperty{PropertyLight, PropertyFinesse}}}
	otherDagger := InventoryItem{ItemID: "d2", Name: "Dagger", Quantity: 1,
		Weapon: &WeaponProperties{Properties: []WeaponProperty{PropertyLight, PropertyFinesse}}}

	if ok, _ := c.CanOffHandAttack(otherDagger); ok {
		t.Error("an off-hand attack was allowed before taking the Attack action")
	}

	_ = c.SpendAttack(1, dagger.ItemID, true)
	if ok, reason := c.CanOffHandAttack(otherDagger); !ok {
		t.Fatalf("a second dagger was refused: %q", reason)
	}
	if ok, _ := c.CanOffHandAttack(dagger); ok {
		t.Error("the same dagger attacked from both hands")
	}

	// A stack of two daggers is two weapons.
	stack := InventoryItem{ItemID: "d3", Name: "Dagger", Quantity: 2,
		Weapon: &WeaponProperties{Properties: []WeaponProperty{PropertyLight}}}
	c2 := fresh()
	_ = c2.SpendAttack(1, stack.ItemID, true)
	if ok, reason := c2.CanOffHandAttack(stack); !ok {
		t.Errorf("a stack of two daggers was refused: %q", reason)
	}

	// Attacking with a heavy weapon in the Attack action does not enable it.
	c3 := fresh()
	_ = c3.SpendAttack(1, "greatsword", false)
	if ok, _ := c3.CanOffHandAttack(otherDagger); ok {
		t.Error("an off-hand attack followed a non-light Attack action")
	}

	// A non-light off-hand weapon is refused.
	longsword := InventoryItem{ItemID: "ls", Name: "Longsword", Quantity: 1,
		Weapon: &WeaponProperties{}}
	if ok, _ := c.CanOffHandAttack(longsword); ok {
		t.Error("a longsword was used off-hand")
	}
}

// PHB: after a bonus action spell, the only other spell that turn is a cantrip
// with a casting time of one action. Order does not matter.
func TestTheBonusActionSpellRule(t *testing.T) {
	now := TurnStamp{Round: 2, Turn: 1}
	healingWord, _ := SpellByName("Healing Word")
	fireBolt, _ := SpellByName("Fire Bolt")
	fireball, _ := SpellByName("Fireball")

	// Bonus action spell, then an action cantrip: allowed.
	a := fresh()
	a.RecordSpellCast(healingWord, now)
	if ok, reason := a.CanCastSpell(fireBolt, now); !ok {
		t.Errorf("a cantrip after Healing Word was refused: %q", reason)
	}

	// Bonus action spell, then a levelled spell: refused.
	b := fresh()
	b.RecordSpellCast(healingWord, now)
	if ok, _ := b.CanCastSpell(fireball, now); ok {
		t.Error("Fireball after Healing Word was allowed")
	}

	// Levelled action spell first, then a bonus action spell: also refused.
	c := fresh()
	c.RecordSpellCast(fireball, now)
	if ok, reason := c.CanCastSpell(healingWord, now); ok {
		t.Error("Healing Word after Fireball was allowed")
	} else if !strings.Contains(reason, "Fireball") {
		t.Errorf("the refusal does not name what was already cast: %q", reason)
	}

	// A different turn is a different turn: casting on your turn does not
	// restrict a reaction spell on someone else's.
	d := fresh()
	d.RecordSpellCast(healingWord, now)
	shield, _ := SpellByName("Shield")
	if ok, reason := d.CanCastSpell(shield, TurnStamp{Round: 2, Turn: 2}); !ok {
		t.Errorf("Shield on another creature's turn was refused: %q", reason)
	}
}

// Casting time is part of the spell, and it decides what it costs.
func TestSpellsCarryTheirCastingTime(t *testing.T) {
	cases := map[string]ActionCost{
		"Fire Bolt": CostAction, "Fireball": CostAction, "Cure Wounds": CostAction,
		"Healing Word": CostBonusAction, "Misty Step": CostBonusAction,
		"Hex": CostBonusAction, "Hunter's Mark": CostBonusAction, "Magic Weapon": CostBonusAction,
		"Shield": CostReaction, "Counterspell": CostReaction, "Feather Fall": CostReaction,
		"Mending": CostLonger, "Animate Dead": CostLonger,
	}
	for name, want := range cases {
		def, ok := SpellByName(name)
		if !ok {
			t.Fatalf("%s is not in the table", name)
		}
		if got := def.CastingCost(); got != want {
			t.Errorf("%s costs %s, want %s", name, got, want)
		}
	}
}

// A spell that takes a minute cannot be cast in a six-second turn.
func TestALongCastIsRefusedInCombat(t *testing.T) {
	mending, _ := SpellByName("Mending")
	if ok, reason := fresh().CanCastSpell(mending, TurnStamp{Round: 1}); ok {
		t.Error("Mending was cast in a combat turn")
	} else if !strings.Contains(reason, "minute") && !strings.Contains(reason, "longer") {
		t.Errorf("the refusal does not explain the casting time: %q", reason)
	}
}

// Sneak Attack is once per turn -- any turn, including a reaction on someone
// else's.
func TestSneakAttackIsOncePerTurn(t *testing.T) {
	c := fresh()
	now := TurnStamp{Round: 1, Turn: 3}

	if !c.CanSneakAttack(now) {
		t.Fatal("a fresh rogue cannot sneak attack")
	}
	c.UseSneakAttack(now)
	if c.CanSneakAttack(now) {
		t.Error("Sneak Attack was available twice in one turn")
	}
	if !c.CanSneakAttack(TurnStamp{Round: 1, Turn: 4}) {
		t.Error("Sneak Attack was not available on the next creature's turn")
	}
}

func TestSneakAttackDiceScaleWithRogueLevels(t *testing.T) {
	cases := map[int]int{0: 0, 1: 1, 2: 1, 3: 2, 5: 3, 11: 6, 19: 10, 20: 10}
	for level, want := range cases {
		c := classed(ClassLevel{Class: ClassRogue, Level: level})
		if level == 0 {
			c = classed(ClassLevel{Class: ClassFighter, Level: 5})
		}
		if got := c.SneakAttackDice(); got != want {
			t.Errorf("rogue %d rolls %dd6, want %dd6", level, got, want)
		}
	}
}

// Surprise: no move, no action on the first turn, no reaction until it ends.
func TestASurprisedCreatureDoesNothing(t *testing.T) {
	c := fresh()
	c.Surprised = true

	if ok, reason := c.CanAct(); ok || !strings.Contains(reason, "surprised") {
		t.Errorf("CanAct = (%v, %q), want a refusal naming surprise", ok, reason)
	}
	if ok, _ := c.CanSpend(CostReaction); ok {
		t.Error("a surprised creature took a reaction")
	}
	if ok, _ := c.CanMove(); ok {
		t.Error("a surprised creature moved")
	}
}

// Dodging makes you harder to hit -- unless you cannot actually dodge.
func TestDodgeImposesDisadvantageOnAttackers(t *testing.T) {
	c := fresh()
	c.Dodging = true
	if got := c.DefenderAttackMode(true); got != RollDisadvantage {
		t.Errorf("attacking a dodging creature = %s, want disadvantage", got)
	}

	// Incapacitated or held still, the benefit is lost.
	stunned := fresh()
	stunned.Dodging = true
	stunned.Conditions = []Condition{ConditionStunned}
	if got := stunned.DefenderAttackMode(true); got == RollDisadvantage {
		t.Error("a stunned creature kept its Dodge")
	}
	held := fresh()
	held.Dodging = true
	held.Conditions = []Condition{ConditionGrappled}
	if got := held.DefenderAttackMode(true); got == RollDisadvantage {
		t.Error("a grappled creature, speed 0, kept its Dodge")
	}
}

// A creature that fled is out of the fight without being down.
func TestAFledCreatureIsOutOfTheFight(t *testing.T) {
	c := fresh()
	c.Status = CombatantFled
	if !c.IsOut() {
		t.Error("a fled creature is still in the fight")
	}
	if ok, reason := c.CanAct(); ok || !strings.Contains(reason, "fled") {
		t.Errorf("CanAct = (%v, %q)", ok, reason)
	}
	// It is not helpless: nobody gets a free critical on a creature that left.
	if c.AutoCriticalOnHit(true) {
		t.Error("a fled creature counts as helpless")
	}
}

// Cover is a real bonus, and total cover is not a bonus at all -- you simply
// cannot be targeted.
func TestCoverBonuses(t *testing.T) {
	cases := []struct {
		cover   Cover
		ac, dex int
		blocks  bool
	}{
		{CoverNone, 0, 0, false},
		{CoverHalf, 2, 2, false},
		{CoverThreeQuarters, 5, 5, false},
		{CoverTotal, 0, 0, true},
	}
	for _, tc := range cases {
		if got := tc.cover.ACBonus(); got != tc.ac {
			t.Errorf("%s AC bonus = %d, want %d", tc.cover, got, tc.ac)
		}
		if got := tc.cover.DexSaveBonus(); got != tc.dex {
			t.Errorf("%s DEX save bonus = %d, want %d", tc.cover, got, tc.dex)
		}
		if got := tc.cover.BlocksTargeting(); got != tc.blocks {
			t.Errorf("%s blocks targeting = %v, want %v", tc.cover, got, tc.blocks)
		}
	}
	if Cover("behind a fern").Valid() {
		t.Error("an invented cover was accepted")
	}
}

// A statblock's skill list wins; otherwise it is the plain ability modifier.
func TestMonsterCheckModifier(t *testing.T) {
	m := &Monster{
		AbilityScores: AbilityScores{Strength: 16, Dexterity: 12},
		Skills:        map[Skill]int{SkillAthletics: 5},
	}
	if got := m.CheckModifier(SkillAthletics); got != 5 {
		t.Errorf("Athletics = %+d, want the listed +5", got)
	}
	if got := m.CheckModifier(SkillAcrobatics); got != 1 {
		t.Errorf("Acrobatics = %+d, want the DEX modifier +1", got)
	}
}

// Legendary resistance is spent on what would end the fight, not on a cantrip.
func TestLegendaryResistancePolicy(t *testing.T) {
	holdPerson, _ := SpellByName("Hold Person")
	fireball, _ := SpellByName("Fireball")
	sacredFlame, _ := SpellByName("Sacred Flame")
	burningHands, _ := SpellByName("Burning Hands")

	if !ShouldUseLegendaryResistance(holdPerson) {
		t.Error("a boss did not resist Hold Person")
	}
	if !ShouldUseLegendaryResistance(fireball) {
		t.Error("a boss did not resist Fireball")
	}
	if ShouldUseLegendaryResistance(sacredFlame) {
		t.Error("a boss burned legendary resistance on a cantrip")
	}
	if ShouldUseLegendaryResistance(burningHands) {
		t.Error("a boss burned legendary resistance on a first-level damage spell")
	}
}

// The zero value of a roll mode must mean a normal roll. It used to be treated
// as a third mode, so combining advantage with an unset mode cancelled the
// advantage -- latent until an options struct left the field unset.
func TestAnUnsetRollModeIsNormal(t *testing.T) {
	var unset RollMode
	cases := []struct{ a, b, want RollMode }{
		{RollAdvantage, unset, RollAdvantage},
		{unset, RollAdvantage, RollAdvantage},
		{RollDisadvantage, unset, RollDisadvantage},
		{unset, unset, RollNormal},
		{RollAdvantage, RollDisadvantage, RollNormal},
	}
	for _, tc := range cases {
		if got := tc.a.Combine(tc.b); got != tc.want {
			t.Errorf("%q.Combine(%q) = %q, want %q", tc.a, tc.b, got, tc.want)
		}
	}
}

// Action Surge: every fighter from 2nd level gets one extra action per short
// rest, two uses from 17th. Enforcing the economy without it would take away
// something every fighter has.
func TestActionSurgeUsesByLevel(t *testing.T) {
	cases := map[int]int{1: 0, 2: 1, 16: 1, 17: 2, 20: 2}
	for level, want := range cases {
		c := classed(ClassLevel{Class: ClassFighter, Level: level})
		if got := c.ActionSurgeUses(); got != want {
			t.Errorf("fighter %d has %d Action Surge uses, want %d", level, got, want)
		}
	}
	if got := classed(ClassLevel{Class: ClassRogue, Level: 20}).ActionSurgeUses(); got != 0 {
		t.Errorf("a rogue has %d Action Surge uses", got)
	}
}

// The uses live on the sheet and come back on a short rest.
func TestActionSurgeIsSpentAndRechargedOnAShortRest(t *testing.T) {
	c := classed(ClassLevel{Class: ClassFighter, Level: 5})

	if err := c.SpendActionSurge(); err != nil {
		t.Fatalf("SpendActionSurge: %v", err)
	}
	if got := c.ActionSurgeRemaining(); got != 0 {
		t.Errorf("%d uses left, want 0", got)
	}
	if err := c.SpendActionSurge(); err == nil {
		t.Error("a second Action Surge was allowed before resting")
	}

	c.ShortRest()
	if got := c.ActionSurgeRemaining(); got != 1 {
		t.Errorf("%d uses after a short rest, want 1", got)
	}
}

// An extra action is an extra action: a second Attack action, with Extra
// Attack's attacks again.
func TestAnExtraActionAllowsASecondAttackAction(t *testing.T) {
	c := fresh()
	_ = c.SpendAttack(2, "w1", false)
	_ = c.SpendAttack(2, "w1", false)
	if err := c.SpendAttack(2, "w1", false); err == nil {
		t.Fatal("a third attack was allowed with no extra action")
	}

	c.ExtraActions = 1
	for i := 1; i <= 2; i++ {
		if err := c.SpendAttack(2, "w1", false); err != nil {
			t.Fatalf("attack %d of the surged action was refused: %v", i, err)
		}
	}
	if c.ExtraActions != 0 {
		t.Errorf("%d extra actions left, want 0", c.ExtraActions)
	}
	if err := c.SpendAttack(2, "w1", false); err == nil {
		t.Error("a fifth attack was allowed")
	}

	c.StartTurn()
	if c.ExtraActions != 0 {
		t.Error("an unused extra action carried into the next turn")
	}
}

// Once per turn, even at 17th level with two uses.
func TestActionSurgeIsOncePerTurn(t *testing.T) {
	c := fresh()
	now := TurnStamp{Round: 3, Turn: 0}
	if !c.CanActionSurge(now) {
		t.Fatal("a fresh fighter cannot surge")
	}
	c.UseActionSurge(now)
	if c.CanActionSurge(now) {
		t.Error("Action Surge was available twice in one turn")
	}
	if !c.CanActionSurge(TurnStamp{Round: 4, Turn: 0}) {
		t.Error("Action Surge was not available on a later turn")
	}
}
