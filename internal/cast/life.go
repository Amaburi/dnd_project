package cast

import (
	"fmt"
	"hash/fnv"
	"maps"
	"slices"
	"sort"
	"strings"

	"github.com/dnd-campaign/manager/internal/domain/models"
)

type Life struct {
	dead    map[string]*models.NPC
	Changed map[string]models.NPCStatus
	models.SocialLife
	reserved map[string]bool
	active   map[string]*models.NPC
}

func Open(saved *models.SocialLife, roster []*models.NPC) *Life {
	l := &Life{reserved: map[string]bool{}, active: map[string]*models.NPC{}}
	l.dead = map[string]*models.NPC{}
	l.Changed = map[string]models.NPCStatus{}
	l.Squad = map[string]*models.Companion{}
	l.Milestones = map[string][]string{}
	for _, n := range roster {
		if Match(n) && n.Status == models.NPCDead {
			l.dead[n.Name] = n
		}
		l.reserved[strings.ToLower(n.Name)] = true
		if ok, _ := n.CanConverse(); ok && (Match(n) || Visitor(n)) {
			l.active[n.Name] = n
		}
	}
	l.Partners = map[string]string{}
	l.Absent = map[string]int64{}
	l.Dissent = map[string]int{}
	if saved != nil {
		maps.Copy(l.Partners, saved.Partners)
		maps.Copy(l.Absent, saved.Absent)
		maps.Copy(l.Dissent, saved.Dissent)
		l.Chest = saved.Chest
		l.Requested = saved.Requested
		l.LastRound = saved.LastRound
		for name, c := range saved.Squad {
			if c != nil {
				copy := *c
				copy.Pack = maps.Clone(c.Pack)
				migrate(&copy)
				l.Squad[name] = &copy
			}
		}
		for name, m := range saved.Milestones {
			l.Milestones[name] = slices.Clone(m)
		}
		l.Arrivals = saved.Arrivals
		l.Log = slices.Clone(saved.Log)
		l.Exiles = slices.Clone(saved.Exiles)
		for _, name := range saved.Party {
			if l.active[name] != nil && (l.Squad[name] == nil || l.Squad[name].Soul == "alive") {
				l.equip(name)
				l.Party = append(l.Party, name)
			}
		}
		for _, b := range saved.Bonds {
			if l.active[b.A] != nil && l.active[b.B] != nil {
				l.Bonds = append(l.Bonds, b)
			}
		}
	}
	return l
}
func (l *Life) record(line string) {
	l.Log = append([]string{line}, l.Log...)
	if len(l.Log) > 8 {
		l.Log = l.Log[:8]
	}
}
func (l *Life) bond(a, b string, delta int, mood string) {
	if a == b || l.active[a] == nil || l.active[b] == nil {
		return
	}
	if a > b {
		a, b = b, a
	}
	i := slices.IndexFunc(l.Bonds, func(x models.Bond) bool { return x.A == a && x.B == b })
	if i < 0 {
		if len(l.Bonds) >= 150 {
			l.Bonds = l.Bonds[1:]
		}
		i = len(l.Bonds)
		l.Bonds = append(l.Bonds, models.Bond{A: a, B: b})
	}
	x := &l.Bonds[i]
	x.Score = max(-100, min(100, x.Score+delta))
	x.Mood = mood
	if mood == "" {
		switch {
		case x.Score >= 10:
			x.Mood = "Sahabat"
		case x.Score <= -10:
			x.Mood = "Rival"
		default:
			x.Mood = "Kenalan"
		}
	}
}
func (l *Life) Context() string {
	if len(l.active) == 0 {
		return ""
	}
	msg := " Rekan aktif: " + strings.Join(l.Party, ", ") + "."
	if len(l.Log) > 0 {
		msg += " Kabar: " + l.Log[0]
	}
	return msg
}

// Commands originate in the directory. Ordinary conversation cannot add a party member.
func (l *Life) Command(input string) (string, string) {
	if strings.TrimSpace(input) == "/bagi" {
		return l.divide()
	}
	verb, name, ok := strings.Cut(strings.TrimSpace(input), " ")
	if ok && (verb == "/tukar" || verb == "/beri") {
		return l.exchange(verb, name)
	}
	if ok && (verb == "/ritual" || verb == "/perintah" || verb == "/rawat") {
		return l.special(verb, name)
	}
	if !ok || (verb != "/ajak" && verb != "/pisah") {
		return "", ""
	}
	n := l.active[name]
	p := byName[name]
	if l.Away(name) || n == nil || p.Group != "Rekan" || (l.Squad[name] != nil && l.Squad[name].Soul != "alive") {
		return "", ""
	}
	answer := l.decide(n, p, verb)
	l.record(name + " · " + answer)
	return name, answer
}
func (l *Life) decide(n *models.NPC, p Profile, verb string) string {
	idx := slices.Index(l.Party, n.Name)
	if verb == "/pisah" {
		if idx < 0 {
			return "Aku tidak berada di rombonganmu."
		}
		l.Party = slices.Delete(l.Party, idx, idx+1)
		return "Kita berpisah di sini. Sampai jumpa."
	}
	if idx >= 0 {
		return "Aku sudah ikut denganmu."
	}
	if slices.Contains(l.Exiles, n.Name) {
		return "Perjanjian kita sudah berakhir."
	}
	if len(l.Party) >= 3 {
		return "Rombonganmu sudah penuh. Pilih tiga rekan saja."
	}
	need := 15
	switch p.Trait {
	case "waspada", "teliti", "perfeksionis", "keras kepala":
		need = 25
	case "nekat", "jenaka", "ingin tahu":
		need = 5
	}
	for _, b := range l.Bonds {
		if b.A != n.Name && b.B != n.Name {
			continue
		}
		if !slices.Contains(l.Party, b.A) && !slices.Contains(l.Party, b.B) {
			continue
		}
		if b.Score <= -10 {
			need += 10
		} else if b.Score >= 10 {
			need -= 5
		}
	}
	need = max(5, need)
	if n.Disposition < need {
		return fmt.Sprintf("Belum. Prioritasku masih jelas — %s. (Sikap %d/%d)", p.Goal, n.Disposition, need)
	}
	for _, other := range l.Party {
		l.bond(other, n.Name, 5, "")
	}
	l.equip(n.Name)
	l.remember(n.Name, "Bergabung dengan rombonganmu")
	l.Party = append(l.Party, n.Name)
	return "Aku ikut. Ingat tujuanku — " + p.Goal + "."
}

