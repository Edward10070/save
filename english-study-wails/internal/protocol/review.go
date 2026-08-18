package protocol

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"english-study/internal/store"
)

type reviewQuestionEnvelope struct {
	Protocol      string               `json:"protocol"`
	SchemaVersion string               `json:"schema_version"`
	MessageType   string               `json:"message_type"`
	RequestID     string               `json:"request_id"`
	Payload       store.ReviewQuestion `json:"payload"`
}

type reviewEvaluationEnvelope struct {
	Protocol      string                 `json:"protocol"`
	SchemaVersion string                 `json:"schema_version"`
	MessageType   string                 `json:"message_type"`
	RequestID     string                 `json:"request_id"`
	Payload       store.ReviewEvaluation `json:"payload"`
}

func BuildReviewQuestionPrompt(requestCode, exerciseType string, words []store.Vocabulary) string {
	names := make([]string, 0, len(words))
	details := make([]string, 0, len(words))
	for _, w := range words {
		names = append(names, w.PromptWord)
		details = append(details, fmt.Sprintf("- %s: %s; example: %s", w.PromptWord, defaultValue(w.MeaningZH, w.LearningNoteZH), defaultValue(w.ExampleSentence, "none")))
	}
	kind := "translation"
	instruction := "Create one Chinese sentence for the learner to translate into natural English. The expected English answer must use every required word naturally."
	if strings.EqualFold(exerciseType, "sentence") {
		kind = "sentence"
		instruction = "Create one Chinese instruction asking the learner to write a natural English sentence in a clear scenario. The learner must use every required word naturally."
	}
	return fmt.Sprintf(`You are an English teacher creating one review exercise.

Request ID: %s
Exercise type: %s
Required vocabulary: %s
Vocabulary hints:
%s

Task:
- %s
- Keep the task around CEFR B1-B2.
- The task must have enough context to judge grammar, meaning, collocation, and naturalness.
- Provide one strong reference answer for grading, but do not explain it yet.
- Chinese is allowed only in instruction_zh and question_zh.
- required_words must exactly match the supplied vocabulary.

Return exactly one valid JSON object with no Markdown and no extra text:
{
  "protocol": "english-learning",
  "schema_version": "1.0",
  "message_type": "review_exercise_result",
  "request_id": %q,
  "payload": {
    "exercise_type": %q,
    "instruction_zh": "给学习者的简洁中文说明",
    "question_zh": "具体题目；造句题也要用中文说明情境和要求",
    "scenario_en": "Short English description of the intended situation",
    "required_words": %s,
    "reference_answer": "One natural model answer in English",
    "evaluation_points": ["meaning", "grammar", "collocation", "naturalness"]
  }
}`, requestCode, kind, strings.Join(names, ", "), strings.Join(details, "\n"), instruction, requestCode, kind, mustJSON(names))
}

func ParseReviewQuestion(raw string, exercise store.ReviewExercise) (store.ReviewQuestion, string, error) {
	cleaned := CleanJSON(raw)
	var env reviewQuestionEnvelope
	if err := json.Unmarshal([]byte(cleaned), &env); err != nil {
		return store.ReviewQuestion{}, cleaned, fmt.Errorf("invalid JSON: %w", err)
	}
	problems := []string{}
	if env.Protocol != ProtocolName {
		problems = append(problems, "protocol must be english-learning")
	}
	if env.SchemaVersion != SchemaVersion {
		problems = append(problems, "schema_version must be 1.0")
	}
	if env.MessageType != "review_exercise_result" {
		problems = append(problems, "message_type must be review_exercise_result")
	}
	if env.RequestID != exercise.RequestCode {
		problems = append(problems, fmt.Sprintf("request_id mismatch: expected %s, got %s", exercise.RequestCode, env.RequestID))
	}
	q := env.Payload
	if q.ExerciseType != exercise.ExerciseType {
		problems = append(problems, "exercise_type does not match the request")
	}
	if strings.TrimSpace(q.InstructionZH) == "" || strings.TrimSpace(q.QuestionZH) == "" {
		problems = append(problems, "instruction_zh and question_zh are required")
	}
	if strings.TrimSpace(q.ReferenceAnswer) == "" {
		problems = append(problems, "reference_answer is required")
	}
	if !sameSet(normalizeSet(exercise.Words), normalizeSet(q.RequiredWords)) {
		problems = append(problems, "required_words does not match the selected archived vocabulary")
	}
	if len(problems) > 0 {
		return store.ReviewQuestion{}, cleaned, &ValidationError{Problems: problems}
	}
	return q, cleaned, nil
}

