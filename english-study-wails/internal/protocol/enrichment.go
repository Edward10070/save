package protocol

import (
	"encoding/json"
	"fmt"
	"strings"

	"english-study/internal/store"
)

type EnrichmentEnvelope struct {
	Protocol      string            `json:"protocol"`
	SchemaVersion string            `json:"schema_version"`
	MessageType   string            `json:"message_type"`
	Payload       EnrichmentPayload `json:"payload"`
}
type EnrichmentPayload struct {
	Words []EnrichedWord `json:"words"`
}
type EnrichedWord struct {
	InputWord string            `json:"input_word"`
	MeaningZH string            `json:"meaning_zh"`
	Senses    []store.WordSense `json:"senses"`
}

func BuildEnrichmentPrompt(words []store.Vocabulary) string {
	items := make([]map[string]any, 0, len(words))
	for _, w := range words {
		items = append(items, map[string]any{"input_word": w.PromptWord, "display_word": w.Word, "current_part_of_speech": w.PartOfSpeech, "usage_scene": w.UsageSceneMajor, "phrase": w.Phrase, "example": w.ExampleSentence, "chinese_hint": w.LearningNoteZH})
	}
	input, _ := json.MarshalIndent(items, "", "  ")
	return fmt.Sprintf(`You are enriching a local English vocabulary database.

Create the major meanings that are still useful in modern general English for every input word.
Use Chinese only in meaning_zh as a short memory aid.
Use English for every definition, context, grammar explanation, caution, collocation, and example.
meaning_zh must contain concise major Chinese meanings, separated with Chinese semicolons when needed.
The supplied Chinese note is only a weak hint; do not copy long study instructions into meaning_zh.
Include common spoken, written, workplace, and idiomatic meanings when genuinely useful.
Exclude obsolete meanings and extremely specialist meanings unless they are common enough for recognition.
Use importance values: core, useful, or recognition.
Use register values such as neutral, formal, informal, spoken, written, technical, or literary.
Every definition must be clear enough for a B1-B2 learner and must not define a word only by a near-synonym.
Return exactly one JSON object, with no Markdown and no text outside JSON.

Input words:
%s

Required output:
{
  "protocol": "english-learning",
  "schema_version": "1.0",
  "message_type": "vocabulary_enrichment_result",
  "payload": {
    "words": [
      {
        "input_word": "example",
        "meaning_zh": "例子；范例",
        "senses": [
          {
            "sense_order": 1,
            "part_of_speech": "noun",
            "definition_en": "A thing, person, or situation that shows what something is like.",
            "usage_context_en": "Used when explaining an idea by showing a typical case.",
            "register": "neutral",
            "importance": "core",
            "grammar_pattern": "an example of + noun; for example",
            "common_collocations": ["give an example", "clear example"],
            "examples": ["Can you give me an example?"],
            "caution_en": "Do not use 'example' as a verb."
          }
        ]
      }
    ]
  }
}`, string(input))
}

func ParseEnrichment(raw string, expected []store.Vocabulary) ([]EnrichedWord, string, error) {
	cleaned := CleanJSON(raw)
	var env EnrichmentEnvelope
	if err := json.Unmarshal([]byte(cleaned), &env); err != nil {
		return nil, cleaned, fmt.Errorf("invalid JSON: %w", err)
	}
	problems := []string{}
	if env.Protocol != ProtocolName {
		problems = append(problems, "invalid protocol")
	}
	if env.SchemaVersion != SchemaVersion {
		problems = append(problems, "invalid schema_version")
	}
	if env.MessageType != "vocabulary_enrichment_result" {
		problems = append(problems, "message_type must be vocabulary_enrichment_result")
	}
	expectedSet := map[string]struct{}{}
	for _, w := range expected {
		expectedSet[normalizeWord(w.PromptWord)] = struct{}{}
	}
	seen := map[string]struct{}{}
	for i, w := range env.Payload.Words {
		k := normalizeWord(w.InputWord)
		if _, ok := expectedSet[k]; !ok {
			problems = append(problems, fmt.Sprintf("unknown word %q", w.InputWord))
		}
		if _, ok := seen[k]; ok {
			problems = append(problems, fmt.Sprintf("duplicate word %q", w.InputWord))
		}
		seen[k] = struct{}{}
		if strings.TrimSpace(w.MeaningZH) == "" {
			problems = append(problems, fmt.Sprintf("word %q has no meaning_zh", w.InputWord))
		}
		if len(w.Senses) == 0 {
			problems = append(problems, fmt.Sprintf("word %q has no senses", w.InputWord))
		}
		for j := range w.Senses {
			s := &env.Payload.Words[i].Senses[j]
			if s.SenseOrder <= 0 {
				s.SenseOrder = j + 1
			}
			if strings.TrimSpace(s.DefinitionEN) == "" {
				problems = append(problems, fmt.Sprintf("word %q sense %d has no definition_en", w.InputWord, j+1))
			}
		}
	}
	for k := range expectedSet {
		if _, ok := seen[k]; !ok {
			problems = append(problems, fmt.Sprintf("word %q is missing", k))
		}
	}
	if len(problems) > 0 {
		return nil, cleaned, &ValidationError{Problems: problems}
	}
	return env.Payload.Words, cleaned, nil
}
