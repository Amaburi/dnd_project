package cast

import (
	"fmt"
	"github.com/dnd-campaign/manager/internal/domain/dice"
	"github.com/dnd-campaign/manager/internal/domain/models"
	"slices"
	"strings"
)

type kit struct {
	weapon, skill string
	hp, ac        int
	mercy         bool
}

var kits = map[string]kit{
	"Lyra":  {"Busur pasang", "Bidik", 18, 14, true},
	"Kael":  {"Pedang kafilah", "Tangkis", 26, 16, true},
	"Yuna":  {"Busur rawa", "Bidik", 19, 14, false},
	"Torik": {"Palu klan", "Hantam", 30, 15, false},
	"Suri":  {"Tongkat herbal", "Rawat", 17, 13, true},
	"Orin":  {"Rapier laut", "Bidik", 20, 14, true},
	"Neris": {"Tombak perak", "Hantam", 22, 14, false},
	"Garr":  {"Perisai besi", "Tangkis", 32, 17, true},
	"Kiri":  {"Belati kembar", "Bidik", 18, 15, false},
	"Borin": {"Kapak mekanis", "Hantam", 24, 14, false},
	"Asha":  {"Tongkat fajar", "Rawat", 21, 15, true},
	"Dren":  {"Gada akar", "Rawat", 25, 14, true},
}

func (l *Life) equip(name string) {
	if _, ok := kits[name]; !ok || l.Squad[name] != nil {
		return
	}
	k := kits[name]
	bandages := 1
	if k.skill == "Rawat" {
		bandages = 4
	}
	l.Squad[name] = &models.Companion{HP: k.hp, Max: k.hp, AC: k.ac, Weapon: k.weapon, Skill: k.skill, Order: "auto", Soul: "alive", Pack: map[string]int{"Perban": bandages, "Ramuan": 1}}
	migrate(l.Squad[name])
}
func (l *Life) remember(name, line string) {
	notes := l.Milestones[name]
	if line == "" || slices.Contains(notes, line) {
		return
	}
	l.Milestones[name] = append([]string{line}, notes[:min(5, len(notes))]...)
}
func (l *Life) Recall(name string) string {
	return strings.Join(l.Milestones[name], " · ")
}
func (l *Life) say(name, text string) {
	l.Speech = &models.Remark{Name: name, Text: text}
	l.record(name + " · " + text)
}
func (l *Life) Reflect(tick int64, n *models.NPC, out models.InteractionOutcome, discovery bool) {
	if n != nil && (Match(n) || Visitor(n)) && out.Impact() != 0 {
		description := map[models.InteractionOutcome]string{
			models.OutcomeHelped: "Kau membantuku", models.OutcomeKeptPromise: "Kau menepati janji", models.OutcomeGenerous: "Kau membayarku dengan murah hati", models.OutcomeSavedLife: "Kau menyelamatkan nyawaku", models.OutcomeDefended: "Kau membelaku", models.OutcomeInsulted: "Kau menghinaku", models.OutcomeThreatened: "Kau mengancamku", models.OutcomeStoleFrom: "Kau mencuri dariku", models.OutcomeBrokePromise: "Kau mengingkari janji", models.OutcomeAttacked: "Kau menyerangku", models.OutcomeKilledAlly: "Kau membunuh orang yang kusayangi",
		}
		l.remember(n.Name, fmt.Sprintf("%s (giliran %d)", description[out], tick))
	}
	for _, name := range l.Party {
		if discovery {
			l.remember(name, "Menemukan petunjuk bersama di giliran "+fmt.Sprint(tick))
		}
	}
	if l.Speech != nil || len(l.Party) == 0 || tick <= 0 || tick%4 != 0 {
		return
	}
	name := l.Party[int(tick/4-1)%len(l.Party)]
	if n != nil && n.Name == name {
		return
	}
	c := l.Squad[name]
	if c == nil || c.Soul != "alive" {
		return
	}
	text := "Ada urusan yang belum selesai. " + byName[name].Goal + ". Kau mau membantuku?"
	if c.HP*2 <= c.Max {
		text = "Lukaku belum pulih. Bisa kita berhenti sejenak?"
	} else if notes := l.Milestones[name]; len(notes) > 0 && notes[0] != "Bergabung dengan rombonganmu" {
		text = "Aku masih ingat kejadian ini. " + notes[0] + ". Bagaimana menurutmu?"
	}
	l.say(name, text)
}

func IsOrder(input string) bool {
	verb, _, _ := strings.Cut(strings.TrimSpace(input), " ")
	return slices.Contains([]string{"/bagi", "/hadiah", "/tukar", "/beri", "/ajak", "/pisah", "/ritual", "/perintah", "/rawat"}, verb)
}
func (l *Life) special(verb, arg string) (string, string) {
	name, order, _ := strings.Cut(arg, " ")
	c := l.Squad[name]
	if c == nil {
		return "", ""
	}
	if verb == "/ritual" && order == "" && c.Soul == "fallen" && l.dead[name] != nil {
		c.Soul = "alive"
		c.HP = min(6, c.Max)
		n := l.dead[name]
		l.active[name] = n
		l.Changed[name] = models.NPCAlive
		line := "Jiwaku kembali. Aku menunggumu di kemah."
		l.remember(name, "Kau menghidupkanku melalui ritual")
		l.record(name + " · " + line)
		return name, line
	}
	if !slices.Contains(l.Party, name) || c.Soul != "alive" {
		return "", ""
	}
	line := ""
	switch {
	case verb == "/rawat" && order == "":
		if c.HP == c.Max || c.Pack["Ramuan"] < 1 {
			return name, "Aku belum perlu ramuan atau persediaanku habis."
		}
		c.Pack["Ramuan"]--
		c.HP = min(c.Max, c.HP+10)
		line = "Aku memakai ramuan dari tasku."
	case verb == "/perintah" && slices.Contains([]string{"auto", "jaga", "habisi"}, order):
		if order == "habisi" && kits[name].mercy {
			line = "Aku menolak. Aku tidak akan menghabisi lawan yang sudah sekarat."
			l.remember(name, "Kau menyuruhku menghabisi yang sekarat. Aku menolak")
		} else {
			c.Order = order
			line = "Baik. Taktik baruku — " + order + "."
		}
	default:
		return "", ""
	}
	l.record(name + " · " + line)
	return name, line
}

