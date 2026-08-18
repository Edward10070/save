package protocol

import (
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"
	"unicode/utf8"

	"english-study/internal/store"
)

const ProtocolName = "english-learning"
const SchemaVersion = "1.0"

type ArticleEnvelope struct {
	Protocol      string         `json:"protocol"`
	SchemaVersion string         `json:"schema_version"`
	MessageType   string         `json:"message_type"`
	RequestID     string         `json:"request_id"`
	Payload       ArticlePayload `json:"payload"`
}

type ArticlePayload struct {
	SelectedWords          []string                      `json:"selected_words"`
	Article                ArticleData                   `json:"article"`
	UsedWords              []ArticleWordData             `json:"used_words"`
	UnusedWords            []ArticleWordData             `json:"unused_words"`
	GeneralNotes           []string                      `json:"general_notes"`
	ComprehensionQuestions []store.ComprehensionQuestion `json:"comprehension_questions"`
}

type ArticleData struct {
	Title       string `json:"title"`
	ArticleType string `json:"article_type"`
	Topic       string `json:"topic"`
	CEFRLevel   string `json:"cefr_level"`
	WordCount   int    `json:"word_count"`
	Text        string `json:"text"`
	SummaryEN   string `json:"summary_en"`
}

type ArticleWordData struct {
	InputWord           string             `json:"input_word"`
	Used                bool               `json:"used"`
	SurfaceForms        []string           `json:"surface_forms"`
	Occurrences         []store.Occurrence `json:"occurrences"`
	CommonMeanings      []store.Meaning    `json:"common_meanings"`
	CommonPatterns      []string           `json:"common_patterns"`
	Cautions            []string           `json:"cautions"`
	IsKey               bool               `json:"is_key"`
	Reason              string             `json:"reason"`
	UnusedReasonEN      string             `json:"unused_reason_en"`
	SuggestedSentence   string             `json:"suggested_sentence"`
	SuggestedSentenceEN string             `json:"suggested_sentence_en"`
}

type ValidationError struct{ Problems []string }

func (e *ValidationError) Error() string {
	return "import validation failed:\n- " + strings.Join(e.Problems, "\n- ")
}

