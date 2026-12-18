// Package cast owns the authored residents of Menara Pasang.
package cast

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"github.com/dnd-campaign/manager/internal/domain/models"
)

//go:embed public.json
var public []byte

//go:embed voices.json
var stories []byte
var voices map[string][2]string

//go:embed secrets.json
var private []byte

type Profile struct {
	Name, Role, Race, Sex, Trait, Goal, Group, Tie, Peer string
	Age                                                  int
}

var profiles []Profile
var secrets map[string]string
var byName = map[string]Profile{}

func init() {
	if err := json.Unmarshal(stories, &voices); err != nil {
		panic(err)
	}
	if err := json.Unmarshal(public, &profiles); err != nil {
		panic(err)
	}
	if err := json.Unmarshal(private, &secrets); err != nil {
		panic(err)
	}
	for _, p := range profiles {
		byName[p.Name] = p
	}
}

func Residents(id string) []*models.NPC {
	residents := make([]*models.NPC, 0, len(profiles))
	for _, p := range profiles {
		n := &models.NPC{NPCID: id + "-ash-" + p.Name, CampaignID: id, Name: p.Name, Role: p.Role, Race: p.Race, Personality: p.Trait, Motivations: p.Goal, Status: models.NPCAlive}
		switch p.Name {
		case "Lyra":
			n.Mandate = "relief"
			n.Knowledge = []string{"Kunci tua membuka pintu menara ketika lonceng berdentang tiga kali."}
		case "Ranu":
			n.Mandate = "patrol"
		case "Mira":
			n.Mandate = "trade"
		}
		residents = append(residents, n)
	}
	return residents
}

// Accept original council members in older saves, without changing their state.
func Match(n *models.NPC) bool {
	p, ok := byName[n.Name]
	return ok && p.Role == n.Role && (n.NPCID == n.CampaignID+"-ash-"+n.Name || n.Seat().Valid())
}
func Secret(n *models.NPC) string {
	if Match(n) && n.TimesMet >= 3 && n.Disposition >= 25 {
		return secrets[n.Name]
	}
	return ""
}
func Context(n *models.NPC) string {
	if Visitor(n) {
		history := map[string]string{"Pelaut": "Kapal pertamanya pulang tanpa awak.", "Pengungsi": "Ombak mengambil rumahnya.", "Pemburu hadiah": "Pernah diburu atas kesalahan orang lain.", "Utusan desa": "Desanya diselamatkan satu karung gandum."}
		return " Riwayat: " + history[n.Role]
	}

	if !Match(n) {
		return ""
	}
	p := byName[n.Name]
	s := fmt.Sprintf(" %s, %d tahun. %s %s.", p.Race, p.Age, p.Tie, p.Peer)
	s += " Riwayat pribadi dalam sudut pandang NPC: " + voices[n.Name][0]
	if fact := Secret(n); fact != "" {
		s += " Rahasia yang boleh dibagikan: " + fact
	}
	return s
}
