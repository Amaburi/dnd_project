package rules

import (
	"strings"
	"testing"

	"github.com/dnd-campaign/manager/internal/domain/models"
)

func potion(name string, quantity int) models.InventoryItem {
	return models.InventoryItem{ItemID: "p1", Name: name, Kind: models.ItemConsumable, Quantity: quantity}
}

// The gap: a potion was narrated and healed nothing.
func TestDrinkingAPotionHeals(t *testing.T) {
	hurt := dummy(12, 30)
	hurt.HitPoints.Current = 4

	// 2d4+2 with both dice on 3.
	result, err := scripted(3, 3).UseItem(rogue(), potion("Potion of Healing", 1), hurt)
	if err != nil {
		t.Fatalf("UseItem: %v", err)
	}
	if result.Healing != 8 || hurt.HitPoints.Current != 12 {
		t.Errorf("healed %d to %d hit points, want 8 to 12", result.Healing, hurt.HitPoints.Current)
	}
	if !result.Consumed {
		t.Error("the potion was not used up")
	}
	if facts := result.Facts(); facts["healing"] != "8" || facts["item"] != "Potion of Healing" {
		t.Errorf("facts = %v", facts)
	}
	if !strings.Contains(result.Summary(), "8") {
		t.Errorf("summary = %q", result.Summary())
	}
}

// Healing reports what was actually restored, not what the dice showed: a
// narration saying otherwise is wrong.
func TestAPotionNeverHealsPastTheMaximum(t *testing.T) {
	nearlyWell := dummy(12, 30)
	nearlyWell.HitPoints.Current = 28

	result, err := scripted(4, 4).UseItem(rogue(), potion("Potion of Healing", 1), nearlyWell)
	if err != nil {
		t.Fatalf("UseItem: %v", err)
	}
	if result.Healing != 2 || nearlyWell.HitPoints.Current != 30 {
		t.Errorf("healed %d to %d, want 2 to the maximum of 30", result.Healing, nearlyWell.HitPoints.Current)
	}
}

// A potion poured into an unconscious ally brings them back, which is most of
// what potions are for.
func TestAPotionBringsAnUnconsciousAllyBack(t *testing.T) {
	down := dying()
	result, err := scripted(2, 2).UseItem(rogue(), potion("Potion of Healing", 1), down)
	if err != nil {
		t.Fatalf("UseItem: %v", err)
	}
	if down.Status != models.CombatantActive || down.HitPoints.Current != 6 {
		t.Errorf("the ally is %s at %d hit points", down.Status, down.HitPoints.Current)
	}
	if down.DeathSaves.Failures != 0 || down.DeathSaves.Successes != 0 {
		t.Error("the death saves were not cleared")
	}
	if result.Healing != 6 {
		t.Errorf("healed %d", result.Healing)
	}
}

// The dead are beyond potions.
func TestAPotionCannotHealTheDead(t *testing.T) {
	corpse := dummy(12, 30)
	corpse.Status = models.CombatantDead
	corpse.HitPoints.Current = 0

	// Refused before a die is rolled, and the refusal names the item rather
	// than leaving the player to guess what failed.
	_, err := scripted(4, 4).UseItem(rogue(), potion("Potion of Healing", 1), corpse)
	if err == nil {
		t.Fatal("a potion healed a corpse")
	}
	if !strings.Contains(err.Error(), "Potion of Healing") {
		t.Errorf("err = %v, want the refusal to name the potion", err)
	}
}

// An item with nothing to resolve is refused rather than rolled: a torch is
// the narrator's business.
func TestAnItemWithNothingToRollIsRefused(t *testing.T) {
	torch := models.InventoryItem{ItemID: "t1", Name: "Torch", Kind: models.ItemGear, Quantity: 1}
	_, err := scripted(4).UseItem(rogue(), torch, dummy(12, 30))
	if err == nil || !strings.Contains(err.Error(), "Torch") {
		t.Errorf("err = %v, want a refusal naming the item", err)
	}
}

// Nothing can be drunk from an empty pouch.
func TestAnItemYouHaveNoneOfCannotBeUsed(t *testing.T) {
	if _, err := scripted(4, 4).UseItem(rogue(), potion("Potion of Healing", 0), dummy(12, 30)); err == nil {
		t.Error("a potion nobody has left was drunk")
	}
}
