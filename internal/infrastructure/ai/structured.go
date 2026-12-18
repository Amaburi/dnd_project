package ai

import "strings"

func groqOSS(url, model string) bool {
	return strings.TrimRight(url, "/") == "https://api.groq.com/openai/v1" && (model == "openai/gpt-oss-120b" || model == "openai/gpt-oss-20b")
}

// Keep the provider schema aligned with the prompt. Mechanical legality still
// depends on the actor's options and the server's normal validation.
func decisionFormat(cfg ClientConfig, name string) *ResponseFormat {
	if !groqOSS(cfg.BaseURL, cfg.Model) {
		return JSONObjectFormat()
	}
	props := map[string]any{}
	var required []string
	add := func(kind, names string) {
		for _, key := range strings.Fields(names) {
			props[key] = map[string]string{"type": kind}
			required = append(required, key)
		}
	}
	add("string", "action target rationale")
	if name == "tactics" {
		add("boolean", "retreat escape")
	} else {
		add("string", "skill ability weapon spell item advantage maneuver combat_action cover interaction proposal npc_outcome confidence clarification")
		add("integer", "slot_level feet suggested_dc")
		add("boolean", "stand_up ally_beside_target")
		props["leaving"] = map[string]any{"type": "array", "items": map[string]string{"type": "string"}}
		required = append(required, "leaving")
		props["action"] = map[string]any{"type": "string", "enum": strings.Fields("attack skill_check saving_throw cast_spell use_item move talk interact combat_action narrative unclear")}
	}
	return &ResponseFormat{Type: "json_schema", JSONSchema: map[string]any{"name": name, "strict": true, "schema": map[string]any{"type": "object", "properties": props, "required": required, "additionalProperties": false}}}
}
