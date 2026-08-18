package importer

import (
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"english-study/internal/store"
	"github.com/xuri/excelize/v2"
)

const defaultSheet = "All_5029"

func LoadVocabulary(path string) ([]store.Vocabulary, error) {
	ext := strings.ToLower(filepath.Ext(path))
	switch ext {
	case ".xlsx", ".xlsm":
		return loadXLSX(path)
	case ".csv":
		return loadCSV(path)
	default:
		return nil, fmt.Errorf("unsupported vocabulary file: %s", ext)
	}
}

func loadXLSX(path string) ([]store.Vocabulary, error) {
	f, err := excelize.OpenFile(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	sheet := defaultSheet
	if idx, err := f.GetSheetIndex(sheet); err != nil || idx < 0 {
		names := f.GetSheetList()
		if len(names) == 0 {
			return nil, errors.New("workbook contains no sheets")
		}
		sheet = names[0]
	}
	rows, err := f.Rows(sheet)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	if !rows.Next() {
		return nil, errors.New("empty vocabulary sheet")
	}
	headers, err := rows.Columns()
	if err != nil {
		return nil, err
	}
	index := headerIndex(headers)
	var result []store.Vocabulary
	rowNo := 1
	for rows.Next() {
		rowNo++
		cols, err := rows.Columns()
		if err != nil {
			return nil, err
		}
		v, ok, err := rowToVocabulary(cols, index)
		if err != nil {
			return nil, fmt.Errorf("row %d: %w", rowNo, err)
		}
		if ok {
			result = append(result, v)
		}
	}
	if err = rows.Error(); err != nil {
		return nil, err
	}
	return result, nil
}

func loadCSV(path string) ([]store.Vocabulary, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	r := csv.NewReader(f)
	r.FieldsPerRecord = -1
	headers, err := r.Read()
	if err != nil {
		return nil, err
	}
	index := headerIndex(headers)
	var out []store.Vocabulary
	rowNo := 1
	for {
		rowNo++
		cols, err := r.Read()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("row %d: %w", rowNo, err)
		}
		v, ok, err := rowToVocabulary(cols, index)
		if err != nil {
			return nil, fmt.Errorf("row %d: %w", rowNo, err)
		}
		if ok {
			out = append(out, v)
		}
	}
	return out, nil
}

func headerIndex(headers []string) map[string]int {
	m := make(map[string]int, len(headers))
	for i, h := range headers {
		m[strings.TrimSpace(strings.ToLower(h))] = i
	}
	return m
}
func get(cols []string, index map[string]int, key string) string {
	i, ok := index[key]
	if !ok || i < 0 || i >= len(cols) {
		return ""
	}
	return strings.TrimSpace(cols[i])
}

func getAny(cols []string, index map[string]int, keys ...string) string {
	for _, key := range keys {
		if value := get(cols, index, strings.ToLower(strings.TrimSpace(key))); value != "" {
			return value
		}
	}
	return ""
}

func rowToVocabulary(cols []string, index map[string]int) (store.Vocabulary, bool, error) {
	word := get(cols, index, "word")
	if word == "" {
		return store.Vocabulary{}, false, nil
	}
	orderText := get(cols, index, "learning_order")
	order, err := strconv.Atoi(strings.TrimSuffix(orderText, ".0"))
	if err != nil {
		return store.Vocabulary{}, false, fmt.Errorf("invalid learning_order %q", orderText)
	}
	lemma := get(cols, index, "lemma_key")
	if lemma == "" {
		lemma = firstPromptWord(word)
	}
	learningNoteZH := get(cols, index, "learning_note_zh")
	meaningZH := getAny(cols, index, "meaning_zh", "meaning_hint_zh", "chinese_meaning", "chinese_definition", "中文意思", "中文释义")
	meaningTH := getAny(cols, index, "meaning_th", "thai_meaning", "thai_definition", "泰语意思", "泰文意思")
	if meaningZH == "" {
		// Custom/legacy source files may not have a dedicated dictionary-translation column.
		// Keep the learning note as a visible memory cue until a meaning is supplied.
		meaningZH = learningNoteZH
	}
	return store.Vocabulary{LearningOrder: order, Word: word, PromptWord: firstPromptWord(lemma), LemmaKey: lemma, MeaningZH: meaningZH, MeaningTH: meaningTH,
		OxfordLevel: get(cols, index, "oxford_level"), FrequencyRank: get(cols, index, "frequency_rank"),
		FrequencyBand: get(cols, index, "frequency_band"), PartOfSpeech: get(cols, index, "pos_simple"),
		UsageSceneMajor: get(cols, index, "usage_scene_major"), UsageSceneSub: get(cols, index, "usage_scene_sub"),
		LearningFocus: get(cols, index, "learning_focus"), StudyBatch: get(cols, index, "study_batch"),
		Phrase: get(cols, index, "phrase_v1"), ExampleSentence: get(cols, index, "example_sentence_v1"),
		ExampleQuality: get(cols, index, "example_quality"), LearningNoteZH: learningNoteZH,
		ListeningNoteZH: get(cols, index, "listening_note_zh"), StudyAction: get(cols, index, "study_action"),
		OriginalSceneAuto: get(cols, index, "original_scene_auto"), Priority: get(cols, index, "priority"),
		SourceType: get(cols, index, "source_type"), ManualScene: get(cols, index, "manual_scene"),
		LearningStatus: defaultText(get(cols, index, "learning_status"), "new"), EnrichmentStatus: "pending"}, true, nil
}

func firstPromptWord(v string) string {
	v = strings.TrimSpace(v)
	for _, sep := range []string{",", "/", ";"} {
		if i := strings.Index(v, sep); i > 0 {
			v = v[:i]
			break
		}
	}
	return strings.Trim(strings.TrimSpace(v), "'\"")
}
func defaultText(v, f string) string {
	if strings.TrimSpace(v) == "" {
		return f
	}
	return v
}
