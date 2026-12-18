// Command provider-check exercises the production AI adapter with fictional
// inputs only. It never opens a database or reads a player's campaign.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"github.com/dnd-campaign/manager/internal/domain/models"
	"github.com/dnd-campaign/manager/internal/infrastructure/ai"
	"os"
	"strings"
	"time"
)

// Never include raw provider responses, prompts or credentials in diagnostics.
func failure(stage string, err error) error {
	var remote *ai.Error
	if errors.As(err, &remote) {
		if remote.StatusCode == 400 && strings.Contains(strings.ToLower(remote.Message), "generate json") {
			return fmt.Errorf("%s HTTP 400 · provider could not generate JSON", stage)
		}
		return fmt.Errorf("%s failed · HTTP %d (0 means no usable response)", stage, remote.StatusCode)
	}
	if errors.Is(err, context.DeadlineExceeded) {
		return fmt.Errorf("%s timed out", stage)
	}
	return fmt.Errorf("%s failed during response processing or validation", stage)
}
func check(ctx context.Context, cfg ai.ClientConfig) error {
	svc, err := ai.NewService(cfg)
	if err != nil {
		return errors.New("check model and provider credentials")
	}
	defer svc.Close()
	result, err := svc.ExtractIntent(ctx, &ai.IntentRequest{Options: models.ActionOptions{Actor: "Nara", Skills: []models.Skill{models.SkillPersuasion}}, PlayerInput: "Aku mencoba membujuk dewan agar mendukung bantuan pangan untuk penduduk.", Situation: "Public port council hearing. The party can lobby for food relief."})
	if err != nil {
		return failure("intent", err)
	}
	fmt.Printf("Intent: %s · %s · %s (%d tokens)\n", result.Intent.Action, result.Intent.Skill, result.Intent.Proposal, result.TokensUsed)
	if result.Intent.Action != models.IntentSkillCheck || result.Intent.Skill != models.SkillPersuasion || result.Intent.Proposal != models.Relief {
		return errors.New("model returned an unexpected petition; no changes applied")
	}
	reply, err := svc.GenerateNarrative(ctx, &ai.NarrativeRequest{PlayerInput: "Aku menunggu hasil sidang.", Location: "Pelabuhan Menara Pasang", RecentEvents: "The council approved food relief by two votes. The vote has ended.", DMStyle: "Jawab satu kalimat dalam bahasa Indonesia.", NarrativeVoice: "Bahasa Indonesia"})
	if err != nil {
		return failure("narration", err)
	}
	if strings.TrimSpace(reply.Narrative) == "" {
		return errors.New("narration missing or provider unavailable")
	}
	fmt.Printf("Narration received (%d tokens). Total reported tokens: %d\n", reply.TokensUsed, reply.TokensUsed+result.TokensUsed)
	return nil
}
func run() error {
	live := flag.Bool("live", false, "authorize up to two potentially billable provider calls")
	provider := flag.String("provider", "groq", "groq, openai or deepseek")
	model := flag.String("model", "", "model ID (defaults to the project's Groq model for Groq)")
	flag.Parse()
	if !*live {
		return errors.New("no requests sent; pass -live to authorize the provider test")
	}
	var url, key string
	switch *provider {
	case "groq":
		url = "https://api.groq.com/openai/v1"
		key = "GROQ_API_KEY"
		if *model == "" {
			*model = "openai/gpt-oss-120b"
		}
	case "openai":
		url = "https://api.openai.com/v1"
		key = "OPENAI_API_KEY"
	case "deepseek":
		url = "https://api.deepseek.com"
		key = "DEEPSEEK_API_KEY"
	default:
		return errors.New("unknown provider")
	}
	if os.Getenv(key) == "" || *model == "" {
		return fmt.Errorf("set %s and -model before running", key)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 65*time.Second)
	defer cancel()
	return check(ctx, ai.ClientConfig{APIKey: os.Getenv(key), Provider: *provider, Model: *model, BaseURL: url, DisableRetries: true, RequestsPerHour: 2})
}
func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Println("PASS")
}
