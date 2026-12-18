package ai

import (
	"context"
	"encoding/json"
	"github.com/dnd-campaign/manager/internal/domain/models"
	"io"
	"net/http"
	"reflect"
	"strings"
	"testing"
)

type structuredTransport func(*http.Request) (*http.Response, error)

func (f structuredTransport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }
func TestGroqSchema(t *testing.T) {
	for _, model := range []string{"openai/gpt-oss-120b", "openai/gpt-oss-20b"} {
		cfg := ClientConfig{BaseURL: "https://api.groq.com/openai/v1", Model: model, APIKey: "dummy", Provider: "groq"}
		svc, err := NewService(cfg)
		if err != nil {
			t.Fatal(err)
		}
		c := NewOpenAICompatibleClient(cfg)
		c.httpClient.Transport = structuredTransport(func(r *http.Request) (*http.Response, error) {
			var q ChatRequest
			if err := json.NewDecoder(r.Body).Decode(&q); err != nil {
				t.Fatal(err)
			}
			if q.ReasoningEffort != "low" || q.MaxTokens != 1536 || q.ResponseFormat.Type != "json_schema" || q.ResponseFormat.JSONSchema["strict"] != true {
				t.Fatal("wrong Groq format")
			}
			return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(`{"choices":[{"message":{"content":"{\"action\":\"narrative\",\"confidence\":\"high\"}"}}]}`))}, nil
		})
		svc.client = c
		if _, err = svc.ExtractIntent(context.Background(), &IntentRequest{PlayerInput: "Aku menunggu", Options: models.ActionOptions{Actor: "Iris"}}); err != nil {
			t.Fatal(err)
		}
		svc.Close()
		for _, name := range []string{"intent", "tactics"} {
			schema := decisionFormat(cfg, name).JSONSchema["schema"].(map[string]any)
			props := schema["properties"].(map[string]any)
			keys := schema["required"].([]string)
			if len(keys) != len(props) || schema["additionalProperties"] != false {
				t.Fatal(name)
			}
			for _, key := range keys {
				if props[key] == nil {
					t.Fatal(key)
				}
			}
			if name == "intent" {
				for _, f := range reflect.VisibleFields(reflect.TypeOf(models.Intent{})) {
					key := strings.Split(f.Tag.Get("json"), ",")[0]
					if key != "actor" && key != "raw_input" && props[key] == nil {
						t.Fatal(key)
					}
				}
			}
		}
		cfg.BaseURL = "https://example.org"
		if decisionFormat(cfg, "intent").Type != "json_object" {
			t.Fatal("other provider affected")
		}
	}
}
