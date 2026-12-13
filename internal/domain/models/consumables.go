package models

import "strings"

// What using an item does.
//
// An inventory entry could say a character was carrying a Potion of Healing and
// nothing could drink it: using an item fell through to plain narration, so the
// potion healed nobody and was never used up. Weapons and armour carry their
// mechanics on the item; this is the same for consumables.

// ConsumableProperties is what one use of an item does.
type ConsumableProperties struct {
	// Healing is rolled and restored: a Potion of Healing's 2d4+2.
	Healing DamageDice `json:"healing,omitempty" bson:"healing,omitempty"`

	// Note is what the item does when there is nothing to roll -- antitoxin's
	// hour of advantage on poison saves. It is described, never resolved, and
	// saying so is better than approximating a rule the engine cannot apply.
	Note string `json:"note,omitempty" bson:"note,omitempty"`
}

// Resolvable reports whether the engine has anything to roll for this item.
func (c ConsumableProperties) Resolvable() bool { return !c.Healing.IsZero() }

// consumables is the SRD catalogue this system can resolve.
//
// It is a fallback, not a source of truth: a campaign's own items carry their
// own block, and anything absent from here is not illegal -- only unresolvable,
// which means narrated. Potions whose mechanics this model cannot express
// faithfully (Heroism's bless, Fire Breathing's aimed exhalation) are left out
// rather than half-applied.
var consumables = map[string]ConsumableProperties{
	"potion_of_healing":          {Healing: DamageDice{Count: 2, Sides: 4, Bonus: 2}},
	"potion_of_greater_healing":  {Healing: DamageDice{Count: 4, Sides: 4, Bonus: 4}},
	"potion_of_superior_healing": {Healing: DamageDice{Count: 8, Sides: 4, Bonus: 8}},
	"potion_of_supreme_healing":  {Healing: DamageDice{Count: 10, Sides: 4, Bonus: 20}},
	"antitoxin": {Note: "advantage on saving throws against poison for one hour, " +
		"which nothing here tracks -- describe it and remember it at the table"},
}

// ConsumableKey slugs an item name into its catalogue key.
func ConsumableKey(name string) string {
	return strings.NewReplacer(" ", "_", "'", "", "-", "_").
		Replace(strings.ToLower(strings.TrimSpace(name)))
}

// ConsumableByName looks a consumable up by display name or key.
func ConsumableByName(name string) (ConsumableProperties, bool) {
	effect, ok := consumables[ConsumableKey(name)]
	return effect, ok
}

// Effect is what using this item does: its own block when it has one, the
// catalogue's entry otherwise.
func (i InventoryItem) Effect() (ConsumableProperties, bool) {
	if i.Consumable != nil {
		return *i.Consumable, true
	}
	if effect, ok := ConsumableByName(i.Name); ok {
		return effect, true
	}
	if i.Key != "" {
		if effect, ok := ConsumableByName(i.Key); ok {
			return effect, true
		}
	}
	return ConsumableProperties{}, false
}

// IsConsumable reports an item a use spends. Kind is what a DM sets; the
// catalogue covers an entry typed by name alone.
func (i InventoryItem) IsConsumable() bool {
	if i.Kind == ItemConsumable {
		return true
	}
	_, known := i.Effect()
	return known
}

// ItemByName finds what the player named among the things they carry.
//
// Equipment is searched too: a potion tucked into a belt pouch is as drinkable
// as one in the pack.
func (c *Character) ItemByName(name string) (InventoryItem, bool) {
	wanted := strings.TrimSpace(name)
	if wanted == "" {
		return InventoryItem{}, false
	}
	for _, group := range [][]InventoryItem{c.Inventory, c.Equipment.Weapons, c.Equipment.Accessories} {
		for _, item := range group {
			if strings.EqualFold(item.Name, wanted) || (item.Key != "" && strings.EqualFold(item.Key, wanted)) {
				return item, true
			}
		}
	}
	return InventoryItem{}, false
}

// ConsumeItem spends one of a stack, removing the entry when the last one goes.
func (c *Character) ConsumeItem(itemID string) error {
	for i := range c.Inventory {
		if c.Inventory[i].ItemID != itemID {
			continue
		}
		if c.Inventory[i].Quantity > 1 {
			c.Inventory[i].Quantity--
			return nil
		}
		c.Inventory = append(c.Inventory[:i], c.Inventory[i+1:]...)
		return nil
	}
	return NotFound("item " + itemID)
}