func ParseArticle(raw string, request store.GenerationRequest, lookup func(string) (store.Vocabulary, error)) (store.Article, string, error) {
	cleaned := CleanJSON(raw)
	var env ArticleEnvelope
	if err := json.Unmarshal([]byte(cleaned), &env); err != nil {
		return store.Article{}, cleaned, fmt.Errorf("invalid JSON: %w", err)
	}
	problems := make([]string, 0)
	if env.Protocol != ProtocolName {
		problems = append(problems, fmt.Sprintf("protocol must be %q", ProtocolName))
	}
	if env.SchemaVersion != SchemaVersion {
		problems = append(problems, fmt.Sprintf("schema_version must be %q", SchemaVersion))
	}
	if env.MessageType != "article_result" {
		problems = append(problems, "message_type must be article_result")
	}
	if env.RequestID != request.RequestCode {
		problems = append(problems, fmt.Sprintf("request_id mismatch: expected %s, got %s", request.RequestCode, env.RequestID))
	}
	if strings.TrimSpace(env.Payload.Article.Title) == "" {
		problems = append(problems, "article.title is required")
	}
	if strings.TrimSpace(env.Payload.Article.Text) == "" {
		problems = append(problems, "article.text is required")
	}

	expected := normalizeSet(request.SelectedWords)
	selected := normalizeSet(env.Payload.SelectedWords)
	if !sameSet(expected, selected) {
		problems = append(problems, "payload.selected_words does not match the original request")
	}
	seen := map[string]string{}
	used := make([]store.ArticleWord, 0, len(env.Payload.UsedWords))
	unused := make([]store.ArticleWord, 0, len(env.Payload.UnusedWords))
	convert := func(items []ArticleWordData, shouldUse bool) {
		for _, item := range items {
			key := normalizeWord(item.InputWord)
			if key == "" {
				problems = append(problems, "a word item has an empty input_word")
				continue
			}
			if group, ok := seen[key]; ok {
				problems = append(problems, fmt.Sprintf("word %q appears more than once (%s and another group)", item.InputWord, group))
				continue
			}
			seen[key] = map[bool]string{true: "used_words", false: "unused_words"}[shouldUse]
			if _, ok := expected[key]; !ok {
				problems = append(problems, fmt.Sprintf("unknown selected word %q", item.InputWord))
				continue
			}
			v, err := lookup(item.InputWord)
			if err != nil {
				problems = append(problems, fmt.Sprintf("word %q cannot be matched in vocabulary", item.InputWord))
				continue
			}
			if shouldUse && len(item.Occurrences) == 0 {
				problems = append(problems, fmt.Sprintf("used word %q has no occurrences", item.InputWord))
			}
			for _, occ := range item.Occurrences {
				if occ.Sentence != "" && !strings.Contains(env.Payload.Article.Text, occ.Sentence) {
					problems = append(problems, fmt.Sprintf("occurrence sentence for %q is not found in article text", item.InputWord))
					break
				}
			}
			reason := item.UnusedReasonEN
			if reason == "" {
				reason = item.Reason
			}
			suggested := item.SuggestedSentenceEN
			if suggested == "" {
				suggested = item.SuggestedSentence
			}
			w := store.ArticleWord{VocabularyID: v.ID, InputWord: v.PromptWord, Used: shouldUse, SurfaceForms: item.SurfaceForms, OccurrenceCount: len(item.Occurrences), Occurrences: item.Occurrences, CommonMeanings: item.CommonMeanings, CommonPatterns: item.CommonPatterns, Cautions: item.Cautions, IsKey: item.IsKey, UnusedReasonEN: reason, SuggestedSentenceEN: suggested}
			if shouldUse {
				used = append(used, w)
			} else {
				unused = append(unused, w)
			}
		}
	}
	convert(env.Payload.UsedWords, true)
	convert(env.Payload.UnusedWords, false)
	for key := range expected {
		if _, ok := seen[key]; !ok {
			problems = append(problems, fmt.Sprintf("selected word %q is missing from both used_words and unused_words", key))
		}
	}
	if len(problems) > 0 {
		return store.Article{}, cleaned, &ValidationError{Problems: problems}
	}
	wordCount := env.Payload.Article.WordCount
	if wordCount <= 0 {
		wordCount = len(strings.Fields(env.Payload.Article.Text))
	}
	return store.Article{ArticleSummary: store.ArticleSummary{Title: env.Payload.Article.Title, ArticleType: env.Payload.Article.ArticleType, Topic: env.Payload.Article.Topic, CEFRLevel: env.Payload.Article.CEFRLevel, WordCount: wordCount}, Content: env.Payload.Article.Text, SummaryEN: env.Payload.Article.SummaryEN, GeneralNotes: env.Payload.GeneralNotes, ComprehensionQuestions: env.Payload.ComprehensionQuestions, UsedWords: used, UnusedWords: unused}, cleaned, nil
}

func normalizeWord(v string) string { return strings.ToLower(strings.TrimSpace(v)) }
func normalizeSet(words []string) map[string]struct{} {
	m := map[string]struct{}{}
	for _, w := range words {
		if k := normalizeWord(w); k != "" {
			m[k] = struct{}{}
		}
	}
	return m
}
func sameSet(a, b map[string]struct{}) bool {
	if len(a) != len(b) {
		return false
	}
	for k := range a {
		if _, ok := b[k]; !ok {
			return false
		}
	}
	return true
}

// SuggestArticleLength returns a practical article length for the selected
// vocabulary count. Article type slightly adjusts the result, while keeping
// the rule predictable and easy to explain in the UI.
func SuggestArticleLength(wordCount int, articleType string) int {
	if wordCount < 1 {
		wordCount = 1
	}

	length := 80 + wordCount*10
	kind := strings.ToLower(strings.TrimSpace(articleType))
	switch {
	case strings.Contains(kind, "dialogue"),
		strings.Contains(kind, "conversation"),
		strings.Contains(kind, "interview"),
		strings.Contains(kind, "chat"),
		strings.Contains(kind, "对话"),
		strings.Contains(kind, "会话"),
		strings.Contains(kind, "聊天"),
		strings.Contains(kind, "访谈"):
		length = length * 85 / 100
	case strings.Contains(kind, "news"),
		strings.Contains(kind, "report"),
		strings.Contains(kind, "essay"),
		strings.Contains(kind, "explanation"),
		strings.Contains(kind, "article"),
		strings.Contains(kind, "新闻"),
		strings.Contains(kind, "报告"),
		strings.Contains(kind, "说明"),
		strings.Contains(kind, "议论文"):
		length = length * 112 / 100
	}

	if length < 100 {
		length = 100
	}
	if length > 1200 {
		length = 1200
	}
	return ((length + 5) / 10) * 10
}

