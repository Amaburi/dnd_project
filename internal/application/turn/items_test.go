package turn

import (
	"context"
	"strings"
	"testing"

	"github.com/dnd-campaign/manager/internal/domain/models"
)

func potions(n int) models.InventoryItem {
	return models.InventoryItem{ItemID: "p1", Name: "Potion of Healing", Kind: models.ItemConsumable, Quantity: n, Weight: 0.5}
}

const drinkPotion = `{"action":"use_item","item":"Potion of Healing","confidence":"high"}`

// The gap: using an item fell through to plain narration, so a potion healed
// nobody and was never used up.
func TestDrinkingAPotionHealsAndSpendsIt(t *testing.T) {
	h := inFight(newHarness(t, drinkPotion, "You knock the potion back."))
	h.characters.character.Inventory = append(h.characters.character.Inventory, potions(2))
	h.characters.character.CombatStats.HitPoints.Current = 10
	h.combatant("ch1").HitPoints.Current = 10
	h.dice(3, 3)

	result, err := h.service.TakeAction(context.Background(), request("I drink a healing potion"))
	if err != nil || result.NeedsClarification {
		t.Fatalf("drinking failed: %v %q", err, result.Clarification)
	}
	if result.ItemUse == nil || result.ItemUse.Healing != 8 {
		t.Fatalf("item use = %+v, want 8 hit points restored", result.ItemUse)
	}
	if written, ok := h.characters.hpWrites["ch1"]; !ok || written.Current != 18 {
		t.Errorf("the healing was not persisted: %+v", written)
	}
	// The potion is gone, and the encounter's copy of the drinker heals too.
	if len(h.characters.inventoryWrites) != 1 || h.characters.inventoryWrites[0][1].Quantity != 1 {
		t.Errorf("inventory writes = %+v, want one potion left", h.characters.inventoryWrites)
	}
	if h.combatant("ch1").HitPoints.Current != 18 {
		t.Errorf("the encounter still has the drinker at %d hit points", h.combatant("ch1").HitPoints.Current)
	}
	if !h.combatant("ch1").ActionUsed {
		t.Error("drinking a potion is an action and spent none")
	}
	if len(h.events.appended) != 1 {
		t.Errorf("logged %d events, want the drink recorded", len(h.events.appended))
	}
}

// A potion poured into an unconscious ally is what potions are mostly for.
func TestPouringAPotionIntoAnAllysMouth(t *testing.T) {
	h := newHarness(t,
		`{"action":"use_item","item":"Potion of Healing","target":"Wren","confidence":"high"}`,
		"Wren coughs and comes round.")
	h.characters.character.Inventory = append(h.characters.character.Inventory, potions(1))
	wren := hero()
	wren.CharacterID, wren.Name = "ch2", "Wren"
	wren.CombatStats.HitPoints = models.HitPoints{Current: 0, Maximum: 33}
	h.characters.party = []*models.Character{wren}
	h.dice(4, 4)

	result, err := h.service.TakeAction(context.Background(), request("I pour a potion down Wren's throat"))
	if err != nil || result.NeedsClarification {
		t.Fatalf("the potion failed: %v %q", err, result.Clarification)
	}
	if result.ItemUse == nil || result.ItemUse.Target != "Wren" {
		t.Fatalf("item use = %+v, want Wren healed", result.ItemUse)
	}
	if written, ok := h.characters.hpWrites["ch2"]; !ok || written.Current != 10 {
		t.Errorf("Wren is at %+v, want 10 hit points", written)
	}
	if len(h.characters.inventoryWrites) != 1 || len(h.characters.inventoryWrites[0]) != 1 {
		t.Errorf("the empty potion stack was not removed: %+v", h.characters.inventoryWrites)
	}
}

// A torch has no numbers behind it. It is described, not resolved -- and not
// used up either.
func TestUsingAnItemWithNothingToRollIsNarrated(t *testing.T) {
	h := newHarness(t, `{"action":"use_item","item":"Torch","confidence":"high"}`, "You raise the torch.")
	h.characters.character.Inventory = append(h.characters.character.Inventory,
		models.InventoryItem{ItemID: "t1", Name: "Torch", Kind: models.ItemGear, Quantity: 2})

	result, err := h.service.TakeAction(context.Background(), request("I light a torch"))
	if err != nil || result.NeedsClarification {
		t.Fatalf("using the torch failed: %v %q", err, result.Clarification)
	}
	if result.ItemUse != nil {
		t.Errorf("the engine resolved a torch: %+v", result.ItemUse)
	}
	if result.Narration == "" {
		t.Error("nothing was narrated")
	}
	if len(h.characters.inventoryWrites) != 0 {
		t.Error("the torch was used up")
	}
}

