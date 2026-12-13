package ai

import (
	"context"
	"strings"
	"testing"

	"github.com/dnd-campaign/manager/internal/domain/models"
)

func sparse() *models.NPC {
	return &models.NPC{
		NPCID: "npc1", CampaignID: "camp1", Name: "Toblen Stonehill",
		Role: "innkeeper", Race: "human", Location: "the Stonehill Inn",
		Status: models.NPCAlive,
	}
}

// A DM names a person mid-scene and needs them to be someone. This fills in
// who they are without touching what they have earned.
func TestDescribeNPCFillsInWhoTheyAre(t *testing.T) {
	service, stub := NewStubService(`{
	  "appearance": "Broad, soft-handed, flour on his apron.",
	  "personality": "Anxious and eager to please.",
	  "voice": "Quick, hushed, trails off.",
	  "mannerisms": "Polishes the same tankard.",
	  "motivations": "Keep the inn open and his family out of it.",
	  "knowledge": ["The Redbrands drink here and never pay"]
	}`)

	described, err := service.DescribeNPC(context.Background(), &NPCDescriptionRequest{
		NPC: sparse(), Setting: "a frontier town on the Sword Coast",
	})
	if err != nil {
		t.Fatalf("DescribeNPC: %v", err)
	}
	if !strings.Contains(described.Appearance, "flour") {
		t.Errorf("appearance = %q", described.Appearance)
	}
	if described.Voice == "" || described.Mannerisms == "" {
		t.Errorf("described = %+v", described)
	}
	if len(described.Knowledge) != 1 {
		t.Errorf("knowledge = %v", described.Knowledge)
	}

	// What the DM already knows about them has to reach the prompt, or the
	// innkeeper comes back as a blacksmith.
	prompt := stub.LastPrompt()
	for _, want := range []string{"Toblen Stonehill", "innkeeper", "Sword Coast"} {
		if !strings.Contains(prompt, want) {
			t.Errorf("the prompt is missing %q:\n%s", want, prompt)
		}
	}
}

// Describing nobody is a caller error, not a provider call to pay for.
func TestDescribingNoNPCIsRefused(t *testing.T) {
	service, stub := NewStubService("unused")
	if _, err := service.DescribeNPC(context.Background(), &NPCDescriptionRequest{}); err == nil {
		t.Error("describing no NPC should be an error")
	}
	if len(stub.Requests) != 0 {
		t.Errorf("the provider was called %d times for nobody", len(stub.Requests))
	}
}

// A description is a person, not a plot. Anything it invents about the world
// becomes something the DM is then stuck with.
func TestDescriptionPromptStaysOutOfTheWorld(t *testing.T) {
	service, stub := NewStubService(`{"appearance": "x"}`)
	if _, err := service.DescribeNPC(context.Background(), &NPCDescriptionRequest{NPC: sparse()}); err != nil {
		t.Fatalf("DescribeNPC: %v", err)
	}

	system := strings.ToLower(stub.Requests[0].Messages[0].Content)
	for _, want := range []string{"do not invent", "not a plot"} {
		if !strings.Contains(system, want) {
			t.Errorf("the system prompt does not say %q:\n%s", want, system)
		}
	}
}

// Knowledge is bounded: a shopkeeper who knows forty secrets is a plot device,
// and all of it reaches every dialogue prompt.
func TestDescribedKnowledgeIsBounded(t *testing.T) {
	var facts []string
	for i := 0; i < 20; i++ {
		facts = append(facts, `"a thing they know"`)
	}
	service, _ := NewStubService(`{"appearance": "x", "knowledge": [` + strings.Join(facts, ",") + `]}`)

	described, err := service.DescribeNPC(context.Background(), &NPCDescriptionRequest{NPC: sparse()})
	if err != nil {
		t.Fatalf("DescribeNPC: %v", err)
	}
	if len(described.Knowledge) > MaxDescribedKnowledge {
		t.Errorf("kept %d facts, want at most %d", len(described.Knowledge), MaxDescribedKnowledge)
	}
}

// Blank entries are dropped rather than stored as empty strings the dialogue
// prompt would then render as a heading with nothing under it.
func TestBlankDescribedFieldsAreDropped(t *testing.T) {
	service, _ := NewStubService(`{"appearance": "  ", "voice": "Gruff.", "knowledge": ["", "  ", "A real fact"]}`)

	described, err := service.DescribeNPC(context.Background(), &NPCDescriptionRequest{NPC: sparse()})
	if err != nil {
		t.Fatalf("DescribeNPC: %v", err)
	}
	if described.Appearance != "" {
		t.Errorf("a blank appearance survived: %q", described.Appearance)
	}
	if len(described.Knowledge) != 1 || described.Knowledge[0] != "A real fact" {
		t.Errorf("knowledge = %v", described.Knowledge)
	}
}
