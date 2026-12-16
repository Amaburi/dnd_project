package ai

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
)

func TestLocalProviderContract(t *testing.T) {
	var calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/chat/completions" || r.Header.Get("Authorization") != "Bearer test-only" || r.Method != "POST" {
			t.Error("invalid provider request")
		}
		var body struct {
			Model    string
			Messages []json.RawMessage
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.Model != "test-model" || len(body.Messages) == 0 {
			t.Error("invalid prompt")
		}
		text := "Lonceng berbunyi."
		if calls.Add(1) == 1 {
			text = `{"action":"narrative","confidence":"high"}`
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]any{"choices": []any{map[string]any{"message": map[string]string{"role": "assistant", "content": text}, "finish_reason": "stop"}}, "usage": map[string]int{"prompt_tokens": 10, "completion_tokens": 5, "total_tokens": 15}})
	}))
	defer server.Close()
	svc, err := NewService(ClientConfig{Provider: "local", BaseURL: server.URL + "/v1", Model: "test-model", APIKey: "test-only", Pricing: Pricing{PromptUSDPerMillion: 1, CompletionUSDPerMillion: 2}})
	if err != nil {
		t.Fatal(err)
	}
	defer svc.Close()
	intent, err := svc.ExtractIntent(context.Background(), &IntentRequest{PlayerInput: "Aku mengamati laut"})
	if err != nil || intent.Intent.Action != "narrative" {
		t.Fatalf("intent: %v %v", intent, err)
	}
	result, err := svc.GenerateNarrative(context.Background(), &NarrativeRequest{PlayerInput: "Aku mengamati laut"})
	if err != nil || result.Narrative != "Lonceng berbunyi." || result.Cost <= 0 || result.TokensUsed != 15 || calls.Load() != 2 {
		t.Fatalf("narration: %v %v", result, err)
	}
}
