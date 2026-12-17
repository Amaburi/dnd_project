package mongodb

import (
	"context"
	"github.com/dnd-campaign/manager/internal/domain/models"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"strings"
)

// Commit the initiative cursor, target vitals, party supplies and mortal
// transitions together. Player actions already own a turn transaction.
func (r *EncounterRepository) saveParty(ctx context.Context, id string, e *models.CombatEncounter) error {
	session, err := r.client.Client().StartSession()
	if err != nil {
		return err
	}
	defer session.EndSession(ctx)
	return mongo.WithSession(ctx, session, func(sc mongo.SessionContext) error {
		if err := session.StartTransaction(); err != nil {
			return err
		}
		defer session.AbortTransaction(sc)
		if err := r.SaveEncounter(sc, id, e); err != nil {
			return err
		}
		if t := e.CompanionTarget; t != nil {
			switch t.SourceType {
			case models.SourceMonster:
				err = NewMonsterRepository(r.client).UpdateHitPoints(sc, id, t.SourceID, t.HitPoints)
			case models.SourceCharacter:
				err = NewCharacterRepository(r.client).UpdateVitals(sc, id, t.SourceID, t.HitPoints, t.DeathSaves)
			}
			if err != nil {
				return err
			}
		}
		campaigns := NewCampaignRepository(r.client)
		campaign, err := campaigns.GetCampaignByCampaignID(sc, id)
		if err != nil {
			return err
		}
		if campaign == nil || campaign.World.Life == nil {
			return models.ErrConflict
		}
		life := campaign.World.Life
		if life.Squad == nil {
			life.Squad = map[string]*models.Companion{}
		}
		for i := range e.Combatants {
			c := &e.Combatants[i]
			if c.SourceType != models.SourceCompanion || c.Kit == nil {
				continue
			}
			if strings.ContainsAny(c.Name, ".$") || c.Name == "" {
				return models.ErrConflict
			}
			k := c.Kit
			k.HP = c.HitPoints.Current
			if k.HP <= 0 {
				if k.Soul != "destroyed" {
					k.Soul = "fallen"
				}
				if old := life.Squad[c.Name]; old == nil || old.Soul == "alive" {
					if err := NewNPCRepository(r.client).TransitionCompanion(sc, id, c.SourceID, models.NPCDead); err != nil {
						return err
					}
					kept := []string{}
					for _, name := range life.Party {
						if name != c.Name {
							kept = append(kept, name)
						}
					}
					life.Party = kept
					if life.Milestones == nil {
						life.Milestones = map[string][]string{}
					}
					for _, name := range append(kept, c.Name) {
						notes := append([]string{c.Name + " gugur di " + e.EncounterName}, life.Milestones[name]...)
						life.Milestones[name] = notes[:min(6, len(notes))]
					}
					life.Log = append([]string{c.Name + " gugur di " + e.EncounterName + "."}, life.Log...)
					life.Log = life.Log[:min(8, len(life.Log))]
				}
			}
			life.Squad[c.Name] = k
		}
		if e.Dynamic && e.VictoryConditions.Outcome != nil && *e.VictoryConditions.Outcome == "victory" && len(life.Party) > 0 {
			life.Chest += 6
			life.Log = append([]string{"Kemenangan · 6 emas masuk ke peti rekan."}, life.Log...)
			life.Log = life.Log[:min(8, len(life.Log))]
			for _, name := range life.Party {
				if life.Milestones == nil {
					life.Milestones = map[string][]string{}
				}
				notes := append([]string{"Menang bersama di " + e.EncounterName}, life.Milestones[name]...)
				life.Milestones[name] = notes[:min(6, len(notes))]
			}
		}
		result, err := r.client.Database().Collection(string(Campaigns)).UpdateOne(sc, revisionFilter(bson.M{"campaign_id": id}, "turn_version", campaign.TurnVersion), bson.M{"$set": bson.M{"world.life": life}, "$inc": bson.M{"turn_version": 1}})
		if err != nil {
			return err
		}
		if result.MatchedCount != 1 {
			return models.ErrConflict
		}
		return session.CommitTransaction(sc)
	})
}
