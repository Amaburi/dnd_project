package models

import "testing"

// The four healing potions are the consumables a table actually reaches for.
func TestHealingPotionsCarryTheirDice(t *testing.T) {
	cases := map[string]DamageDice{
		"Potion of Healing":          {Count: 2, Sides: 4, Bonus: 2},
		"Potion of Greater Healing":  {Count: 4, Sides: 4, Bonus: 4},
		"Potion of Superior Healing": {Count: 8, Sides: 4, Bonus: 8},
		"Potion of Supreme Healing":  {Count: 10, Sides: 4, Bonus: 20},
	}
	for name, want := range cases {
		effect, ok := ConsumableByName(name)
		if !ok {
			t.Errorf("%s is not in the catalogue", name)
			continue
		}
		if effect.Healing != want {
			t.Errorf("%s heals %s, want %s", name, effect.Healing, want)
		}
		if !effect.Resolvable() {
			t.Errorf("%s has nothing to roll", name)
		}
	}

	// Antitoxin is a consumable the engine cannot resolve: it is described,
	// not rolled, and saying so is the point of the entry.
	antitoxin, ok := ConsumableByName("Antitoxin")
	if !ok || antitoxin.Resolvable() || antitoxin.Note == "" {
		t.Errorf("antitoxin = %+v, want an entry with nothing to roll and a note", antitoxin)
	}
}

// An item's own block is its mechanics; the catalogue is only a fallback for
// an inventory entry a DM typed by name.
func TestAnItemsOwnMechanicsWinOverTheCatalogue(t *testing.T) {
	named := InventoryItem{Name: "Potion of Healing", Kind: ItemConsumable, Quantity: 1}
	effect, ok := named.Effect()
	if !ok || effect.Healing.Count != 2 {
		t.Errorf("a potion known only by name resolved to %+v", effect)
	}

	brewed := InventoryItem{
		Name: "Potion of Healing", Kind: ItemConsumable, Quantity: 1,
		Consumable: &ConsumableProperties{Healing: DamageDice{Count: 1, Sides: 8}},
	}
	if effect, _ := brewed.Effect(); effect.Healing.Count != 1 {
		t.Errorf("the DM's own recipe was overruled by the catalogue: %+v", effect)
	}

	if _, ok := (InventoryItem{Name: "Torch", Kind: ItemGear}).Effect(); ok {
		t.Error("a torch has mechanics")
	}
}

// Drinking a potion uses it up.
func TestConsumingAnItemTakesOneFromTheStack(t *testing.T) {
	c := &Character{Name: "Thistle", Inventory: []InventoryItem{
		{ItemID: "p1", Name: "Potion of Healing", Kind: ItemConsumable, Quantity: 3},
		{ItemID: "t1", Name: "Torch", Kind: ItemGear, Quantity: 1},
	}}

	if err := c.ConsumeItem("p1"); err != nil {
		t.Fatalf("ConsumeItem: %v", err)
	}
	if c.Inventory[0].Quantity != 2 {
		t.Errorf("%d potions left, want 2", c.Inventory[0].Quantity)
	}

	for i := 0; i < 2; i++ {
		if err := c.ConsumeItem("p1"); err != nil {
			t.Fatalf("ConsumeItem: %v", err)
		}
	}
	if len(c.Inventory) != 1 || c.Inventory[0].ItemID != "t1" {
		t.Errorf("inventory = %+v, want the empty potion stack gone", c.Inventory)
	}
	if err := c.ConsumeItem("p1"); err == nil {
		t.Error("an item the character does not have was consumed")
	}
}

// Finding what the player named: by name, case-insensitively, from what they
// are actually carrying.
func TestFindingAnItemByName(t *testing.T) {
	c := &Character{Inventory: []InventoryItem{
		{ItemID: "p1", Name: "Potion of Healing", Kind: ItemConsumable, Quantity: 1},
	}}
	if item, ok := c.ItemByName("potion of healing"); !ok || item.ItemID != "p1" {
		t.Errorf("looking up a potion by name gave %+v", item)
	}
	if _, ok := c.ItemByName("Potion of Invisibility"); ok {
		t.Error("a potion the character is not carrying was found")
	}
}