func (l *Life) Step(w *models.WorldState, contact *models.NPC, out models.InteractionOutcome, campaign string) *models.NPC {
	if len(l.active) == 0 && w.Life == nil {
		return nil
	}
	w.Life = &l.SocialLife
	target := ""
	if contact != nil {
		target = contact.Name
		if idx := slices.Index(l.Party, target); idx >= 0 {
			if contact.Disposition < 0 && (out == models.OutcomeBrokePromise || out == models.OutcomeAttacked || out == models.OutcomeKilledAlly) {
				l.Party = slices.Delete(l.Party, idx, idx+1)
				l.Exiles = append(l.Exiles, target)
				for _, peer := range l.Party {
					l.bond(peer, target, -30, "Pengkhianatan")
				}
				w.Watch = max(-100, w.Watch-5)
				l.record(target + " membocorkan rute kemah kepada penjaga dan pergi. Reputasi penjaga −5.")
			} else {
				for _, peer := range l.Party {
					if peer == target {
						continue
					}
					if out.Impact() > 0 && contact.Disposition-l.active[peer].Disposition >= 15 {
						l.bond(peer, target, -10, "Cemburu")
						l.record(peer + " cemburu karena perhatianmu kepada " + target + ".")
					} else if out == models.OutcomeKeptPromise {
						l.bond(peer, target, 10, "")
					}
				}
			}
		}
	}
	if w.Tick%3 == 0 {
		l.away(w.Tick, target)
	}
	if w.Tick%6 != 0 || l.Arrivals >= 12 || len(l.active) == 0 {
		return nil
	}
	h := fnv.New32a()
	fmt.Fprintf(h, "%s/%d/%d/%d", campaign, w.Tick, w.Locals, w.Watch)
	seed := int(h.Sum32())
	for i := 0; i < 256; i++ {
		k := (seed + i) % 256
		name := []string{"Ara", "Bel", "Cor", "Dae", "Eli", "Fio", "Gal", "Hir", "Iri", "Jas", "Kel", "Lio", "Myr", "Nai", "Ori", "Pha"}[k%16] + []string{"wen", "dan", "ris", "wyn", "mir", "sha", "lon", "ren", "vi", "dor", "nai", "lin", "dis", "eth", "mar", "ria"}[k/16]
		if l.reserved[strings.ToLower(name)] || byName[name].Name != "" {
			continue
		}
		role, goal := "Pelaut", "Mencari awak untuk pelayaran berikutnya"
		if w.Watch < 0 {
			role, goal = "Pemburu hadiah", "Menyelidiki laporan penjaga"
		} else if w.Locals < 0 {
			role, goal = "Pengungsi", "Mencari perlindungan di dermaga"
		} else if w.Locals > 0 {
			role, goal = "Utusan desa", "Membawa bantuan untuk kampung pesisir"
		}
		l.Arrivals++
		l.record(name + " tiba di dermaga sebagai " + role + ".")
		return &models.NPC{CampaignID: campaign, NPCID: campaign + "-visitor-" + name, Name: name, Role: role, Race: []string{"Elf", "Dwarf", "Gnome", "Tabaxi"}[seed%4], Personality: []string{"pemalu", "terus terang", "penasaran"}[seed%3], Motivations: goal, Status: models.NPCAlive}
	}
	return nil
}
func Visitor(n *models.NPC) bool { return n.NPCID == n.CampaignID+"-visitor-"+n.Name }
func (l *Life) away(tick int64, target string) {
	names := []string{}
	for name := range l.active {
		if !slices.Contains(l.Party, name) && name != target {
			names = append(names, name)
		}
	}
	if len(names) < 2 {
		return
	}
	sort.Strings(names)
	i := int(tick/3) % len(names)
	a, b := names[i], names[(i+1)%len(names)]
	p := byName[a]
	if slices.Contains(names, p.Peer) {
		b = p.Peer
	}
	delta, action := 10, "meminta bantuan "+b+" untuk "+strings.ToLower(l.active[a].Motivations)
	if p.Tie == "Mencurigai" || p.Tie == "Bersaing dengan" || p.Tie == "Memata-matai" {
		delta, action = -10, "berselisih dengan "+b+" soal "+strings.ToLower(l.active[a].Motivations)
	}
	l.bond(a, b, delta, "")
	l.record(a + " " + action + ".")
}
