package ai

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/dnd-campaign/manager/internal/domain/models"
)

// MaxDescribedKnowledge bounds what a generated NPC is given to know.
//
// A shopkeeper who knows forty secrets is a plot device rather than a person,
// and every one of those facts reaches every dialogue prompt they appear in.
const MaxDescribedKnowledge = 5

// NPCDescriptionRequest asks who a named person actually is.
type NPCDescriptionRequest struct {
	NPC *models.NPC

	// Setting is the campaign's flavour, so a frontier innkeeper does not come
	// back sounding like a courtier.
	Setting string
	Tone    string
}

// NPCDescription is a person, filled in.
//
// Only the descriptive half. Disposition, memories and status are absent on
// purpose: those are earned in play, and a generator handing out a friendship
// would undo the whole point of tracking them.
type NPCDescription struct {
	Appearance  string   `json:"appearance"`
	Personality string   `json:"personality"`
	Voice       string   `json:"voice"`
	Mannerisms  string   `json:"mannerisms"`
	Motivations string   `json:"motivations"`
	Knowledge   []string `json:"knowledge"`

	TokensUsed int
	Cost       float64
}

// DescribeNPC fills in who someone is.
func (s *Service) DescribeNPC(ctx context.Context, req *NPCDescriptionRequest) (*NPCDescription, error) {
	if req.NPC == nil {
		return nil, fmt.Errorf("describing an NPC needs an NPC")
	}
	npc := req.NPC

	response, err := s.completeTemplate(ctx, "npc_appearance", 500, map[string]string{
		"npc_name":     npc.Name,
		"npc_role":     orPlaceholder(npc.Role, "a local of no particular standing"),
		"npc_race":     orPlaceholder(npc.Race, "unspecified"),
		"npc_location": orPlaceholder(npc.Location, "wherever the party found them"),
		"setting":      orPlaceholder(req.Setting, "a typical Dungeons & Dragons world"),
		"tone":         orPlaceholder(req.Tone, "grounded and plain"),
		"known":        orPlaceholder(existingDetail(npc), "nothing yet"),
	})
	if err != nil {
		return nil, err
	}

	described, err := ParseNPCDescription(response.Text)
	if err != nil {
		return nil, err
	}
	described.TokensUsed = response.TokensUsed
	described.Cost = response.Cost
	return described, nil
}

// ParseNPCDescription reads a description out of a model's reply and tidies it.
func ParseNPCDescription(content string) (*NPCDescription, error) {
	payload := extractJSONObject(content)
	if payload == "" {
		return nil, models.Invalid("no JSON object found in the model's reply")
	}

	var described NPCDescription
	if err := json.Unmarshal([]byte(payload), &described); err != nil {
		return nil, models.Invalid("the model's reply was not valid JSON: %v", err)
	}

	// A blank field is dropped rather than stored: the dialogue prompt renders
	// each as a heading, and a heading with nothing under it reads as an
	// invitation to invent something.
	described.Appearance = strings.TrimSpace(described.Appearance)
	described.Personality = strings.TrimSpace(described.Personality)
	described.Voice = strings.TrimSpace(described.Voice)
	described.Mannerisms = strings.TrimSpace(described.Mannerisms)
	described.Motivations = strings.TrimSpace(described.Motivations)

	facts := make([]string, 0, len(described.Knowledge))
	for _, fact := range described.Knowledge {
		if trimmed := strings.TrimSpace(fact); trimmed != "" {
			facts = append(facts, trimmed)
		}
		if len(facts) >= MaxDescribedKnowledge {
			break
		}
	}
	described.Knowledge = facts

	return &described, nil
}

// ApplyTo fills in the blanks on an NPC and reports which fields it filled.
//
// It never overwrites. Anything the DM already wrote is theirs, and a generator
// that quietly replaced a hand-written voice would make the feature something
// you could not safely run twice.
func (d *NPCDescription) ApplyTo(npc *models.NPC) []string {
	var filled []string

	fields := []struct {
		name   string
		target *string
		value  string
	}{
		{"appearance", &npc.Appearance, d.Appearance},
		{"personality", &npc.Personality, d.Personality},
		{"voice", &npc.Voice, d.Voice},
		{"mannerisms", &npc.Mannerisms, d.Mannerisms},
		{"motivations", &npc.Motivations, d.Motivations},
	}
	for _, f := range fields {
		if strings.TrimSpace(*f.target) == "" && f.value != "" {
			*f.target = f.value
			filled = append(filled, f.name)
		}
	}

	if len(npc.Knowledge) == 0 && len(d.Knowledge) > 0 {
		npc.Knowledge = append([]string(nil), d.Knowledge...)
		filled = append(filled, "knowledge")
	}
	return filled
}

// existingDetail renders what is already known, so the model builds on it
// rather than contradicting it.
func existingDetail(npc *models.NPC) string {
	var parts []string
	for _, held := range []struct{ label, value string }{
		{"appearance", npc.Appearance},
		{"personality", npc.Personality},
		{"voice", npc.Voice},
		{"mannerisms", npc.Mannerisms},
		{"motivations", npc.Motivations},
	} {
		if value := strings.TrimSpace(held.value); value != "" {
			parts = append(parts, fmt.Sprintf("%s: %s", held.label, value))
		}
	}
	if len(npc.Knowledge) > 0 {
		parts = append(parts, "knows: "+strings.Join(npc.Knowledge, "; "))
	}
	return strings.Join(parts, "\n")
}