func BuildArticlePrompt(r store.GenerationRequest) string {
	words := strings.Join(r.SelectedWords, ", ")
	mustUse := "Use each word naturally when possible. Put unsuitable words in unused_words instead of forcing them."
	if r.MustUseAll {
		mustUse = "Try to use every selected word, but never damage grammar or naturalness. If a word truly cannot fit, place it in unused_words."
	}
	purposeText := "This is a first-study article for learning new vocabulary."
	if strings.EqualFold(r.Purpose, "review") {
		purposeText = "This is a review article using vocabulary the learner has already studied. Recycle the words in natural contexts and vary their common meanings where appropriate."
	}
	return fmt.Sprintf(`You are creating structured English-learning material.

Request ID: %s
Learning purpose: %s
Selected vocabulary: %s

Article requirements:
- Article type: %s
- Topic: %s
- Target CEFR level: %s
- Suggested target length: about %d words
- Naturalness, complete vocabulary coverage, and readability are more important than matching the exact word count. A reasonable variation of about 15%% is acceptable.
- Style: %s
- %s
- Use English for definitions, usage explanations, grammar notes, cautions, examples, questions, and answers.
- Chinese must not appear in the result.
- Inflected forms are allowed when grammatically necessary.
- Explain the exact contextual meaning of each used word.
- Also provide the major modern common meanings, common patterns, cautions, and register differences.
- Every selected word must appear exactly once in either used_words or unused_words.
- Generate 3-5 comprehension questions with answers.

Output rules:
- Return a Markdown document containing exactly one valid JSON object wrapped in a fenced JSON code block.
- Do not add any prose before or after that JSON code block.
- Preserve request_id exactly.
- Follow this structure exactly:

%s`, r.RequestCode, purposeText, words, defaultValue(r.ArticleType, "short story"), defaultValue(r.Topic, "daily life"), defaultValue(r.CEFRLevel, "B1"), positive(r.TargetLength, 180), defaultValue(r.Style, "natural and engaging"), mustUse, articleSchemaExample(r.RequestCode, r.SelectedWords))
}

func articleSchemaExample(requestID string, words []string) string {
	exampleWords := words
	if len(exampleWords) > 2 {
		exampleWords = exampleWords[:2]
	}
	b, _ := json.MarshalIndent(map[string]any{"protocol": ProtocolName, "schema_version": SchemaVersion, "message_type": "article_result", "request_id": requestID, "payload": map[string]any{"selected_words": words, "article": map[string]any{"title": "", "article_type": "", "topic": "", "cefr_level": "B1", "word_count": 0, "text": "", "summary_en": ""}, "used_words": []any{map[string]any{"input_word": first(exampleWords), "used": true, "surface_forms": []string{}, "occurrences": []any{map[string]any{"sentence": "", "meaning_in_context": "", "usage_explanation": "", "grammar": "", "why_it_is_natural": ""}}, "common_meanings": []any{map[string]any{"definition": "", "importance": "core"}}, "common_patterns": []string{}, "cautions": []string{}, "is_key": true}}, "unused_words": []any{map[string]any{"input_word": "", "used": false, "reason": "", "common_meanings": []any{map[string]any{"definition": "", "importance": "useful"}}, "common_patterns": []string{}, "suggested_sentence": "", "cautions": []string{}}}, "general_notes": []string{}, "comprehension_questions": []any{map[string]any{"question": "", "answer": ""}}}}, "", "  ")
	return string(b)
}

func positive(v, f int) int {
	if v <= 0 {
		return f
	}
	return v
}
func defaultValue(v, f string) string {
	if strings.TrimSpace(v) == "" {
		return f
	}
	return v
}
func first(v []string) string {
	if len(v) > 0 {
		return v[0]
	}
	return "selected_word"
}

func SortWords(words []string) []string {
	out := append([]string{}, words...)
	sort.Strings(out)
	return out
}
func UTF8Valid(raw string) error {
	if !utf8.ValidString(raw) {
		return errors.New("input is not valid UTF-8")
	}
	return nil
}