func (l *Life) StatusID(name string) string {
	if n := l.dead[name]; n != nil {
		return n.NPCID
	}
	return ""
}

// Support resolves one allied exchange per encounter round. Enemy retaliation
// is a single response to the group, never one bonus attack per companion.
func (l *Life) Support(key string, target *models.Combatant, enemy *models.Monster, r *dice.Roller) string {
	if len(l.Party) == 0 || l.LastRound == key || target.HitPoints.Current <= 0 || target.IsOut() {
		return ""
	}
	l.LastRound = key
	var lines []string
	exposed := ""
	for _, name := range l.Party {
		c := l.Squad[name]
		if c == nil || c.Soul != "alive" {
			continue
		}
		patient := name
		if c.Skill == "Rawat" {
			for _, peer := range l.Party {
				if b := l.Squad[peer]; b != nil && b.HP*l.Squad[patient].Max < l.Squad[patient].HP*b.Max {
					patient = peer
				}
			}
		}
		injured := l.Squad[patient]
		if injured.HP*2 <= injured.Max && c.Pack["Perban"] > 0 {
			c.Pack["Perban"]--
			amount := min(8, injured.Max-injured.HP)
			injured.HP += amount
			lines = append(lines, fmt.Sprintf("%s merawat %s (+%d HP).", name, patient, amount))
			l.remember(patient, name+" merawat lukaku saat menghadapi "+enemy.Name)
			continue
		}
		if c.HP*4 <= c.Max && c.Order != "habisi" {
			lines = append(lines, name+" berlindung.")
			continue
		}
		if c.Order == "jaga" {
			exposed = name
			lines = append(lines, name+" menjaga barisan.")
			continue
		}
		if exposed == "" {
			exposed = name
		}
		bonus, damage := 4, "1d6+2"
		switch c.Skill {
		case "Bidik":
			bonus += 2
		case "Hantam":
			damage = "1d10+2"
		}
		if c.Order == "habisi" && target.HitPoints.Current*2 <= target.HitPoints.Maximum {
			bonus += 3
		}
		roll := r.D20(bonus, models.RollNormal)
		if roll.Natural == 1 || roll.Natural != 20 && roll.Total < target.ArmorClass {
			lines = append(lines, name+" meleset.")
			continue
		}
		hit, _ := r.RollDamage(damage, roll.Natural == 20)
		kind := models.DamageSlashing
		switch name {
		case "Lyra", "Yuna", "Neris", "Orin", "Kiri":
			kind = models.DamagePiercing
		case "Torik", "Suri", "Garr", "Dren", "Asha":
			kind = models.DamageBludgeoning
		}
		dealt := target.TakeDamage(hit.Total, kind, roll.Natural == 20)
		lines = append(lines, fmt.Sprintf("%s menyerang %s (−%d HP).", name, enemy.Name, dealt))
		if target.IsOut() || target.HitPoints.Current <= 0 {
			for _, peer := range l.Party {
				l.remember(peer, "Bersama mengalahkan "+enemy.Name)
			}
			exposed = ""
			break
		}
	}
	if ok, _ := target.CanAct(); ok && exposed != "" {
		c := l.Squad[exposed]
		for _, a := range enemy.Actions {
			if a.AttackBonus == nil || a.DamageDice == "" {
				continue
			}
			ac := c.AC
			if c.Order == "jaga" {
				ac += 3
			}
			roll := r.D20(*a.AttackBonus, models.RollNormal)
			if roll.Natural == 1 || roll.Natural != 20 && roll.Total < ac {
				lines = append(lines, exposed+" mengelak.")
				break
			}
			hit, err := r.RollDamage(a.DamageDice, roll.Natural == 20)
			if err != nil {
				continue
			}
			loss := max(0, hit.Total)
			if c.Skill == "Tangkis" {
				loss = max(0, loss-3)
			}
			c.HP = max(0, c.HP-loss)
			lines = append(lines, fmt.Sprintf("%s membalas %s (−%d HP).", enemy.Name, exposed, loss))
			if c.HP == 0 {
				c.Soul = "fallen"
				if a.DamageType == models.DamageNecrotic && loss >= c.Max {
					c.Soul = "destroyed"
				}
				l.dead[exposed] = l.active[exposed]
				delete(l.active, exposed)
				l.Changed[exposed] = models.NPCDead
				l.Party = slices.DeleteFunc(l.Party, func(n string) bool { return n == exposed })
				line := exposed + " gugur melawan " + enemy.Name
				if c.Soul == "destroyed" {
					line += ". Jiwanya hancur"
				}
				lines = append(lines, line+".")
				l.remember(exposed, line)
				for _, peer := range l.Party {
					l.remember(peer, line)
				}
			} else if c.HP*2 <= c.Max {
				l.say(exposed, "Aku terluka! Tolong lindungi aku.")
			}
			break
		}
	}
	line := strings.Join(lines, " ")
	if line != "" {
		l.record(line)
	}
	return line
}
