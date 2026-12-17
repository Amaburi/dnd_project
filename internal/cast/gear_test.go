package cast

import (
	"github.com/dnd-campaign/manager/internal/domain/models"
	"testing"
)

func TestEquipmentConservation(t *testing.T) {
	l := ready("Neris", "Suri", "Torik")
	old := l.SocialLife
	l = Open(&old, Residents("demo"))
	l.Command("/tukar Neris Suri senjata")
	l.Command("/tukar Neris Suri zirah")
	l.Command("/beri Neris Suri Ramuan")
	l.Command("/beri Neris Suri Ramuan")
	l.Command("/tukar Torik Neris senjata")
	a, b := l.Squad["Neris"], l.Squad["Suri"]
	if a.Weapon != "Tongkat herbal" || b.Weapon != "Tombak perak" || a.AC != 13 || b.AC != 14 || a.Pack["Ramuan"] != 0 || b.Pack["Ramuan"] != 2 || old.Squad["Neris"].Pack["Ramuan"] != 1 {
		t.Fatal(a, b)
	}
	if Weapon("Suri", b).DamageType != models.DamagePiercing || *Weapon("Suri", b).AttackBonus != 2 {
		t.Fatal("wrong weapon stats")
	}
	if speaker, _ := l.Command("/beri Neris Kael Perban"); speaker != "" {
		t.Fatal("outsider")
	}
	if len(l.Fighters()) != 3 {
		t.Fatal("missing initiative")
	}
}

func TestGiftAndAccessories(t *testing.T) {
	l := ready("Neris", "Suri")
	actor := &models.Character{Inventory: []models.InventoryItem{{ItemID: "p1", Key: "potion_of_healing", Kind: models.ItemConsumable, Quantity: 1}}}
	if !CanGift(actor) {
		t.Fatal("missing gift")
	}
	item, ok := l.Gift("Suri", actor)
	if !ok || actor.ConsumeItem(item.ItemID) != nil || CanGift(actor) || l.Squad["Suri"].Pack["Ramuan"] != 2 {
		t.Fatal("gift")
	}
	l.Command("/tukar Neris Suri pendamping")
	l.Command("/tukar Neris Suri aksesori")
	for i := 0; i < 6; i++ {
		l.Command("/beri Neris Suri Emas")
	}
	if l.Squad["Neris"].Pack["Emas"] != 0 || l.Squad["Suri"].Pack["Emas"] != 10 || l.Squad["Neris"].Charm != "Mutiara" || l.Squad["Suri"].Offhand != "Pisau" {
		t.Fatal(l)
	}
}
