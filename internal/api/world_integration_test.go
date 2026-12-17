//go:build integration

package api

import (
	"encoding/json"
	"github.com/dnd-campaign/manager/internal/domain/models"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestWorldSurvivesSessionChangeAndSettlesOnce(t *testing.T) {
	h := newHarness(t, `{"action":"talk","target":"Lyra","npc_outcome":"threatened","confidence":"high"}`, "Stop.",
		`{"action":"unclear","clarification":"Who?","confidence":"low"}`,
		`{"action":"narrative","confidence":"high"}`, "A", `{"action":"narrative","confidence":"high"}`, "B",
		`{"action":"narrative","confidence":"high"}`, "C", `{"action":"narrative","confidence":"high"}`, "D")
	root := "/api/v1/campaigns/" + h.campaign(t)
	other := "/api/v1/campaigns/" + h.campaign(t)
	_, player := h.do(t, "POST", root+"/characters", characterBody())
	h.do(t, "POST", root+"/npcs", map[string]string{"name": "Lyra"})
	start := func() string {
		_, created := h.do(t, "POST", root+"/sessions", map[string]string{"title": "Test"})
		r, s := h.do(t, "POST", root+"/sessions/"+created["id"].(string)+"/start", nil)
		if r.Code != 200 {
			t.Fatal(r.Body)
		}
		return s["session_id"].(string)
	}
	state := func(path string) models.WorldState {
		r, _ := h.do(t, "GET", path+"/world", nil)
		var view struct {
			World models.WorldState `json:"world"`
		}
		if r.Code != 200 || json.Unmarshal(r.Body.Bytes(), &view) != nil {
			t.Fatal(r.Body)
		}
		return view.World
	}
	act := func(session, key string, tick int, want int) {
		body, _ := json.Marshal(map[string]any{"session_id": session, "tick": tick, "character_id": player["character_id"], "input": key})
		req := httptest.NewRequest("POST", root+"/actions", strings.NewReader(string(body)))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer "+testToken)
		req.Header.Set("Idempotency-Key", key)
		r := httptest.NewRecorder()
		h.server.router.ServeHTTP(r, req)
		if r.Code != want {
			t.Fatalf("%s got %d %s", key, r.Code, r.Body)
		}
	}
	first := start()
	act(first, "threaten", 0, 200)
	second := start()
	act(first, "stale session", 1, 409)
	act(first, "threaten", 0, 200)
	act(second, "uncertain", 1, 200)
	w := state(root)
	if w.Tick != 1 || len(w.Pending) != 1 || w.Pending[0].Due != 4 || w.Locals != -15 || h.stub.CallCount() != 3 {
		t.Fatal(w, h.stub.CallCount())
	}
	for i, key := range []string{"wait", "rest", "leave", "return"} {
		act(second, key, i+1, 200)
	}
	w = state(root)
	if w.Tick != 5 || w.Watch != -15 || len(w.Pending) != 0 || state(other).Tick != 0 || h.stub.CallCount() != 11 {
		t.Fatal(w, h.stub.CallCount())
	}
	if !strings.Contains(h.stub.LastPrompt(), "watch -15") {
		t.Fatal("world state missing from narration")
	}
	if w.Recent[len(w.Recent)-1].Origin != 1 {
		t.Fatal("lost origin")
	}
}

func TestCastImport(t *testing.T) {
	h := newHarness(t)
	root := "/api/v1/campaigns/" + h.campaign(t)
	h.do(t, "POST", root+"/npcs", map[string]string{"name": "Lyra", "role": "Penjaga peta", "personality": "Original"})
	for _, expected := range []float64{99, 0} {
		r, d := h.do(t, "POST", root+"/npcs/presets", nil)
		if r.Code != 200 || d["added"] != expected {
			t.Fatal(r.Body)
		}
	}
	_, created := h.do(t, "POST", root+"/sessions", map[string]string{"title": "Roster"})
	h.do(t, "POST", root+"/sessions/"+created["id"].(string)+"/start", nil)
	r, d := h.do(t, "GET", root+"/world", nil)
	list, ok := d["available"].([]any)
	if !ok || len(list) != 100 || strings.Contains(r.Body.String(), "Menghapus satu pulau") {
		t.Fatal(r.Body)
	}
	r, _ = h.do(t, "GET", root+"/npcs", nil)
	if !strings.Contains(r.Body.String(), "Original") {
		t.Fatal("overwritten")
	}
}
