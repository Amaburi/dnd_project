package cast

import (
	"fmt"
	"slices"
	"strings"

	"github.com/dnd-campaign/manager/internal/domain/models"
)

// Migrate pre-1.1.5 kits without replenishing consumed items.
func migrate(c *models.Companion) {
	if c.Armor == "" {
		c.Armor = map[int]string{13: "Kain rune", 14: "Kulit", 15: "Sisik", 16: "Rantai", 17: "Pelat"}[c.AC]
	}
	if c.Pack == nil {
		c.Pack = map[string]int{}
	}
	if c.Offhand == "" {
		c.Offhand = map[string]string{"Bidik": "Kait", "Hantam": "Pisau", "Rawat": "Mortar", "Tangkis": "Tameng"}[c.Skill]
		c.Charm = map[string]string{"Bidik": "Kompas", "Hantam": "Taring", "Rawat": "Mutiara", "Tangkis": "Jangkar"}[c.Skill]
		c.Pack["Emas"] = 5
	}
}

func (l *Life) exchange(verb, arg string) (string, string) {
	fields := strings.Fields(arg)
	if len(fields) != 3 {
		return "", ""
	}
	from, to, item := fields[0], fields[1], fields[2]
	a, b := l.Squad[from], l.Squad[to]
	if from == to || a == nil || b == nil || !slices.Contains(l.Party, from) || !slices.Contains(l.Party, to) || a.Soul != "alive" || b.Soul != "alive" {
		return "", ""
	}
	var line string
	switch {
	case verb == "/tukar" && item == "senjata":
		if a.Weapon == "Palu klan" || b.Weapon == "Palu klan" {
			return from, "Palu klan adalah pusaka Torik. Kita tak bisa menukarnya."
		}
		a.Weapon, b.Weapon = b.Weapon, a.Weapon
		line = fmt.Sprintf("Aku kini memakai %s. %s memakai %s.", a.Weapon, to, b.Weapon)
	case verb == "/tukar" && item == "zirah":
		a.Armor, b.Armor = b.Armor, a.Armor
		a.AC, b.AC = b.AC, a.AC
		line = fmt.Sprintf("Zirah ditukar. AC-ku %d, AC %s %d.", a.AC, to, b.AC)
	case verb == "/tukar" && item == "pendamping":
		a.Offhand, b.Offhand = b.Offhand, a.Offhand
		line = "Perlengkapan tangan kiri ditukar dengan " + to + "."
	case verb == "/tukar" && item == "aksesori":
		a.Charm, b.Charm = b.Charm, a.Charm
		line = "Aksesori ditukar dengan " + to + "."
	case verb == "/beri" && (item == "Perban" || item == "Ramuan" || item == "Emas"):
		if a.Pack[item] <= 0 {
			return from, "Persediaanku habis."
		}
		a.Pack[item]--
		b.Pack[item]++
		line = "Kuberikan satu " + item + " kepada " + to + "."
		l.remember(to, from+" memberiku "+item)
	default:
		return "", ""
	}
	l.record(from + " · " + line)
	return from, line
}

func (l *Life) Fighters() []models.Combatant {
	var fighters []models.Combatant
	for _, name := range l.Party {
		c := l.Squad[name]
		if c == nil || c.HP <= 0 || c.Soul != "alive" {
			continue
		}
		n := l.active[name]
		mod := map[string]int{"Bidik": 4, "Tangkis": 1, "Hantam": 2, "Rawat": 2}[c.Skill]
		if c.Charm == "Kompas" {
			mod += 2
		}
		ac := c.AC
		if c.Offhand == "Tameng" {
			ac++
		}
		if c.Charm == "Jangkar" {
			ac++
		}
		fighters = append(fighters, models.Combatant{CombatantID: "ally-" + n.NPCID, SourceID: n.NPCID, Name: name, Type: "npc", SourceType: models.SourceCompanion, CreatureType: "humanoid", ArmorClass: ac, InitiativeModifier: mod, HitPoints: models.HitPoints{Current: c.HP, Maximum: c.Max}, Kit: c, Status: models.CombatantActive})
	}
	return fighters
}

func Weapon(name string, c *models.Companion) models.MonsterAction {
	bonus := 2
	kind := models.DamageSlashing
	dice := "1d6+2"
	for _, k := range kits {
		if k.weapon == c.Weapon {
			if k.skill == c.Skill {
				bonus += 2
			}
			if k.skill == "Hantam" {
				dice = "1d10+2"
			}
			break
		}
	}
	if c.Offhand == "Kait" {
		bonus++
	}
	if c.Charm == "Taring" {
		bonus++
	}
	if c.Offhand == "Pisau" && dice == "1d6+2" {
		dice = "1d8+2"
	}
	if c.Skill == "Bidik" {
		bonus += 2
	}
	if strings.HasPrefix(c.Weapon, "Busur") || c.Weapon == "Tombak perak" || c.Weapon == "Rapier laut" || c.Weapon == "Belati kembar" {
		kind = models.DamagePiercing
	}
	if strings.HasPrefix(c.Weapon, "Tongkat") || c.Weapon == "Gada akar" || c.Weapon == "Palu klan" || c.Weapon == "Perisai besi" {
		kind = models.DamageBludgeoning
	}
	action := models.MonsterAction{Name: c.Weapon, AttackBonus: &bonus, DamageType: kind, DamageDice: dice, ReachFeet: 5}
	if strings.HasPrefix(c.Weapon, "Busur") {
		action.RangeNormal = 80
	}
	return action
}
func Outlook(name string) string { return byName[name].Trait }

func potion(c *models.Character) (models.InventoryItem, bool) {
	for _, item := range c.Inventory {
		if item.Key == "potion_of_healing" && item.Kind == models.ItemConsumable && item.Quantity > 0 && item.ItemID != "" && !item.Equipped {
			return item, true
		}
	}
	return models.InventoryItem{}, false
}
func CanGift(c *models.Character) bool { _, ok := potion(c); return ok }

// The caller consumes the same item ID as part of the player transaction.
func (l *Life) Gift(name string, c *models.Character) (models.InventoryItem, bool) {
	if !slices.Contains(l.Party, name) || l.Squad[name] == nil {
		return models.InventoryItem{}, false
	}
	item, ok := potion(c)
	if ok {
		l.Squad[name].Pack["Ramuan"]++
		l.remember(name, "Kau memberiku ramuan penyembuh")
	}
	return item, ok
}
