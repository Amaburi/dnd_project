package cast

import (
	"github.com/dnd-campaign/manager/internal/domain/dice"
	"github.com/dnd-campaign/manager/internal/domain/models"
	"strings"
	"testing"
)

func ready(names ...string) *Life {
	l := Open(nil, Residents("demo"))
	for _, n := range names {
		l.active[n].Disposition = 50
		l.Command("/ajak " + n)
	}
	return l
}
func TestDeathRitual(t *testing.T) {
	for _, kind := range []models.DamageType{models.DamageNecrotic, models.DamageSlashing} {
		l := ready("Neris")
		bonus := 100
		enemy := models.Monster{Name: "Shade", Actions: []models.MonsterAction{{AttackBonus: &bonus, DamageDice: "1d4+60", DamageType: kind}}}
		target := models.Combatant{HitPoints: models.HitPoints{Maximum: 300, Current: 300}, ArmorClass: 1}
		l.Support("round1", &target, &enemy, dice.NewSeeded(42))
		if l.Squad["Neris"].HP != 0 || len(l.Party) != 0 || l.Changed["Neris"] != models.NPCDead {
			t.Fatal(l)
		}
		roster := Residents("demo")
		for _, n := range roster {
			if n.Name == "Neris" {
				n.Status = models.NPCDead
			}
		}
		after := Open(&l.SocialLife, roster)
		speaker, _ := after.Command("/ritual Neris")
		if kind == models.DamageNecrotic {
			if speaker != "" || after.Squad["Neris"].Soul != "destroyed" {
				t.Fatal("destroyed soul revived")
			}
		} else if speaker != "Neris" || after.Squad["Neris"].HP != 6 || after.Changed["Neris"] != models.NPCAlive || l.Squad["Neris"].HP != 0 {
			t.Fatal("resurrection")
		}
	}
}
func TestCompanionChoices(t *testing.T) {
	l := ready("Suri", "Neris")
	_, reply := l.Command("/perintah Suri habisi")
	if !strings.Contains(reply, "menolak") || l.Squad["Suri"].Order != "auto" {
		t.Fatal(reply)
	}
	l.Command("/perintah Neris habisi")
	if l.Squad["Neris"].Order != "habisi" {
		t.Fatal("missing tactic")
	}
	l.Squad["Neris"].HP = 5
	target := models.Combatant{HitPoints: models.HitPoints{Maximum: 80, Current: 80}, ArmorClass: 1}
	enemy := models.Monster{Name: "Shark"}
	r := dice.NewSeeded(7)
	l.Support("1", &target, &enemy, r)
	if l.Squad["Suri"].Pack["Perban"] != 3 || l.Squad["Neris"].HP <= 3 || target.HitPoints.Current >= 80 {
		t.Fatal(l.Squad, target)
	}
	if l.Support("1", &target, &enemy, r) != "" {
		t.Fatal("extra action")
	}
	l.Reflect(4, nil, "", true)
	if l.Speech == nil || l.Recall("Suri") == "" {
		t.Fatal(l)
	}
}
