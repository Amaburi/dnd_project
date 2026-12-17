package turn

import (
	"context"
	"fmt"
	"strings"
	"unicode"

	"github.com/dnd-campaign/manager/internal/cast"
	"github.com/dnd-campaign/manager/internal/domain/combat"
	"github.com/dnd-campaign/manager/internal/domain/models"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

const royal = "Pengawal Kerajaan"

func normalized(input string) string {
	return strings.Join(strings.FieldsFunc(strings.ToLower(input), func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) }), " ")
}

// Offer only a creature explicitly mentioned. The parser must still classify
// the action as an attack. Looking at a guard does not start combat.
func mentioned(input string) (models.Monster, bool) {
	words := " " + normalized(input) + " "
	aliases := []struct{ phrase, name string }{
		{"pengawal kerajaan", royal}, {"penjaga kerajaan", royal}, {"royal guard", royal}, {"dire wolf", "Dire Wolf"}, {"serigala besar", "Dire Wolf"}, {"serigala", "Wolf"}, {"bandit", "Bandit"}, {"perampok", "Bandit"}, {"tengkorak", "Skeleton"}, {"zombi", "Zombie"},
	}
	for _, m := range models.SRDMonsters() {
		aliases = append(aliases, struct{ phrase, name string }{strings.ToLower(m.Name), m.Name})
	}
	for _, a := range aliases {
		if !strings.Contains(words, " "+a.phrase+" ") {
			continue
		}
		for _, m := range models.SRDMonsters() {
			if a.name == royal && m.Name == "Bandit" {
				m.Name = royal
				m.ArmorClass = 15
				m.ArmorNote = "Zirah kerajaan"
				m.Actions = m.Actions[:1]
				m.Actions[0].Name = "Pedang dinas"
				return m, true
			}
			if m.Name == a.name {
				return m, true
			}
		}
	}
	return models.Monster{}, false
}

func (s *Service) startBattle(ctx context.Context, req *Request, session string, actor *models.Character, life *cast.Life, location *models.Location, foe *models.Monster, fresh bool, existing map[string]*models.Monster) (string, error) {
	store, ok := s.Encounters.(interface {
		CreateEncounter(context.Context, *models.CombatEncounter) error
	})
	if !ok {
		return "", models.Invalid("encounter storage unavailable")
	}
	id := primitive.NewObjectID().Hex()
	if fresh {
		foe.MonsterID = "ash-" + id
		foe.CampaignID = req.CampaignID
	}
	title := "Bentrok · " + foe.Name
	if location != nil {
		title += " · " + location.Name
	}
	e := &models.CombatEncounter{EncounterID: id, CampaignID: req.CampaignID, SessionID: session, EncounterName: title, Dynamic: true, Royal: foe.Name == royal}
	tr := combat.NewTracker(e)
	combatants := []models.Combatant{actor.ToCombatant(actor.CharacterID), foe.ToCombatant(foe.MonsterID)}
	var spawn []*models.Monster
	if fresh {
		spawn = append(spawn, foe)
	}
	if e.Royal && req.World.Watch <= -20 {
		backup, known := existing["patroli pelabuhan"]
		if !known {
			patrol, _ := mentioned(royal)
			patrol.Name = "Patroli Pelabuhan"
			patrol.MonsterID = "patrol-" + id
			patrol.CampaignID = req.CampaignID
			backup = &patrol
			spawn = append(spawn, backup)
		}
		if backup != nil {
			combatants = append(combatants, backup.ToCombatant(backup.MonsterID))
			title += " · Patroli ikut bertempur"
			e.EncounterName = title
		}
	}
	combatants = append(combatants, life.Fighters()...)
	for _, c := range combatants {
		if err := tr.AddCombatant(c); err != nil {
			return "", err
		}
	}
	if err := tr.RollInitiative(s.engine.Roller()); err != nil {
		return "", err
	}
	s.stage(func(sc context.Context) error {
		active, err := s.Encounters.GetActiveEncounter(sc, req.CampaignID)
		if err != nil {
			return err
		}
		if active != nil {
			return models.ErrConflict
		}
		for _, newEnemy := range spawn {
			creator, ok := s.monsters.(interface {
				CreateMonster(context.Context, *models.Monster) error
			})
			if !ok {
				return models.Invalid("monster storage unavailable")
			}
			if err := creator.CreateMonster(sc, newEnemy); err != nil {
				return err
			}
		}
		return store.CreateEncounter(sc, e)
	})
	first, _ := tr.Current()
	return fmt.Sprintf("%s. Inisiatif tertinggi milik %s (%d). Belum ada serangan.", title, first.Name, first.Initiative), nil
}