func BuildReviewGradingPrompt(exercise store.ReviewExercise, answer string) (string, error) {
	answer = strings.TrimSpace(answer)
	if answer == "" {
		return "", errors.New("please write your answer first")
	}
	if strings.TrimSpace(exercise.Question.QuestionZH) == "" {
		return "", errors.New("the exercise question has not been imported")
	}
	return fmt.Sprintf(`You are the learner's strict but supportive English teacher.

Request ID: %s
Exercise type: %s
Required vocabulary: %s
Chinese instruction: %s
Question: %s
Intended scenario: %s
Reference answer: %s
Evaluation points: %s

Learner's answer:
%s

Grade the learner's answer from 0 to 100. Evaluate meaning, grammar, vocabulary coverage, collocation, register, and naturalness. Do not give a high score merely because the sentence is understandable. Explain mistakes in Chinese, while also giving concise English explanations that reinforce English thinking. For each required word, state whether it was used and whether the use was natural.

Return exactly one valid JSON object with no Markdown and no extra text:
{
  "protocol": "english-learning",
  "schema_version": "1.0",
  "message_type": "review_evaluation_result",
  "request_id": %q,
  "payload": {
    "score": 0,
    "level": "needs_work|pass|good|excellent",
    "verdict_zh": "总体评价",
    "corrected_answer": "纠正后的自然英文答案",
    "feedback_zh": "评分建议",
    "explanation_zh": "详细中文解释",
    "explanation_en": "Concise English explanation",
    "grammar_issues": ["具体语法问题"],
    "natural_expressions": ["更自然的表达"],
    "vocabulary_feedback": [
      {
        "word": "required word",
        "used": true,
        "natural": true,
        "feedback_zh": "该词使用评价",
        "better_usage": "A better phrase or sentence"
      }
    ]
  }
}`, exercise.RequestCode, exercise.ExerciseType, strings.Join(exercise.Words, ", "), exercise.Question.InstructionZH,
		exercise.Question.QuestionZH, exercise.Question.ScenarioEN, exercise.Question.ReferenceAnswer,
		strings.Join(exercise.Question.EvaluationPoints, ", "), answer, exercise.RequestCode), nil
}

func ParseReviewEvaluation(raw string, exercise store.ReviewExercise) (store.ReviewEvaluation, string, error) {
	cleaned := CleanJSON(raw)
	var env reviewEvaluationEnvelope
	if err := json.Unmarshal([]byte(cleaned), &env); err != nil {
		return store.ReviewEvaluation{}, cleaned, fmt.Errorf("invalid JSON: %w", err)
	}
	problems := []string{}
	if env.Protocol != ProtocolName {
		problems = append(problems, "protocol must be english-learning")
	}
	if env.SchemaVersion != SchemaVersion {
		problems = append(problems, "schema_version must be 1.0")
	}
	if env.MessageType != "review_evaluation_result" {
		problems = append(problems, "message_type must be review_evaluation_result")
	}
	if env.RequestID != exercise.RequestCode {
		problems = append(problems, fmt.Sprintf("request_id mismatch: expected %s, got %s", exercise.RequestCode, env.RequestID))
	}
	v := env.Payload
	if v.Score < 0 || v.Score > 100 {
		problems = append(problems, "score must be between 0 and 100")
	}
	if strings.TrimSpace(v.CorrectedAnswer) == "" {
		problems = append(problems, "corrected_answer is required")
	}
	if strings.TrimSpace(v.FeedbackZH) == "" {
		problems = append(problems, "feedback_zh is required")
	}
	seen := normalizeSet(nil)
	for _, item := range v.VocabularyFeedback {
		seen[normalizeWord(item.Word)] = struct{}{}
	}
	for _, word := range exercise.Words {
		if _, ok := seen[normalizeWord(word)]; !ok {
			problems = append(problems, fmt.Sprintf("vocabulary_feedback is missing %q", word))
		}
	}
	if len(problems) > 0 {
		return store.ReviewEvaluation{}, cleaned, &ValidationError{Problems: problems}
	}
	return v, cleaned, nil
}

func mustJSON(v any) string {
	b, _ := json.Marshal(v)
	return string(b)
}
