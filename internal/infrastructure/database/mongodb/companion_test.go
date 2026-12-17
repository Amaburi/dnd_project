//go:build integration

package mongodb

import (
	"github.com/dnd-campaign/manager/internal/domain/models"
	"testing"
)

func TestCompanionExchangeAtomicity(t *testing.T) {
	db := testDB(t)
	campaigns := NewCampaignRepository(db)
	fights := NewEncounterRepository(db)
	npc := NewNPCRepository(db)
	life := &models.SocialLife{Party: []string{"Neris"}, Squad: map[string]*models.Companion{"Neris": {HP: 22, Max: 22, Soul: "alive", Pack: map[string]int{"Perban": 1}}}}
	c := &models.Campaign{Title: "Ship", CreatedBy: "dm", World: models.WorldState{Life: life}}
	if err := campaigns.CreateCampaign(ctx(), c); err != nil {
		t.Fatal(err)
	}
	id := c.CampaignID
	n := &models.NPC{Name: "Neris", CampaignID: id, Status: models.NPCAlive}
	if err := npc.CreateNPC(ctx(), n); err != nil {
		t.Fatal(err)
	}
	e := &models.CombatEncounter{EncounterName: "Dock", CampaignID: id, Combatants: []models.Combatant{{SourceType: models.SourceCompanion, SourceID: n.NPCID, Name: n.Name, Kit: life.Squad[n.Name], HitPoints: models.HitPoints{Current: 22, Maximum: 22}}}}
	if err := fights.CreateEncounter(ctx(), e); err != nil {
		t.Fatal(err)
	}
	e.Combatants[0].Kit.Pack["Perban"] = 0
	e.CompanionTarget = &models.Combatant{SourceType: models.SourceMonster, SourceID: "absent"}
	if err := fights.SaveEncounterState(ctx(), id, e); err == nil {
		t.Fatal("expected rollback")
	}
	saved, err := fights.GetEncounterInCampaign(ctx(), id, e.ID)
	if err != nil || saved.Version != 0 || saved.Combatants[0].Kit.Pack["Perban"] != 1 {
		t.Fatal("partial inventory update", err)
	}
	saved.Combatants[0].HitPoints.Current = 0
	if err := fights.SaveEncounterState(ctx(), id, saved); err != nil {
		t.Fatal(err)
	}
	after, err := campaigns.GetCampaignByCampaignID(ctx(), id)
	if err != nil || len(after.World.Life.Party) != 0 || after.World.Life.Squad["Neris"].Soul != "fallen" {
		t.Fatal("death not synced", err)
	}
	dead, err := npc.GetNPCByName(ctx(), id, n.Name)
	if err != nil || dead.Status != models.NPCDead {
		t.Fatal("NPC status", err)
	}
}
