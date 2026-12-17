package handlers

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"github.com/dnd-campaign/manager/internal/domain/models"
	"net/http"
	"time"

	"github.com/dnd-campaign/manager/internal/application/turn"
	"github.com/dnd-campaign/manager/internal/infrastructure/ai"
	"github.com/dnd-campaign/manager/internal/infrastructure/database/mongodb"
	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// ActionHandler runs a player's turn.
//
// This is the endpoint a client calls per player action: one request parses the
// sentence, resolves it against the rules, persists the consequences, narrates
// the verdict and appends it to the campaign's log.
type ActionHandler struct {
	turns        *turn.Service
	campaignRepo *mongodb.CampaignRepository
}

// NewActionHandler creates a new action handler.
func NewActionHandler(turns *turn.Service, campaignRepo *mongodb.CampaignRepository) *ActionHandler {
	return &ActionHandler{turns: turns, campaignRepo: campaignRepo}
}

// actionRequest is the body a client posts.
type actionRequest struct {
	Revision    *int64 `json:"revision,omitempty"`
	Encounter   string `json:"encounter,omitempty" binding:"max=128"`
	Tick        *int64 `json:"tick,omitempty"`
	SessionID   string `json:"session_id" binding:"max=128"`
	CharacterID string `json:"character_id" binding:"required"`
	Input       string `json:"input" binding:"required,max=4096"`
	Scene       string `json:"scene" binding:"max=1024"`

	NarrativeVoice string `json:"narrative_voice" binding:"max=1024"`
	CombatTone     string `json:"combat_tone" binding:"max=1024"`
}

// TakeAction handles POST /api/v1/campaigns/:id/actions
func (h *ActionHandler) TakeAction(c *gin.Context) { h.action(c, false) }
func (h *ActionHandler) Status(c *gin.Context)     { h.action(c, true) }
func (h *ActionHandler) action(c *gin.Context, statusOnly bool) {
	id, err := primitive.ObjectIDFromHex(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid campaign ID"})
		return
	}

	campaign, err := h.campaignRepo.GetCampaignByID(c.Request.Context(), id)
	if err != nil {
		respondRepoError(c, err)
		return
	}
	if campaign == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "campaign not found"})
		return
	}

	var body actionRequest
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	encoded, _ := json.Marshal(body)
	fingerprint := fmt.Sprintf("%x", sha256.Sum256(encoded))
	// Fall back to the campaign's own voice when the client does not override it.
	voice := body.NarrativeVoice
	if voice == "" {
		voice = campaign.AIPersonality.NarrativeVoice
	}

	key := ""
	if keys := c.Request.Header.Values("Idempotency-Key"); len(keys) > 0 {
		raw := keys[0]
		if raw == "" || len(raw) > 128 || len(keys) != 1 {
			c.JSON(400, gin.H{"error": "invalid idempotency key"})
			return
		}
		key = fmt.Sprintf("%x", sha256.Sum256([]byte(raw)))
	}
	if statusOnly || body.SessionID != "" {
		if key == "" || body.SessionID == "" {
			c.JSON(400, gin.H{"error": "session and key required"})
			return
		}
		e, err := h.turns.Receipt(c.Request.Context(), campaign.CampaignID, key)
		if err != nil {
			respondRepoError(c, err)
			return
		}
		if e != nil && (e.RequestHash != fingerprint || e.SessionID != body.SessionID) {
			respondRepoError(c, models.ErrConflict)
			return
		}
		if e != nil {
			c.JSON(200, gin.H{"confirmed": true, "speaker": e.Speaker, "dice": e.Narrative.DiceResults, "session_id": e.SessionID, "narration": e.Narrative.AIGeneratedText, "cost_usd": e.Metadata.CostUSD, "tokens_used": e.AIContext.PromptTokens + e.AIContext.CompletionTokens})
			return
		}
		if statusOnly {
			c.JSON(200, gin.H{"confirmed": false})
			return
		}
	}
	if body.Revision != nil && *body.Revision != campaign.TurnVersion {
		respondRepoError(c, models.ErrConflict)
		return
	}
	if body.Tick != nil && *body.Tick != campaign.World.Tick {
		respondRepoError(c, models.ErrConflict)
		return
	}
	// Bound provider retries and leave time for a response before the HTTP write deadline.
	ctx, cancel := context.WithTimeout(c.Request.Context(), 60*time.Second)
	defer cancel()
	result, err := h.turns.TakeAction(ctx, &turn.Request{
		CampaignID: campaign.CampaignID,
		Ashwoven:   campaign.CreatedBy == "ashwoven-local",
		Encounter:  body.Encounter,
		Version:    campaign.TurnVersion, World: campaign.World,
		ActionKey: key, ExpectedSession: body.SessionID, RequestHash: fingerprint,
		CharacterID: body.CharacterID,
		Input:       body.Input,
		Scene:       body.Scene,
		Style:       ai.NarrationStyle{NarrativeVoice: voice, CombatTone: body.CombatTone},
	})
	if err != nil {
		respondRepoError(c, err)
		return
	}

	// A turn that could not be read is a question, not a failure: the client
	// shows the clarification and the player answers it.
	c.JSON(http.StatusOK, result)
}
