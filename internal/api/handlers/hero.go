package handlers

import (
	"crypto/sha256"
	"fmt"
	"strings"
	"unicode"

	"github.com/dnd-campaign/manager/internal/domain/models"
	"github.com/gin-gonic/gin"
)

// Only cosmetic identity and catalogue choices cross the browser boundary.
// Reconnecting the same build must never reset server vitals or inventory.
type heroChoice struct {
	Name       string `json:"name" binding:"required,max=18"`
	Race       string `json:"race" binding:"required,max=32"`
	Variant    string `json:"variant" binding:"max=32"`
	Background string `json:"background" binding:"required,max=32"`
	Class      string `json:"class" binding:"required,max=32"`
}

func slug(value string) string {
	return strings.NewReplacer("-", "_", " ", "_").Replace(strings.ToLower(strings.TrimSpace(value)))
}
func (x heroChoice) build(campaign string) (*models.Character, error) {
	name := strings.TrimSpace(x.Name)
	if name == "" || strings.IndexFunc(name, unicode.IsControl) >= 0 {
		return nil, models.Invalid("invalid hero name")
	}
	role := models.Class(slug(x.Class))
	sub := role.SubclassKeys()
	if len(sub) == 0 {
		return nil, models.Invalid("unknown class")
	}
	info := models.BasicInfo{Race: models.Race(slug(x.Race)), Subrace: slug(x.Variant), Background: models.Background(slug(x.Background)), Classes: []models.ClassLevel{{Class: role, Level: 3, Subclass: sub[0]}}}
	hash := sha256.Sum256([]byte(strings.Join([]string{campaign, strings.ToLower(name), string(info.Race), info.Subrace, string(info.Background), string(role)}, "\x00")))
	ch := &models.Character{CampaignID: campaign, CharacterID: fmt.Sprintf("%x", hash[:12]), Name: name, Type: models.CharacterPlayer, BasicInfo: info}
	stats := models.AbilityScores{Strength: 10, Dexterity: 14, Constitution: 13, Intelligence: 12, Wisdom: 10, Charisma: 10}
	switch role {
	case "barbarian", "fighter", "paladin":
		stats.Strength = 16
	case "wizard":
		stats.Intelligence = 16
	case "cleric", "druid", "monk":
		stats.Wisdom = 16
	case "bard", "sorcerer", "warlock":
		stats.Charisma = 16
	default:
		stats.Dexterity = 16
	}
	ch.AbilityScores = stats
	ch.Equipment.Weapons = []models.InventoryItem{{ItemID: "starter-dagger", Name: "Dagger", Key: "dagger", Kind: models.ItemWeapon, Quantity: 1, Equipped: true, Weapon: &models.WeaponProperties{Category: models.WeaponSimple, DamageDice: "1d4", DamageType: models.DamagePiercing, Properties: []models.WeaponProperty{models.PropertyFinesse, models.PropertyLight}}}}
	if !info.Race.Valid() || !info.Background.Valid() {
		return nil, models.Invalid("invalid race or background")
	}
	ch.ApplyClassDefaults()
	if err := ch.ValidateSheet(); err != nil {
		return nil, err
	}
	return ch, nil
}
func (h *CharacterHandler) LinkHero(c *gin.Context) {
	id, ok := h.resolveCampaignID(c)
	if !ok {
		return
	}
	ctx := c.Request.Context()
	campaign, err := h.campaignRepo.GetCampaignByCampaignID(ctx, id)
	if err != nil {
		respondRepoError(c, err)
		return
	}
	if campaign == nil || campaign.CreatedBy != "ashwoven-local" {
		c.Status(403)
		return
	}
	var body heroChoice
	if err := c.ShouldBindJSON(&body); err != nil {
		badRequest(c, "invalid hero")
		return
	}
	hero, err := body.build(id)
	if err != nil {
		badRequest(c, err.Error())
		return
	}
	find := func() (*models.Character, error) {
		return h.characterRepo.GetCharacterByCharacterID(ctx, id, hero.CharacterID)
	}
	old, err := find()
	if err != nil {
		respondRepoError(c, err)
		return
	}
	if old == nil {
		if err := h.characterRepo.CreateCharacter(ctx, hero); err != nil {
			if old, readErr := find(); readErr != nil || old == nil {
				respondRepoError(c, err)
				return
			}
		}
	}
	c.JSON(200, gin.H{"id": hero.CharacterID})
}