// Antitoxin is a consumable with nothing to roll: described, and still drunk.
func TestAConsumableWithNothingToRollIsStillUsedUp(t *testing.T) {
	h := newHarness(t, `{"action":"use_item","item":"Antitoxin","confidence":"high"}`, "You choke the stuff down.")
	h.characters.character.Inventory = append(h.characters.character.Inventory,
		models.InventoryItem{ItemID: "a1", Name: "Antitoxin", Kind: models.ItemConsumable, Quantity: 1})

	result, err := h.service.TakeAction(context.Background(), request("I drink the antitoxin"))
	if err != nil || result.NeedsClarification {
		t.Fatalf("the antitoxin failed: %v %q", err, result.Clarification)
	}
	if result.ItemUse != nil {
		t.Error("the engine rolled something for antitoxin")
	}
	if len(h.characters.inventoryWrites) != 1 || len(h.characters.inventoryWrites[0]) != 1 {
		t.Errorf("the antitoxin was not used up: %+v", h.characters.inventoryWrites)
	}
}

// Naming something the character is not carrying is refused, and costs nothing.
func TestAPotionYouAreNotCarryingIsRefused(t *testing.T) {
	h := inFight(newHarness(t, drinkPotion))

	result, err := h.service.TakeAction(context.Background(), request("I drink a healing potion"))
	if err != nil {
		t.Fatalf("TakeAction: %v", err)
	}
	if !result.NeedsClarification || !strings.Contains(result.Clarification, "Potion of Healing") {
		t.Fatalf("result = %+v, want a refusal naming the potion", result.Clarification)
	}
	if h.combatant("ch1").ActionUsed {
		t.Error("a refused use spent the action")
	}
}

// The dead are beyond potions, and the refusal must not spend one.
func TestAPotionIsNotWastedOnTheDead(t *testing.T) {
	h := newHarness(t,
		`{"action":"use_item","item":"Potion of Healing","target":"Wren","confidence":"high"}`)
	h.characters.character.Inventory = append(h.characters.character.Inventory, potions(1))
	wren := hero()
	wren.CharacterID, wren.Name = "ch2", "Wren"
	wren.CombatStats.HitPoints = models.HitPoints{Current: 0, Maximum: 33}
	wren.CombatStats.DeathSaves = models.DeathSaves{Failures: 3}
	h.characters.party = []*models.Character{wren}

	result, err := h.service.TakeAction(context.Background(), request("I give Wren a potion"))
	if err != nil {
		t.Fatalf("TakeAction: %v", err)
	}
	if !result.NeedsClarification {
		t.Fatalf("a potion was poured into a corpse: %+v", result.ItemUse)
	}
	if len(h.characters.inventoryWrites) != 0 {
		t.Error("the refused use spent the potion")
	}
}

// Regaining even one hit point ends dying -- on the sheet as well as in the
// fight. A revived character used to keep the failures that nearly killed them,
// so the next time they went down they started two thirds of the way to dead.
func TestRevivingAnAllyClearsTheirDeathSaves(t *testing.T) {
	h := newHarness(t,
		`{"action":"use_item","item":"Potion of Healing","target":"Wren","confidence":"high"}`,
		"Wren gasps back into the world.")
	h.characters.character.Inventory = append(h.characters.character.Inventory, potions(1))
	wren := hero()
	wren.CharacterID, wren.Name = "ch2", "Wren"
	wren.CombatStats.HitPoints = models.HitPoints{Current: 0, Maximum: 33}
	wren.CombatStats.DeathSaves = models.DeathSaves{Failures: 2, Successes: 1}
	h.characters.party = []*models.Character{wren}
	h.dice(2, 2)

	if result, err := h.service.TakeAction(context.Background(), request("I give Wren a potion")); err != nil || result.NeedsClarification {
		t.Fatalf("the potion failed: %v %q", err, result.Clarification)
	}
	saves, ok := h.characters.saveWrites["ch2"]
	if !ok {
		t.Fatal("no death saves were written back")
	}
	if saves.Failures != 0 || saves.Successes != 0 {
		t.Errorf("death saves persisted as %+v, want cleared", saves)
	}
	if wren.CombatStats.DeathSaves.Failures != 0 {
		t.Error("the sheet in memory still carries the failures")
	}
}
