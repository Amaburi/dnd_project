package main

import (
	"context"
	"encoding/json"
	"github.com/dnd-campaign/manager/internal/infrastructure/ai"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
)

func TestProviderCheck(t *testing.T) {
	for _, status := range []int{200, 503} {
		var count atomic.Int32
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			n := count.Add(1)
			if status != 200 {
				w.WriteHeader(status)
				return
			}
			text := "Bantuan pangan disetujui."
			if n == 1 {
				text = `{"action":"skill_check","skill":"persuasion","proposal":"relief","suggested_dc":15,"confidence":"high"}`
			}
			json.NewEncoder(w).Encode(map[string]any{"choices": []any{map[string]any{"message": map[string]string{"role": "assistant", "content": text}, "finish_reason": "stop"}}})
		}))
		err := check(context.Background(), ai.ClientConfig{APIKey: "test", Provider: "test", Model: "test", BaseURL: server.URL, DisableRetries: true})
		server.Close()
		if status == 200 && (err != nil || count.Load() != 2) || status != 200 && (err == nil || count.Load() != 1) {
			t.Fatalf("status %d calls %d err %v", status, count.Load(), err)
		}
	}
}

func TestSafeJSONError(t *testing.T) {
	err := failure("intent", &ai.Error{StatusCode: 400, Message: "Failed to generate JSON. private data"})
	if err.Error() != "intent HTTP 400 · provider could not generate JSON" {
		t.Fatal(err)
	}
}
