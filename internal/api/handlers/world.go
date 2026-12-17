package handlers

import (
	"fmt"
	"github.com/dnd-campaign/manager/internal/cast"
	"github.com/dnd-campaign/manager/internal/domain/models"
	"github.com/dnd-campaign/manager/internal/infrastructure/database/mongodb"
	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// World returns the player-facing fields in one rate-limited request.
func (h *CampaignHandler) World(c *gin.Context) {
	ctx := c.Request.Context()
	id, err := primitive.ObjectIDFromHex(c.Param("id"))
	if err != nil {
		c.Status(400)
		return
	}
	campaign, err := h.campaignRepo.GetCampaignByID(ctx, id)
	if err != nil {
		respondRepoError(c, err)
		return
	}
	if campaign == nil {
		c.Status(404)
		return
	}
	key := campaign.CampaignID
	party, err := h.characterRepo.SearchCharacters(ctx, key, "")
	if err != nil {
		respondRepoError(c, err)
		return
	}
	actors := []gin.H{}
	for _, a := range party {
		items := []string{}
		for _, i := range a.Inventory {
			label := i.Name
			if i.Quantity > 1 {
				label = fmt.Sprintf("%s × %d", i.Name, i.Quantity)
			}
			items = append(items, label)
		}
		actors = append(actors, gin.H{"name": a.Name, "id": a.CharacterID, "hp": a.CombatStats.HitPoints, "items": items, "gift": cast.CanGift(a)})
	}
	session, err := h.sessionRepo.GetActiveSession(ctx, key)
	if err != nil {
		respondRepoError(c, err)
		return
	}
	events, err := h.eventRepo.GetRecentEvents(ctx, key, mongodb.DefaultRecentEvents)
	if err != nil {
		respondRepoError(c, err)
		return
	}
	out := gin.H{"campaign": id.Hex(), "title": campaign.Title, "actors": actors, "history": models.NarrativeContext(events), "npcs": []gin.H{}}
	out["world"] = campaign.World
	out["revision"] = campaign.TurnVersion
	if campaign.CreatedBy == "ashwoven-local" {
		choices := []string{"Pengawal Kerajaan"}
		for _, m := range models.SRDMonsters() {
			choices = append(choices, m.Name)
		}
		out["opponents"] = choices
	}
	out["difficulty"] = gin.H{"persuasion": campaign.World.Difficulty(models.SkillPersuasion), "stealth": campaign.World.Difficulty(models.SkillStealth), "investigation": campaign.World.Difficulty(models.SkillInvestigation)}
	if session != nil {
		out["session"] = session.SessionID
		out["subtitle"] = session.Title
		location, err := h.locationRepo.GetCurrentLocation(ctx, key)
		if err != nil {
			respondRepoError(c, err)
			return
		}
		if location != nil {
			out["scene"] = location.SceneBlock()
			exits := []string{}
			for _, exit := range location.VisibleExits() {
				exits = append(exits, exit.Direction)
			}
			out["exits"] = exits
		}
		fight, err := h.encounterRepo.GetActiveEncounter(ctx, key)
		if err != nil {
			respondRepoError(c, err)
			return
		}
		if fight != nil {
			names := []string{}
			for _, a := range fight.Combatants {
				names = append(names, a.Name)
			}
			foes := []gin.H{}
			for _, c := range fight.Combatants {
				if c.SourceType == models.SourceMonster && !c.IsOut() && c.HitPoints.Current > 0 {
					foes = append(foes, gin.H{"name": c.Name, "hp": c.HitPoints.Current, "max": c.HitPoints.Maximum})
				}
			}
			monster := false
			companion := false
			initiative := []int{}
			for _, fighter := range fight.Combatants {
				initiative = append(initiative, fighter.Initiative)
			}
			if i := fight.CombatState.Turn; i >= 0 && i < len(fight.Combatants) {
				monster = fight.Combatants[i].SourceType == models.SourceMonster
				companion = fight.Combatants[i].SourceType == models.SourceCompanion
			}
			out["fight"] = gin.H{"version": fight.Version, "dynamic": fight.Dynamic, "foes": foes, "phase": fight.CombatState.Phase, "monster": monster, "companion": companion, "initiative": initiative, "id": fight.ID.Hex(), "name": fight.EncounterName, "round": fight.CombatState.Round, "turn": fight.CombatState.Turn, "actors": names}
		}
		people, err := h.npcRepo.GetNPCsByCampaign(ctx, key)
		if err != nil {
			respondRepoError(c, err)
			return
		}
		npcs := []gin.H{}
		available := []string{}
		visitors := []gin.H{}
		for _, n := range people {
			if ok, _ := n.CanConverse(); ok && cast.Visitor(n) {
				visitors = append(visitors, gin.H{"name": n.Name, "role": n.Role, "race": n.Race, "goal": n.Motivations, "trait": n.Personality})
			}
			if ok, _ := n.CanConverse(); ok && (cast.Match(n) || cast.Visitor(n)) {
				if campaign.World.Life == nil || campaign.World.Life.Absent[n.Name] == 0 {
					available = append(available, n.Name)
				}
			}
			if n.TimesMet == 0 && len(n.Memories) == 0 && !n.Seat().Valid() {
				continue
			}
			entry := gin.H{"stand": n.PublicStand, "seat": n.Seat(), "news": n.News, "name": n.Name, "disposition": n.Disposition}
			if secret := cast.Secret(n); secret != "" {
				entry["secret"] = secret
			}
			if l := len(n.Memories); l > 0 {
				entry["memory"] = n.Memories[l-1].Summary
			}
			npcs = append(npcs, entry)
		}
		out["npcs"] = npcs
		out["available"] = available
		out["visitors"] = visitors
	}
	c.JSON(200, out)
}
