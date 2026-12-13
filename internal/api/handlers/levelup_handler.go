package handlers

import (
	"net/http"

	"github.com/dnd-campaign/manager/internal/domain/models"
	"github.com/gin-gonic/gin"
)

// levelUpRequest is a level a player is taking.
//
// Class may be omitted, and then the level goes into the class the character
// already has the most of -- which is what a single-classed character always
// means. HitPointsRolled may be omitted too, and then the PHB's fixed value
// applies, because taking the average is a legal choice rather than a
// concession.
type levelUpRequest struct {
	Class           models.Class `json:"class,omitempty"`
	Subclass        string       `json:"subclass,omitempty"`
	HitPointsRolled int          `json:"hit_points_rolled,omitempty"`
}

type levelUpResponse struct {
	LevelUp   models.LevelUpResult `json:"level_up"`
	Character *models.Character    `json:"character"`
}

// LevelUp handles POST /api/v1/campaigns/:id/characters/:char_id/level-up
//
// The rules live on the character (AwardXP, CanLevelUp, LevelUp); this moves
// the character between the request and the store. The hit die is the player's
// to roll -- the roller is not called here, because a level up is a decision
// made at the table and the number arrives with the request.
func (h *CharacterHandler) LevelUp(c *gin.Context) {
	campaignID, ok := h.resolveCampaignID(c)
	if !ok {
		return
	}
	charID, ok := characterID(c)
	if !ok {
		return
	}

	var req levelUpRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		badRequest(c, err.Error())
		return
	}

	ctx := c.Request.Context()
	character, err := h.characterRepo.GetCharacterInCampaign(ctx, campaignID, charID)
	if err != nil {
		respondRepoError(c, err)
		return
	}
	if character == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "character not found"})
		return
	}

	choice := models.LevelUp{Class: req.Class, Subclass: req.Subclass, HitPointsRolled: req.HitPointsRolled}
	if choice.Class == "" {
		choice.Class = mainClass(character)
	}

	result, err := character.LevelUp(choice)
	if err != nil {
		respondRepoError(c, err)
		return
	}
	if err := h.characterRepo.UpdateCharacter(ctx, campaignID, character); err != nil {
		respondRepoError(c, err)
		return
	}

	c.JSON(http.StatusOK, levelUpResponse{LevelUp: result, Character: character})
}

// mainClass is the class a level goes into when the request does not say: the
// one the character already has the most levels of.
func mainClass(c *models.Character) models.Class {
	best := models.Class("")
	highest := 0
	for _, cl := range c.BasicInfo.Classes {
		if cl.Level > highest {
			best, highest = cl.Class, cl.Level
		}
	}
	return best
}
