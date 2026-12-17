//go:build integration

package api

import (
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestDynamicGuard(t *testing.T) {
	h := newHarness(t, `{"action":"attack","target":"Pengawal Kerajaan","confidence":"high"}`)
	_, c := h.do(t, "POST", "/api/v1/campaigns", map[string]string{"title": "Menara Pasang", "created_by": "ashwoven-local"})
	root := "/api/v1/campaigns/" + c["id"].(string)
	_, player := h.do(t, "POST", root+"/characters", characterBody())
	h.do(t, "POST", root+"/npcs/presets", nil)
	_, created := h.do(t, "POST", root+"/sessions", map[string]string{"title": "Guard"})
	_, session := h.do(t, "POST", root+"/sessions/"+created["id"].(string)+"/start", nil)
	act := func(key, input string, tick int) {
		b, _ := json.Marshal(map[string]any{"session_id": session["session_id"], "tick": tick, "character_id": player["character_id"], "input": input})
		req := httptest.NewRequest("POST", root+"/actions", strings.NewReader(string(b)))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer "+testToken)
		req.Header.Set("Idempotency-Key", key)
		r := httptest.NewRecorder()
		h.server.router.ServeHTTP(r, req)
		if r.Code != 200 {
			t.Fatal(r.Code, r.Body)
		}
	}
	act("start", "Aku menyerang pengawal kerajaan", 0)
	act("start", "Aku menyerang pengawal kerajaan", 0)
	_, fights := h.doList(t, "GET", root+"/encounters")
	if len(fights) != 1 {
		t.Fatal("duplicate or missing encounter", len(fights))
	}
	_, e := h.do(t, "GET", root+"/encounters/active", nil)
	if e["dynamic"] != true || e["royal"] != true {
		t.Fatal(e)
	}
	for _, v := range e["combatants"].([]any) {
		hp := v.(map[string]any)["hit_points"].(map[string]any)
		if hp["current"] != hp["maximum"] {
			t.Fatal("free damage")
		}
	}
	if e["combatants"].([]any)[0].(map[string]any)["source_type"] == "monster" {
		r, _ := h.do(t, "POST", root+"/encounters/"+e["id"].(string)+"/next-turn", nil)
		if r.Code != 200 {
			t.Fatal(r.Body)
		}
	}
	act("retreat", "/mundur", 1)
	_, world := h.do(t, "GET", root+"/world", nil)
	if world["fight"] != nil || world["world"].(map[string]any)["watch"].(float64) > -20 {
		t.Fatal(world["fight"], world["world"])
	}

	act("again", "/serang Pengawal Kerajaan", 2)
	_, second := h.do(t, "GET", root+"/encounters/active", nil)
	fighters := second["combatants"].([]any)
	if len(fighters) != 3 {
		t.Fatalf("expected patrol, got %v", fighters)
	}
	for _, f := range fighters {
		if f.(map[string]any)["source_type"] == "character" {
			break
		}
		r, _ := h.do(t, "POST", root+"/encounters/"+second["id"].(string)+"/next-turn", nil)
		if r.Code != 200 {
			t.Fatal(r.Body)
		}
	}
	act("strike", "/serang Patroli Pelabuhan", 3)
	if h.stub.CallCount() != 1 {
		t.Fatal("unexpected provider request")
	}
	_, world = h.do(t, "GET", root+"/world", nil)
	if world["world"].(map[string]any)["tick"] != float64(4) {
		t.Fatal("strike did not resolve")
	}
}
