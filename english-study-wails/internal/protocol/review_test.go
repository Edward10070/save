package protocol

import (
	"strings"
	"testing"

	"english-study/internal/store"
)

func TestReviewQuestionAndEvaluationProtocol(t *testing.T) {
	exercise := store.ReviewExercise{
		RequestCode:  "EX-1",
		ExerciseType: "translation",
		Words:        []string{"abandon"},
	}
	questionJSON := `{
		"protocol":"english-learning",
		"schema_version":"1.0",
		"message_type":"review_exercise_result",
		"request_id":"EX-1",
		"payload":{
			"exercise_type":"translation",
			"instruction_zh":"翻译成英文",
			"question_zh":"他们最终放弃了这个计划。",
			"scenario_en":"A team stops a plan.",
			"required_words":["abandon"],
			"reference_answer":"They eventually abandoned the plan.",
			"evaluation_points":["meaning","grammar"]
		}
	}`
	question, _, err := ParseReviewQuestion(questionJSON, exercise)
	if err != nil {
		t.Fatal(err)
	}
	exercise.Question = question
	prompt, err := BuildReviewGradingPrompt(exercise, "They abandon the plan finally.")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(prompt, "They abandon the plan finally.") {
		t.Fatal("grading prompt does not contain learner answer")
	}
	evaluationJSON := `{
		"protocol":"english-learning",
		"schema_version":"1.0",
		"message_type":"review_evaluation_result",
		"request_id":"EX-1",
		"payload":{
			"score":72,
			"level":"pass",
			"verdict_zh":"意思清楚，但时态和语序需要改进。",
			"corrected_answer":"They finally abandoned the plan.",
			"feedback_zh":"使用过去时。",
			"explanation_zh":"事件已经发生，应使用 abandoned。",
			"explanation_en":"Use the past tense for a completed event.",
			"grammar_issues":["verb tense"],
			"natural_expressions":["finally abandoned"],
			"vocabulary_feedback":[{"word":"abandon","used":true,"natural":false,"feedback_zh":"词义正确但形式错误","better_usage":"abandoned the plan"}]
		}
	}`
	evaluation, _, err := ParseReviewEvaluation(evaluationJSON, exercise)
	if err != nil {
		t.Fatal(err)
	}
	if evaluation.Score != 72 {
		t.Fatalf("unexpected score: %d", evaluation.Score)
	}
}

func TestReviewQuestionRejectsWrongWords(t *testing.T) {
	exercise := store.ReviewExercise{RequestCode: "EX-2", ExerciseType: "sentence", Words: []string{"bridge"}}
	raw := `{"protocol":"english-learning","schema_version":"1.0","message_type":"review_exercise_result","request_id":"EX-2","payload":{"exercise_type":"sentence","instruction_zh":"造句","question_zh":"造句","required_words":["road"],"reference_answer":"This bridge is old."}}`
	if _, _, err := ParseReviewQuestion(raw, exercise); err == nil {
		t.Fatal("expected word mismatch error")
	}
}
