package protocol

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestRepairJSONMarkdownAndCommonSyntaxErrors(t *testing.T) {
	raw := strings.Join([]string{
		"# ChatGPT response",
		"```json",
		"{",
		"  “protocol”: “english-learning”,",
		"  “payload”: {",
		"    ‘selected_words’: [‘make’, ‘time’,],",
		"    “article”: {“title”: “A quote: “Really?””, “text”: “A short\\narticle.”,},",
		"  },",
		"}",
		"```",
	}, "\n")

	repaired, err := RepairJSON(raw)
	if err != nil {
		t.Fatalf("RepairJSON() error = %v", err)
	}
	if !json.Valid([]byte(repaired)) {
		t.Fatalf("RepairJSON() returned invalid JSON: %s", repaired)
	}
	var got map[string]any
	if err := json.Unmarshal([]byte(repaired), &got); err != nil {
		t.Fatalf("repaired JSON cannot be unmarshaled: %v", err)
	}
	if got["protocol"] != "english-learning" {
		t.Fatalf("protocol = %v", got["protocol"])
	}
	payload := got["payload"].(map[string]any)
	article := payload["article"].(map[string]any)
	if article["title"] != `A quote: "Really?"` {
		t.Fatalf("title = %v", article["title"])
	}
}

func TestRepairJSONMissingCommaAndClosingBrackets(t *testing.T) {
	raw := `{protocol: "english-learning", payload: {items: [1 2 3,], note: 'learner\'s note'}`
	repaired, err := RepairJSON(raw)
	if err != nil {
		t.Fatalf("RepairJSON() error = %v", err)
	}
	if !json.Valid([]byte(repaired)) {
		t.Fatalf("RepairJSON() returned invalid JSON: %s", repaired)
	}
	if !strings.Contains(repaired, `"items"`) || !strings.Contains(repaired, `"learner's note"`) {
		t.Fatalf("repaired JSON lost expected fields: %s", repaired)
	}
}

func TestCleanJSONUsesRepairCompatibilityEntryPoint(t *testing.T) {
	cleaned := CleanJSON("Here is the result:\n```json\n{'ok': true,}\n```")
	var got map[string]bool
	if err := json.Unmarshal([]byte(cleaned), &got); err != nil {
		t.Fatalf("CleanJSON() returned invalid JSON: %v", err)
	}
	if !got["ok"] {
		t.Fatal("CleanJSON() did not preserve the JSON value")
	}
}
