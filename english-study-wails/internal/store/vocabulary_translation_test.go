package store

import (
	"path/filepath"
	"testing"
)

func TestVocabularyThaiTranslationRoundTrip(t *testing.T) {
	s, err := Open(filepath.Join(t.TempDir(), "study.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if err := s.UpsertVocabulary([]Vocabulary{{
		LearningOrder: 1,
		Word:          "hello",
		PromptWord:    "hello",
		LemmaKey:      "hello",
		MeaningZH:     "你好",
		MeaningTH:     "สวัสดี",
	}}, true); err != nil {
		t.Fatal(err)
	}
	page, err := s.ListVocabulary(VocabularyQuery{Limit: 10})
	if err != nil {
		t.Fatal(err)
	}
	if len(page.Items) != 1 || page.Items[0].MeaningTH != "สวัสดี" {
		t.Fatalf("unexpected Thai translation: %#v", page.Items)
	}
	if _, err := s.GetVocabulary(page.Items[0].ID); err != nil {
		t.Fatal(err)
	}
}
