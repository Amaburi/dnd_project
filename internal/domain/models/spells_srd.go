package models

// SRD spell catalogue.
//
// Unlike ClassTable and RaceTable this is a *reference*, not a closed set: a
// campaign may add spells, and a spell absent from here is not illegal. What
// it is, is unresolvable -- the engine can only roll what it has numbers for.
//
// Every entry here is content from the 5.1 SRD. Spells whose mechanics this
// model cannot yet express faithfully are deliberately left out rather than
// approximated: Sleep (a pool of hit points, not damage) and Spiritual Weapon
// (upcast every *two* levels, not every one) are the two that bite, and a
// wrong number here is worse than a missing one, because a wrong one is
// invisible.
//
// Utility entries carry no dice on purpose. SpellResolutionUtility means the
// engine has nothing to decide and the narrator describes the effect, which is
// correct for Mage Hand and would be a rules violation for Fireball.

func damage(count, sides int) DamageDice { return DamageDice{Count: count, Sides: sides} }

// spells is the source list. It is a slice rather than a map so entries read
// in level order; SpellTable is built from it and keyed by slug.
var spells = []SpellDefinition{
	// --- cantrips: attack rolls ---------------------------------------------
	{
		Name: "Fire Bolt", Level: 0, School: SchoolEvocation,
		Resolution: SpellResolutionAttack,
		Damage:     damage(1, 10), DamageType: DamageFire, Range: 120,
		Classes: []Class{ClassSorcerer, ClassWizard},
	},
	{
		Name: "Ray of Frost", Level: 0, School: SchoolEvocation,
		Resolution: SpellResolutionAttack,
		Damage:     damage(1, 8), DamageType: DamageCold, Range: 60,
		Classes: []Class{ClassSorcerer, ClassWizard},
	},
	{
		Name: "Shocking Grasp", Level: 0, School: SchoolEvocation,
		Resolution: SpellResolutionAttack,
		Damage:     damage(1, 8), DamageType: DamageLightning,
		Classes: []Class{ClassSorcerer, ClassWizard},
	},
	{
		Name: "Chill Touch", Level: 0, School: SchoolNecromancy,
		Resolution: SpellResolutionAttack,
		Damage:     damage(1, 8), DamageType: DamageNecrotic, Range: 120,
		Classes: []Class{ClassSorcerer, ClassWarlock, ClassWizard},
	},
	{
		Name: "Produce Flame", Level: 0, School: SchoolConjuration,
		Resolution: SpellResolutionAttack,
		Damage:     damage(1, 8), DamageType: DamageFire, Range: 30,
		Classes: []Class{ClassDruid},
	},
	{
		Name: "Thorn Whip", Level: 0, School: SchoolTransmutation,
		Resolution: SpellResolutionAttack,
		Damage:     damage(1, 6), DamageType: DamagePiercing, Range: 30,
		Classes: []Class{ClassDruid},
	},
	{
		// The warlock's whole offence. It gains beams, not dice -- the one
		// cantrip a naive scaling rule gets wrong.
		Name: "Eldritch Blast", Level: 0, School: SchoolEvocation,
		Resolution: SpellResolutionAttack, Projectiles: 1,
		Damage: damage(1, 10), DamageType: DamageForce, Range: 120,
		Classes: []Class{ClassWarlock},
	},

	// --- cantrips: saving throws --------------------------------------------
	{
		Name: "Sacred Flame", IgnoresCover: true, Level: 0, School: SchoolEvocation,
		Resolution: SpellResolutionSave, SaveAbility: AbilityDexterity,
		Damage: damage(1, 8), DamageType: DamageRadiant, Range: 60,
		Classes: []Class{ClassCleric},
	},
	{
		Name: "Vicious Mockery", Level: 0, School: SchoolEnchantment,
		Resolution: SpellResolutionSave, SaveAbility: AbilityWisdom,
		Damage: damage(1, 4), DamageType: DamagePsychic, Range: 60,
		Classes: []Class{ClassBard},
	},
	{
		Name: "Poison Spray", Level: 0, School: SchoolConjuration,
		Resolution: SpellResolutionSave, SaveAbility: AbilityConstitution,
		Damage: damage(1, 12), DamageType: DamagePoison, Range: 10,
		Classes: []Class{ClassDruid, ClassSorcerer, ClassWarlock, ClassWizard},
	},
	{
		Name: "Acid Splash", Level: 0, School: SchoolConjuration,
		Resolution: SpellResolutionSave, SaveAbility: AbilityDexterity,
		Damage: damage(1, 6), DamageType: DamageAcid, Range: 60,
		Classes: []Class{ClassSorcerer, ClassWizard},
	},

	// --- cantrips: utility --------------------------------------------------
	{Name: "Light", Level: 0, School: SchoolEvocation, Resolution: SpellResolutionUtility,
		Classes: []Class{ClassBard, ClassCleric, ClassSorcerer, ClassWizard}},
	{Name: "Mage Hand", Level: 0, School: SchoolConjuration, Resolution: SpellResolutionUtility, Range: 30,
		Classes: []Class{ClassBard, ClassSorcerer, ClassWarlock, ClassWizard}},
	{Name: "Minor Illusion", Level: 0, School: SchoolIllusion, Resolution: SpellResolutionUtility, Range: 30,
		Classes: []Class{ClassBard, ClassSorcerer, ClassWarlock, ClassWizard}},
	{Name: "Prestidigitation", Level: 0, School: SchoolTransmutation, Resolution: SpellResolutionUtility, Range: 10,
		Classes: []Class{ClassBard, ClassSorcerer, ClassWarlock, ClassWizard}},
	{Name: "Guidance", Level: 0, School: SchoolDivination, Resolution: SpellResolutionUtility, Concentration: true,
		Classes: []Class{ClassCleric, ClassDruid}},
	{Name: "Resistance", Level: 0, School: SchoolAbjuration, Resolution: SpellResolutionUtility, Concentration: true,
		Classes: []Class{ClassCleric, ClassDruid}},
	{Name: "Spare the Dying", Level: 0, School: SchoolNecromancy, Resolution: SpellResolutionUtility,
		Classes: []Class{ClassCleric}},
	{Name: "Mending", CastingTime: CostLonger, Level: 0, School: SchoolTransmutation, Resolution: SpellResolutionUtility,
		Classes: []Class{ClassBard, ClassCleric, ClassDruid, ClassSorcerer, ClassWizard}},
	{Name: "Dancing Lights", Level: 0, School: SchoolEvocation, Resolution: SpellResolutionUtility,
		Concentration: true, Range: 120,
		Classes: []Class{ClassBard, ClassSorcerer, ClassWizard}},
	{Name: "Druidcraft", Level: 0, School: SchoolTransmutation, Resolution: SpellResolutionUtility, Range: 30,
		Classes: []Class{ClassDruid}},
	{Name: "Message", Level: 0, School: SchoolTransmutation, Resolution: SpellResolutionUtility, Range: 120,
		Classes: []Class{ClassBard, ClassSorcerer, ClassWizard}},
	{Name: "Thaumaturgy", Level: 0, School: SchoolTransmutation, Resolution: SpellResolutionUtility, Range: 30,
		Classes: []Class{ClassCleric}},
	{Name: "Blade Ward", Level: 0, School: SchoolAbjuration, Resolution: SpellResolutionUtility,
		Classes: []Class{ClassBard, ClassSorcerer, ClassWarlock, ClassWizard}},
	{Name: "True Strike", Level: 0, School: SchoolDivination, Resolution: SpellResolutionUtility,
		Concentration: true, Range: 30,
		Classes: []Class{ClassBard, ClassSorcerer, ClassWarlock, ClassWizard}},

	// --- level 1 ------------------------------------------------------------
	{
		// Never misses, which is why it is Automatic rather than an attack.
		Name: "Magic Missile", Level: 1, School: SchoolEvocation,
		Resolution: SpellResolutionAuto,
		Damage:     DamageDice{Count: 1, Sides: 4, Bonus: 1}, DamageType: DamageForce,
		Projectiles: 3, UpcastProjectiles: 1, Range: 120,
		Classes: []Class{ClassSorcerer, ClassWizard},
	},
	{
		Name: "Burning Hands", Area: true, Level: 1, School: SchoolEvocation,
		Resolution: SpellResolutionSave, SaveAbility: AbilityDexterity, HalfOnSave: true,
		Damage: damage(3, 6), DamageType: DamageFire, UpcastDamage: damage(1, 6), Range: 15,
		Classes: []Class{ClassSorcerer, ClassWizard},
	},
	{
		Name: "Thunderwave", Area: true, Level: 1, School: SchoolEvocation,
		Resolution: SpellResolutionSave, SaveAbility: AbilityConstitution, HalfOnSave: true,
		Damage: damage(2, 8), DamageType: DamageThunder, UpcastDamage: damage(1, 8), Range: 15,
		Classes: []Class{ClassBard, ClassDruid, ClassSorcerer, ClassWizard},
	},
	{
		Name: "Guiding Bolt", Level: 1, School: SchoolEvocation,
		Resolution: SpellResolutionAttack,
		Damage:     damage(4, 6), DamageType: DamageRadiant, UpcastDamage: damage(1, 6), Range: 120,
		Classes: []Class{ClassCleric},
	},
	{
		Name: "Inflict Wounds", Level: 1, School: SchoolNecromancy,
		Resolution: SpellResolutionAttack,
		Damage:     damage(3, 10), DamageType: DamageNecrotic, UpcastDamage: damage(1, 10),
		Classes: []Class{ClassCleric},
	},
	{
		Name: "Witch Bolt", Level: 1, School: SchoolEvocation,
		Resolution: SpellResolutionAttack, Concentration: true,
		Damage: damage(1, 12), DamageType: DamageLightning, UpcastDamage: damage(1, 12), Range: 30,
		Classes: []Class{ClassSorcerer, ClassWarlock, ClassWizard},
	},
	{
		// The hit is not the poisoning: the target then saves, and a failure
		// lasts only until the end of the caster's next turn.
		Name: "Ray of Sickness", Level: 1, School: SchoolNecromancy,
		Resolution: SpellResolutionAttack,
		Damage:     damage(2, 8), DamageType: DamagePoison, UpcastDamage: damage(1, 8),
		Condition: ConditionPoisoned, Range: 60,
		Effect:  SpellEffect{HitSaveAbility: AbilityConstitution, EndsAtCasterTurnEnd: true},
		Classes: []Class{ClassSorcerer, ClassWizard},
	},
	{
		Name: "Cure Wounds", Level: 1, School: SchoolEvocation,
		Resolution: SpellResolutionAuto,
		Healing:    damage(1, 8), UpcastHealing: damage(1, 8), AddsAbilityModifier: true,
		Classes: []Class{ClassBard, ClassCleric, ClassDruid, ClassPaladin, ClassRanger},
	},
	{
		Name: "Healing Word", CastingTime: CostBonusAction, Level: 1, School: SchoolEvocation,
		Resolution: SpellResolutionAuto,
		Healing:    damage(1, 4), UpcastHealing: damage(1, 4), AddsAbilityModifier: true, Range: 60,
		Classes: []Class{ClassBard, ClassCleric, ClassDruid},
	},
	{
		// Not concentration. Easier to resist mid-fight, and broken by harm --
		// read here as damage, the harm the engine can see.
		Name: "Charm Person", Level: 1, School: SchoolEnchantment,
		Resolution: SpellResolutionSave, SaveAbility: AbilityWisdom,
		Condition: ConditionCharmed, Range: 30,
		HumanoidOnly: true, SaveAdvantageInCombat: true,
		Effect:  SpellEffect{EndsOnDamage: true},
		Classes: []Class{ClassBard, ClassDruid, ClassSorcerer, ClassWarlock, ClassWizard},
	},
	{
		// A restrained creature spends its action on a Strength check to
		// tear free; there is no repeated save.
		Name: "Entangle", Area: true, Level: 1, School: SchoolConjuration,
		Resolution: SpellResolutionSave, SaveAbility: AbilityStrength,
		Condition: ConditionRestrained, Concentration: true, Range: 90,
		Effect:  SpellEffect{EscapeAbility: AbilityStrength},
		Classes: []Class{ClassDruid},
	},
	{
		Name: "Faerie Fire", Area: true, Level: 1, School: SchoolEvocation,
		Resolution: SpellResolutionSave, SaveAbility: AbilityDexterity,
		Concentration: true, Range: 60,
		Classes: []Class{ClassBard, ClassDruid},
	},
	{Name: "Shield", CastingTime: CostReaction, Level: 1, School: SchoolAbjuration, Resolution: SpellResolutionUtility,
		Classes: []Class{ClassSorcerer, ClassWizard}},
	{Name: "Mage Armor", Level: 1, School: SchoolAbjuration, Resolution: SpellResolutionUtility,
		Classes: []Class{ClassSorcerer, ClassWizard}},
	{Name: "Bless", Level: 1, School: SchoolEnchantment, Resolution: SpellResolutionUtility,
		Concentration: true, Range: 30,
		Classes: []Class{ClassCleric, ClassPaladin}},
	{Name: "Detect Magic", Level: 1, School: SchoolDivination, Resolution: SpellResolutionUtility,
		Concentration: true, Ritual: true,
		Classes: []Class{ClassBard, ClassCleric, ClassDruid, ClassPaladin, ClassRanger, ClassSorcerer, ClassWizard}},
	{Name: "Hunter's Mark", CastingTime: CostBonusAction, Level: 1, School: SchoolDivination, Resolution: SpellResolutionUtility,
		Concentration: true, Range: 90,
		Classes: []Class{ClassRanger}},
	{Name: "Hex", CastingTime: CostBonusAction, Level: 1, School: SchoolEnchantment, Resolution: SpellResolutionUtility,
		Concentration: true, Range: 90,
		Classes: []Class{ClassWarlock}},
	{Name: "Goodberry", Level: 1, School: SchoolTransmutation, Resolution: SpellResolutionUtility,
		Classes: []Class{ClassDruid, ClassRanger}},
	{Name: "Feather Fall", CastingTime: CostReaction, Level: 1, School: SchoolTransmutation, Resolution: SpellResolutionUtility, Range: 60,
		Classes: []Class{ClassBard, ClassSorcerer, ClassWizard}},
	{Name: "Longstrider", Level: 1, School: SchoolTransmutation, Resolution: SpellResolutionUtility,
		Classes: []Class{ClassBard, ClassDruid, ClassRanger, ClassWizard}},
	{Name: "Comprehend Languages", Level: 1, School: SchoolDivination, Resolution: SpellResolutionUtility,
		Ritual:  true,
		Classes: []Class{ClassBard, ClassSorcerer, ClassWarlock, ClassWizard}},
	{Name: "Disguise Self", Level: 1, School: SchoolIllusion, Resolution: SpellResolutionUtility,
		Classes: []Class{ClassBard, ClassSorcerer, ClassWizard}},
	{Name: "Silent Image", Level: 1, School: SchoolIllusion, Resolution: SpellResolutionUtility,
		Concentration: true, Range: 60,
		Classes: []Class{ClassBard, ClassSorcerer, ClassWizard}},

	// --- level 2 ------------------------------------------------------------
	{
		// Each ray is its own attack roll: it can hit twice and miss once.
		Name: "Scorching Ray", Level: 2, School: SchoolEvocation,
		Resolution: SpellResolutionAttack, Projectiles: 3, UpcastProjectiles: 1,
		Damage: damage(2, 6), DamageType: DamageFire, Range: 120,
		Classes: []Class{ClassSorcerer, ClassWizard},
	},
	{
		Name: "Acid Arrow", Level: 2, School: SchoolEvocation,
		Resolution: SpellResolutionAttack,
		Damage:     damage(4, 4), DamageType: DamageAcid, UpcastDamage: damage(1, 4), Range: 90,
		Classes: []Class{ClassWizard},
	},
	{
		Name: "Shatter", Area: true, Level: 2, School: SchoolEvocation,
		Resolution: SpellResolutionSave, SaveAbility: AbilityConstitution, HalfOnSave: true,
		Damage: damage(3, 8), DamageType: DamageThunder, UpcastDamage: damage(1, 8), Range: 60,
		Classes: []Class{ClassBard, ClassSorcerer, ClassWarlock, ClassWizard},
	},
	{
		Name: "Moonbeam", Area: true, Level: 2, School: SchoolEvocation,
		Resolution: SpellResolutionSave, SaveAbility: AbilityConstitution, HalfOnSave: true,
		Damage: damage(2, 10), DamageType: DamageRadiant, UpcastDamage: damage(1, 10),
		Concentration: true, Range: 120,
		Classes: []Class{ClassDruid},
	},
	{
		Name: "Flaming Sphere", Area: true, Level: 2, School: SchoolConjuration,
		Resolution: SpellResolutionSave, SaveAbility: AbilityDexterity, HalfOnSave: true,
		Damage: damage(2, 6), DamageType: DamageFire, UpcastDamage: damage(1, 6),
		Concentration: true, Range: 60,
		Classes: []Class{ClassDruid, ClassWizard},
	},
	{
		// No attack and no save for the damage itself: it simply burns.
		Name: "Heat Metal", Level: 2, School: SchoolTransmutation,
		Resolution: SpellResolutionAuto,
		Damage:     damage(2, 8), DamageType: DamageFire, UpcastDamage: damage(1, 8),
		Concentration: true, Range: 60,
		Classes: []Class{ClassBard, ClassDruid},
	},
	{
		// Humanoids only, and the victim saves again at the end of each of
		// its turns.
		Name: "Hold Person", Level: 2, School: SchoolEnchantment,
		Resolution: SpellResolutionSave, SaveAbility: AbilityWisdom,
		Condition: ConditionParalyzed, Concentration: true, Range: 60,
		HumanoidOnly: true,
		Effect:       SpellEffect{RepeatSave: true},
		Classes:      []Class{ClassBard, ClassCleric, ClassDruid, ClassSorcerer, ClassWarlock, ClassWizard},
	},
	{
		// Resisted with Dexterity, escaped with Strength.
		Name: "Web", Area: true, Level: 2, School: SchoolConjuration,
		Resolution: SpellResolutionSave, SaveAbility: AbilityDexterity,
		Condition: ConditionRestrained, Concentration: true, Range: 60,
		Effect:  SpellEffect{EscapeAbility: AbilityStrength},
		Classes: []Class{ClassSorcerer, ClassWizard},
	},
	{
		// Suggestion imposes no condition by name. Charmed stands in because
		// a creature that cannot be charmed is immune to it; the course of
		// action itself is the narrator's to describe.
		Name: "Suggestion", Level: 2, School: SchoolEnchantment,
		Resolution: SpellResolutionSave, SaveAbility: AbilityWisdom,
		Condition: ConditionCharmed, Concentration: true, Range: 30,
		Effect:  SpellEffect{EndsOnDamage: true},
		Classes: []Class{ClassBard, ClassSorcerer, ClassWarlock, ClassWizard},
	},
	{Name: "Misty Step", CastingTime: CostBonusAction, Level: 2, School: SchoolConjuration, Resolution: SpellResolutionUtility,
		Classes: []Class{ClassSorcerer, ClassWarlock, ClassWizard}},
	{Name: "Invisibility", Level: 2, School: SchoolIllusion, Resolution: SpellResolutionUtility,
		Concentration: true,
		Classes:       []Class{ClassBard, ClassSorcerer, ClassWarlock, ClassWizard}},
	{Name: "Blur", Level: 2, School: SchoolIllusion, Resolution: SpellResolutionUtility,
		Concentration: true,
		Classes:       []Class{ClassSorcerer, ClassWizard}},
	{Name: "Darkness", Level: 2, School: SchoolEvocation, Resolution: SpellResolutionUtility,
		Concentration: true, Range: 60,
		Classes: []Class{ClassSorcerer, ClassWarlock, ClassWizard}},
	{Name: "Mirror Image", Level: 2, School: SchoolIllusion, Resolution: SpellResolutionUtility,
		Classes: []Class{ClassSorcerer, ClassWarlock, ClassWizard}},
	{Name: "Lesser Restoration", Level: 2, School: SchoolAbjuration, Resolution: SpellResolutionUtility,
		Classes: []Class{ClassBard, ClassCleric, ClassDruid, ClassPaladin, ClassRanger}},
	{Name: "Aid", Level: 2, School: SchoolAbjuration, Resolution: SpellResolutionUtility, Range: 30,
		Classes: []Class{ClassCleric, ClassPaladin}},
	{Name: "Pass Without Trace", Level: 2, School: SchoolAbjuration, Resolution: SpellResolutionUtility,
		Concentration: true,
		Classes:       []Class{ClassDruid, ClassRanger}},
	{Name: "Magic Weapon", CastingTime: CostBonusAction, Level: 2, School: SchoolTransmutation, Resolution: SpellResolutionUtility,
		Concentration: true,
		Classes:       []Class{ClassPaladin, ClassWizard}},
	{Name: "Spike Growth", Level: 2, School: SchoolTransmutation, Resolution: SpellResolutionUtility,
		Concentration: true, Range: 150,
		Classes: []Class{ClassDruid, ClassRanger}},

	// --- level 3 ------------------------------------------------------------
	{
		Name: "Fireball", Area: true, Level: 3, School: SchoolEvocation,
		Resolution: SpellResolutionSave, SaveAbility: AbilityDexterity, HalfOnSave: true,
		Damage: damage(8, 6), DamageType: DamageFire, UpcastDamage: damage(1, 6), Range: 150,
		Classes: []Class{ClassSorcerer, ClassWizard},
	},
	{
		Name: "Lightning Bolt", Area: true, Level: 3, School: SchoolEvocation,
		Resolution: SpellResolutionSave, SaveAbility: AbilityDexterity, HalfOnSave: true,
		Damage: damage(8, 6), DamageType: DamageLightning, UpcastDamage: damage(1, 6), Range: 100,
		Classes: []Class{ClassSorcerer, ClassWizard},
	},
	{
		Name: "Spirit Guardians", Area: true, Level: 3, School: SchoolConjuration,
		Resolution: SpellResolutionSave, SaveAbility: AbilityWisdom, HalfOnSave: true,
		Damage: damage(3, 8), DamageType: DamageRadiant, UpcastDamage: damage(1, 8),
		Concentration: true, Range: 15,
		Classes: []Class{ClassCleric},
	},
	{
		Name: "Call Lightning", Area: true, Level: 3, School: SchoolConjuration,
		Resolution: SpellResolutionSave, SaveAbility: AbilityDexterity, HalfOnSave: true,
		Damage: damage(3, 10), DamageType: DamageLightning, UpcastDamage: damage(1, 10),
		Concentration: true, Range: 120,
		Classes: []Class{ClassDruid},
	},
	{
		Name: "Vampiric Touch", Level: 3, School: SchoolNecromancy,
		Resolution: SpellResolutionAttack,
		Damage:     damage(3, 6), DamageType: DamageNecrotic, UpcastDamage: damage(1, 6),
		Concentration: true,
		Classes:       []Class{ClassWarlock, ClassWizard},
	},
	{
		// A frightened creature must Dash away on each of its turns, and saves
		// again only once it is out of sight -- read as a turn spent fleeing.
		Name: "Fear", Area: true, Level: 3, School: SchoolIllusion,
		Resolution: SpellResolutionSave, SaveAbility: AbilityWisdom,
		Condition: ConditionFrightened, Concentration: true, Range: 30,
		Effect:  SpellEffect{CompelsFlight: true, RepeatSaveWhenFleeing: true},
		Classes: []Class{ClassBard, ClassSorcerer, ClassWarlock, ClassWizard},
	},
	{
		// Charmed, incapacitated and rooted -- and over the moment the
		// creature takes any damage.
		Name: "Hypnotic Pattern", Area: true, Level: 3, School: SchoolIllusion,
		Resolution: SpellResolutionSave, SaveAbility: AbilityWisdom,
		Condition: ConditionCharmed, Concentration: true, Range: 120,
		Effect: SpellEffect{
			AlsoImposes:  []Condition{ConditionIncapacitated},
			EndsOnDamage: true, SpeedZero: true,
		},
		Classes: []Class{ClassBard, ClassSorcerer, ClassWarlock, ClassWizard},
	},
	{
		Name: "Stinking Cloud", Area: true, Level: 3, School: SchoolConjuration,
		Resolution: SpellResolutionSave, SaveAbility: AbilityConstitution,
		Concentration: true, Range: 90,
		Classes: []Class{ClassBard, ClassSorcerer, ClassWizard},
	},
	{
		Name: "Slow", Level: 3, School: SchoolTransmutation,
		Resolution: SpellResolutionSave, SaveAbility: AbilityWisdom,
		Concentration: true, Range: 120,
		Classes: []Class{ClassSorcerer, ClassWizard},
	},
	{Name: "Counterspell", CastingTime: CostReaction, Level: 3, School: SchoolAbjuration, Resolution: SpellResolutionUtility, Range: 60,
		Classes: []Class{ClassSorcerer, ClassWarlock, ClassWizard}},
	{Name: "Dispel Magic", Level: 3, School: SchoolAbjuration, Resolution: SpellResolutionUtility, Range: 120,
		Classes: []Class{ClassBard, ClassCleric, ClassDruid, ClassPaladin, ClassSorcerer, ClassWarlock, ClassWizard}},
	{Name: "Fly", Level: 3, School: SchoolTransmutation, Resolution: SpellResolutionUtility,
		Concentration: true,
		Classes:       []Class{ClassSorcerer, ClassWarlock, ClassWizard}},
	{Name: "Haste", Level: 3, School: SchoolTransmutation, Resolution: SpellResolutionUtility,
		Concentration: true, Range: 30,
		Classes: []Class{ClassSorcerer, ClassWizard}},
	{Name: "Revivify", Level: 3, School: SchoolNecromancy, Resolution: SpellResolutionUtility,
		Classes: []Class{ClassCleric, ClassPaladin}},
	{Name: "Water Breathing", Level: 3, School: SchoolTransmutation, Resolution: SpellResolutionUtility,
		Ritual: true, Range: 30,
		Classes: []Class{ClassDruid, ClassRanger, ClassSorcerer, ClassWizard}},
	{Name: "Major Image", Level: 3, School: SchoolIllusion, Resolution: SpellResolutionUtility,
		Concentration: true, Range: 120,
		Classes: []Class{ClassBard, ClassSorcerer, ClassWarlock, ClassWizard}},
	{Name: "Animate Dead", CastingTime: CostLonger, Level: 3, School: SchoolNecromancy, Resolution: SpellResolutionUtility, Range: 10,
		Classes: []Class{ClassCleric, ClassWizard}},

	// --- level 4 ------------------------------------------------------------
	{
		Name: "Blight", Level: 4, School: SchoolNecromancy,
		Resolution: SpellResolutionSave, SaveAbility: AbilityConstitution, HalfOnSave: true,
		Damage: damage(8, 8), DamageType: DamageNecrotic, UpcastDamage: damage(1, 8), Range: 30,
		Classes: []Class{ClassDruid, ClassSorcerer, ClassWarlock, ClassWizard},
	},
	{
		// Restrained, and torn free of with Strength or squirmed out of with
		// Dexterity -- the creature's choice, which is why the spell carries both.
		Name: "Evard's Black Tentacles", Area: true, Level: 4, School: SchoolConjuration,
		Resolution: SpellResolutionSave, SaveAbility: AbilityDexterity,
		Damage: damage(3, 6), DamageType: DamageBludgeoning,
		Condition: ConditionRestrained, Concentration: true, Range: 90,
		Effect:  SpellEffect{EscapeAbility: AbilityStrength, EscapeAbilityAlt: AbilityDexterity},
		Classes: []Class{ClassWizard},
	},
	{
		Name: "Greater Invisibility", Level: 4, School: SchoolIllusion,
		Resolution: SpellResolutionAuto,
		Condition:  ConditionInvisible, Concentration: true,
		Classes: []Class{ClassBard, ClassSorcerer, ClassWizard},
	},
	{Name: "Death Ward", Level: 4, School: SchoolAbjuration, Resolution: SpellResolutionUtility,
		Classes: []Class{ClassCleric, ClassPaladin}},
	{Name: "Freedom of Movement", Level: 4, School: SchoolAbjuration, Resolution: SpellResolutionUtility,
		Classes: []Class{ClassBard, ClassCleric, ClassDruid, ClassRanger}},
	{Name: "Dimension Door", Level: 4, School: SchoolConjuration, Resolution: SpellResolutionUtility, Range: 500,
		Classes: []Class{ClassBard, ClassSorcerer, ClassWarlock, ClassWizard}},
	{Name: "Stoneskin", Level: 4, School: SchoolAbjuration, Resolution: SpellResolutionUtility,
		Concentration: true,
		Classes:       []Class{ClassBarbarian, ClassDruid, ClassRanger, ClassSorcerer, ClassWizard}},
	{Name: "Locate Creature", Level: 4, School: SchoolDivination, Resolution: SpellResolutionUtility,
		Concentration: true,
		Classes:       []Class{ClassBard, ClassCleric, ClassDruid, ClassPaladin, ClassRanger, ClassWizard}},
	{Name: "Arcane Eye", Level: 4, School: SchoolDivination, Resolution: SpellResolutionUtility,
		Concentration: true, Range: 30,
		Classes: []Class{ClassWizard}},
	{Name: "Divination", CastingTime: CostLonger, Level: 4, School: SchoolDivination, Resolution: SpellResolutionUtility,
		Ritual: true, Classes: []Class{ClassCleric}},

	// --- level 5 ------------------------------------------------------------
	{
		Name: "Cone of Cold", Area: true, Level: 5, School: SchoolEvocation,
		Resolution: SpellResolutionSave, SaveAbility: AbilityConstitution, HalfOnSave: true,
		Damage: damage(8, 8), DamageType: DamageCold, UpcastDamage: damage(1, 8), Range: 60,
		Classes: []Class{ClassSorcerer, ClassWizard},
	},
	{
		// Anything but the undead, and the victim saves again at the end of each
		// of its turns.
		Name: "Hold Monster", Level: 5, School: SchoolEnchantment,
		Resolution: SpellResolutionSave, SaveAbility: AbilityWisdom,
		Condition: ConditionParalyzed, Concentration: true, Range: 90,
		ExcludesTypes: []string{"undead"},
		Effect:        SpellEffect{RepeatSave: true},
		Classes:       []Class{ClassBard, ClassSorcerer, ClassWarlock, ClassWizard},
	},
	{
		Name: "Cloudkill", Area: true, Level: 5, School: SchoolConjuration,
		Resolution: SpellResolutionSave, SaveAbility: AbilityConstitution, HalfOnSave: true,
		Damage: damage(5, 8), DamageType: DamagePoison, UpcastDamage: damage(1, 8),
		Concentration: true, Range: 120,
		Classes: []Class{ClassSorcerer, ClassWizard},
	},
	{
		Name: "Insect Plague", Area: true, Level: 5, School: SchoolConjuration,
		Resolution: SpellResolutionSave, SaveAbility: AbilityConstitution, HalfOnSave: true,
		Damage: damage(4, 10), DamageType: DamagePiercing, UpcastDamage: damage(1, 10),
		Concentration: true, Range: 300,
		Classes: []Class{ClassCleric, ClassDruid, ClassSorcerer},
	},
	{Name: "Greater Restoration", Level: 5, School: SchoolAbjuration, Resolution: SpellResolutionUtility,
		Classes: []Class{ClassBard, ClassCleric, ClassDruid}},
	{Name: "Raise Dead", CastingTime: CostLonger, Level: 5, School: SchoolNecromancy, Resolution: SpellResolutionUtility,
		Classes: []Class{ClassBard, ClassCleric, ClassPaladin}},
	{Name: "Wall of Force", Level: 5, School: SchoolEvocation, Resolution: SpellResolutionUtility,
		Concentration: true, Range: 120,
		Classes: []Class{ClassWizard}},
	{Name: "Telekinesis", Level: 5, School: SchoolTransmutation, Resolution: SpellResolutionUtility,
		Concentration: true, Range: 60,
		Classes: []Class{ClassSorcerer, ClassWizard}},
	{Name: "Scrying", CastingTime: CostLonger, Level: 5, School: SchoolDivination, Resolution: SpellResolutionUtility,
		Concentration: true,
		Classes:       []Class{ClassBard, ClassCleric, ClassDruid, ClassWarlock, ClassWizard}},

	// --- level 6 ------------------------------------------------------------
	{
		// The one that does not halve: dust, or nothing at all.
		Name: "Disintegrate", Level: 6, School: SchoolTransmutation,
		Resolution: SpellResolutionSave, SaveAbility: AbilityDexterity,
		Damage:     DamageDice{Count: 10, Sides: 6, Bonus: 40},
		DamageType: DamageForce, UpcastDamage: damage(3, 6), Range: 60,
		Classes: []Class{ClassSorcerer, ClassWizard},
	},
	{
		Name: "Circle of Death", Area: true, Level: 6, School: SchoolNecromancy,
		Resolution: SpellResolutionSave, SaveAbility: AbilityConstitution, HalfOnSave: true,
		Damage: damage(8, 6), DamageType: DamageNecrotic, UpcastDamage: damage(2, 6), Range: 150,
		Classes: []Class{ClassSorcerer, ClassWarlock, ClassWizard},
	},
	{
		// Blinded until the caster's next turn -- the same clause Ray of
		// Sickness uses, and nothing like the minute Sunburst costs.
		Name: "Sunbeam", Area: true, Level: 6, School: SchoolEvocation,
		Resolution: SpellResolutionSave, SaveAbility: AbilityConstitution, HalfOnSave: true,
		Damage: damage(6, 8), DamageType: DamageRadiant,
		Condition: ConditionBlinded, Concentration: true, Range: 60,
		Effect:  SpellEffect{EndsAtCasterTurnStart: true},
		Classes: []Class{ClassDruid, ClassSorcerer, ClassWizard},
	},
	{
		Name: "Otiluke's Freezing Sphere", Area: true, Level: 6, School: SchoolEvocation,
		Resolution: SpellResolutionSave, SaveAbility: AbilityConstitution, HalfOnSave: true,
		Damage: damage(10, 6), DamageType: DamageCold, UpcastDamage: damage(1, 6), Range: 300,
		Classes: []Class{ClassWizard},
	},
	{
		// A flat seventy hit points, and ten more for every level above sixth.
		Name: "Heal", Level: 6, School: SchoolEvocation,
		Resolution: SpellResolutionAuto,
		Healing:    DamageDice{Bonus: 70}, UpcastHealing: DamageDice{Bonus: 10}, Range: 60,
		Classes: []Class{ClassCleric, ClassDruid},
	},
	{Name: "True Seeing", Level: 6, School: SchoolDivination, Resolution: SpellResolutionUtility,
		Classes: []Class{ClassBard, ClassCleric, ClassSorcerer, ClassWarlock, ClassWizard}},
	{Name: "Globe of Invulnerability", Level: 6, School: SchoolAbjuration, Resolution: SpellResolutionUtility,
		Concentration: true,
		Classes:       []Class{ClassSorcerer, ClassWizard}},
	{Name: "Heroes' Feast", CastingTime: CostLonger, Level: 6, School: SchoolConjuration, Resolution: SpellResolutionUtility, Range: 30,
		Classes: []Class{ClassCleric, ClassDruid}},

	// --- level 7 ------------------------------------------------------------
	{
		Name: "Finger of Death", Level: 7, School: SchoolNecromancy,
		Resolution: SpellResolutionSave, SaveAbility: AbilityConstitution, HalfOnSave: true,
		Damage:     DamageDice{Count: 7, Sides: 8, Bonus: 30},
		DamageType: DamageNecrotic, Range: 60,
		Classes: []Class{ClassSorcerer, ClassWarlock, ClassWizard},
	},
	{
		Name: "Fire Storm", Area: true, Level: 7, School: SchoolEvocation,
		Resolution: SpellResolutionSave, SaveAbility: AbilityDexterity, HalfOnSave: true,
		Damage: damage(7, 10), DamageType: DamageFire, Range: 150,
		Classes: []Class{ClassCleric, ClassDruid, ClassSorcerer},
	},
	{
		Name: "Regenerate", CastingTime: CostLonger, Level: 7, School: SchoolTransmutation,
		Resolution: SpellResolutionAuto,
		Healing:    DamageDice{Count: 4, Sides: 8, Bonus: 15},
		Classes:    []Class{ClassBard, ClassCleric, ClassDruid},
	},
	{Name: "Teleport", Level: 7, School: SchoolConjuration, Resolution: SpellResolutionUtility, Range: 10,
		Classes: []Class{ClassBard, ClassSorcerer, ClassWizard}},
	{Name: "Resurrection", CastingTime: CostLonger, Level: 7, School: SchoolNecromancy, Resolution: SpellResolutionUtility,
		Classes: []Class{ClassBard, ClassCleric}},
	{Name: "Etherealness", Level: 7, School: SchoolTransmutation, Resolution: SpellResolutionUtility,
		Classes: []Class{ClassBard, ClassCleric, ClassSorcerer, ClassWarlock, ClassWizard}},

	// --- level 8 ------------------------------------------------------------
	{
		// Blinded for a minute, with a save at the end of each of its turns.
		Name: "Sunburst", Area: true, Level: 8, School: SchoolEvocation,
		Resolution: SpellResolutionSave, SaveAbility: AbilityConstitution, HalfOnSave: true,
		Damage: damage(12, 6), DamageType: DamageRadiant,
		Condition: ConditionBlinded, Range: 150,
		Effect:  SpellEffect{RepeatSave: true},
		Classes: []Class{ClassDruid, ClassSorcerer, ClassWizard},
	},
	{
		Name: "Incendiary Cloud", Area: true, Level: 8, School: SchoolConjuration,
		Resolution: SpellResolutionSave, SaveAbility: AbilityDexterity, HalfOnSave: true,
		Damage: damage(10, 8), DamageType: DamageFire,
		Concentration: true, Range: 150,
		Classes: []Class{ClassSorcerer, ClassWizard},
	},
	{Name: "Antimagic Field", Level: 8, School: SchoolAbjuration, Resolution: SpellResolutionUtility,
		Concentration: true,
		Classes:       []Class{ClassCleric, ClassWizard}},
	{Name: "Mind Blank", Level: 8, School: SchoolAbjuration, Resolution: SpellResolutionUtility,
		Classes: []Class{ClassBard, ClassWizard}},

	// --- level 9 ------------------------------------------------------------
	{Name: "Time Stop", Level: 9, School: SchoolTransmutation, Resolution: SpellResolutionUtility,
		Classes: []Class{ClassSorcerer, ClassWizard}},
	{Name: "Wish", Level: 9, School: SchoolConjuration, Resolution: SpellResolutionUtility,
		Classes: []Class{ClassSorcerer, ClassWizard}},
	{Name: "Foresight", CastingTime: CostLonger, Level: 9, School: SchoolDivination, Resolution: SpellResolutionUtility,
		Classes: []Class{ClassBard, ClassDruid, ClassWarlock, ClassWizard}},
	{Name: "True Resurrection", CastingTime: CostLonger, Level: 9, School: SchoolNecromancy, Resolution: SpellResolutionUtility,
		Classes: []Class{ClassCleric, ClassDruid}},
}

// SpellTable is every spell this system can resolve, keyed by slug.
var SpellTable = buildSpellTable()

func buildSpellTable() map[string]SpellDefinition {
	table := make(map[string]SpellDefinition, len(spells))
	for _, def := range spells {
		def.Key = SpellKey(def.Name)
		def.Source = SourcePHB
		table[def.Key] = def
	}
	return table
}
