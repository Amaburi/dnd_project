package cast

import (
	"fmt"
	"github.com/dnd-campaign/manager/internal/domain/models"
	"slices"
	"strings"
)

// Autonomous activity advances on committed campaign turns, never wall time.
func (l *Life) Autonomy(w *models.WorldState, battle, provoked, escaped bool) {
	if provoked {
		l.record("Pengawal diserang. Reputasi penjaga dan warga turun.")
		for _, name := range l.Party {
			if kits[name].mercy {
				l.Dissent[name]++
				l.remember(name, "Kau menyerang pengawal kerajaan")
				l.say(name, "Aku tidak setuju menyerang penjaga. Kalau ini terulang, aku akan pergi.")
			}
		}
	}
	if escaped {
		l.record("Rombongan mundur tanpa jarahan.")
	}
	if battle {
		return
	}
	for _, p := range profiles {
		due, away := l.Absent[p.Name]
		if !away || l.active[p.Name] == nil || w.Tick < due || w.Watch < 0 {
			continue
		}
		delete(l.Absent, p.Name)
		l.Dissent[p.Name] = 0
		l.say(p.Name, "Aku kembali ke kemah. Kalau kau masih butuh aku, ajak aku lagi.")
	}
	for _, name := range slices.Clone(l.Party) {
		if l.Dissent[name] >= 2 {
			l.Absent[name] = w.Tick + 4
			l.Party = slices.DeleteFunc(l.Party, func(n string) bool { return n == name })
			l.remember(name, "Aku meninggalkan rombongan karena serangan terhadap penjaga")
			l.say(name, "Aku pergi. Kita bisa bicara lagi kalau penjaga kembali mempercayaimu.")
		}
	}
	if len(l.Party) == 0 {
		return
	}
	name := l.Party[int(w.Tick-1)%len(l.Party)]
	c := l.Squad[name]
	if c == nil {
		return
	}
	if l.Chest > 0 && w.Tick-l.Requested >= 3 {
		l.Requested = w.Tick
		l.say(name, fmt.Sprintf("Ada %d emas di peti. Bisa kita bagi sekarang?", l.Chest))
	}
	if w.Tick%2 == 0 {
		buyer := l.Party[int(w.Tick/2-1)%len(l.Party)]
		l.shop(buyer)
	}
	if w.Tick%3 != 0 {
		return
	}
	i := int(w.Tick/3-1) % len(l.Party)
	a := l.Party[i]
	b := byName[a].Peer
	if len(l.Party) > 1 {
		b = l.Party[(i+1)%len(l.Party)]
	}
	if l.active[b] == nil || l.Absent[b] > 0 {
		return
	}
	delta := 10
	for _, bond := range l.Bonds {
		if (bond.A == a && bond.B == b || bond.A == b && bond.B == a) && bond.Score <= -10 {
			delta = -5
		}
	}
	l.bond(a, b, delta, "")
	line := fmt.Sprintf("%s · Jangan lupakan rencanaku. %s. — %s · Kalau kau butuh bantuan, aku ikut.", a, byName[a].Goal, b)
	if w.Tick%2 == 0 {
		line = fmt.Sprintf("%s · Biar aku yang berjaga. — %s · Bangunkan aku sebelum fajar.", a, b)
	}
	if delta < 0 {
		line = fmt.Sprintf("%s · Giliranmu berjaga. — %s · Kau selalu mengaturku.", a, b)
	}
	for i := range l.Bonds {
		bond := &l.Bonds[i]
		if !(bond.A == a && bond.B == b || bond.A == b && bond.B == a) {
			continue
		}
		if l.Partners[a] == b {
			bond.Mood = "Pasangan"
			continue
		}
		if bond.Score >= 40 && l.Partners[a] == "" && l.Partners[b] == "" && byName[a].Age >= 18 && byName[b].Age >= 18 {
			bond.Mood = "Pasangan"
			l.Partners[a] = b
			l.Partners[b] = a
			line = a + " dan " + b + " memutuskan untuk menjalin hubungan."
			l.remember(a, line)
			l.remember(b, line)
		}
	}
	l.record(line)
}

func (l *Life) shop(name string) {
	c := l.Squad[name]
	if c == nil {
		return
	}
	gold := c.Pack["Emas"]
	item, cost := "", 0
	switch {
	case c.Pack["Perban"] == 0 && gold >= 2:
		item, cost = "Perban", 2
	case c.Pack["Ramuan"] == 0 && gold >= 3:
		item, cost = "Ramuan", 3
	case gold >= 5 && c.AC < 17:
		item, cost = "Zirah pengelana", 5
		c.AC++
		c.Armor = item
	default:
		return
	}
	c.Pack["Emas"] -= cost
	if cost < 5 {
		c.Pack[item]++
	}
	l.record(fmt.Sprintf("%s membeli %s dengan %d emas pribadi.", name, item, cost))
}
func (l *Life) divide() (string, string) {
	if len(l.Party) == 0 || l.Chest == 0 {
		return "", ""
	}
	q := l.Chest / len(l.Party)
	if q == 0 {
		return "", ""
	}
	for _, name := range l.Party {
		l.Squad[name].Pack["Emas"] += q
	}
	l.Chest -= q * len(l.Party)
	line := fmt.Sprintf("Setiap rekan menerima %d emas. Sisa di peti %d.", q, l.Chest)
	l.record(line)
	return l.Party[0], line
}
func (l *Life) Away(name string) bool { return l.Absent[strings.TrimSpace(name)] > 0 }
