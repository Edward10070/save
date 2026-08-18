package main

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"mime"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"english-study/internal/importer"
	"english-study/internal/protocol"
	"english-study/internal/store"
	wailsruntime "github.com/wailsapp/wails/v2/pkg/runtime"
)

const appVersion = "0.4.1"

type App struct {
	ctx       context.Context
	mu        sync.RWMutex
	store     *store.Store
	dataDir   string
	initError string
}

type PromptRequest struct {
	Purpose            string  `json:"purpose"`
	WordIDs            []int64 `json:"word_ids"`
	ArticleType        string  `json:"article_type"`
	Topic              string  `json:"topic"`
	CEFRLevel          string  `json:"cefr_level"`
	TargetLength       int     `json:"target_length"`
	ManualTargetLength bool    `json:"manual_target_length"`
	Style              string  `json:"style"`
	MustUseAll         bool    `json:"must_use_all"`
}

type PromptResult struct {
	RequestCode           string   `json:"request_code"`
	Words                 []string `json:"words"`
	Prompt                string   `json:"prompt"`
	EffectiveTargetLength int      `json:"effective_target_length"`
	LengthMode            string   `json:"length_mode"`
}

type EnrichmentPromptResult struct {
	WordIDs []int64  `json:"word_ids"`
	Words   []string `json:"words"`
	Prompt  string   `json:"prompt"`
}

type ImportResult struct {
	Imported int      `json:"imported"`
	Words    []string `json:"words"`
}

func NewApp() *App { return &App{} }

func (a *App) Startup(ctx context.Context) {
	a.ctx = ctx
	a.dataDir = resolveDataDir()
	if err := os.MkdirAll(filepath.Join(a.dataDir, "audio"), 0o755); err != nil {
		a.initError = err.Error()
		return
	}
	if err := os.MkdirAll(filepath.Join(a.dataDir, "source"), 0o755); err != nil {
		a.initError = err.Error()
		return
	}
	db, err := store.Open(filepath.Join(a.dataDir, "study.db"))
	if err != nil {
		a.initError = err.Error()
		return
	}
	a.store = db
	count, err := db.VocabularyCount()
	if err != nil {
		a.initError = err.Error()
		return
	}
	if count == 0 {
		source := filepath.Join(a.dataDir, "source", "words.xlsx")
		if _, err = os.Stat(source); errors.Is(err, os.ErrNotExist) {
			if len(initialWords) > 0 {
				_ = os.WriteFile(source, initialWords, 0o644)
			}
		}
		if _, err = os.Stat(source); err == nil {
			if err = a.importVocabulary(source, true); err != nil {
				a.initError = "Initial vocabulary import failed: " + err.Error()
			}
		}
	} else if len(initialWords) > 0 {
		// Existing databases keep their articles, word IDs, progress, and learner
		// enrichments. Only fill missing bundled translations.
		neededZH, checkErr := db.VocabularyMeaningUpgradeNeeded()
		if checkErr != nil {
			a.initError = "Chinese meaning upgrade check failed: " + checkErr.Error()
		} else if neededZH {
			if err = a.fillBundledChineseMeanings(db); err != nil {
				a.initError = "Chinese meaning upgrade failed: " + err.Error()
			}
		}
		neededTH, checkErr := db.VocabularyTranslationUpgradeNeeded()
		if checkErr != nil {
			a.initError = "Thai translation upgrade check failed: " + checkErr.Error()
		} else if neededTH {
			if err = a.fillBundledThaiTranslations(db); err != nil {
				a.initError = "Thai translation upgrade failed: " + err.Error()
			}
		}
	}
}

func (a *App) fillBundledChineseMeanings(db *store.Store) error {
	tmp, err := os.CreateTemp("", "english-study-words-*.xlsx")
	if err != nil {
		return err
	}
	name := tmp.Name()
	defer os.Remove(name)
	if _, err = tmp.Write(initialWords); err != nil {
		tmp.Close()
		return err
	}
	if err = tmp.Close(); err != nil {
		return err
	}
	items, err := importer.LoadVocabulary(name)
	if err != nil {
		return err
	}
	_, err = db.FillVocabularyMeanings(items)
	return err
}

func (a *App) fillBundledThaiTranslations(db *store.Store) error {
	tmp, err := os.CreateTemp("", "english-study-words-*.xlsx")
	if err != nil {
		return err
	}
	name := tmp.Name()
	defer os.Remove(name)
	if _, err = tmp.Write(initialWords); err != nil {
		tmp.Close()
		return err
	}
	if err = tmp.Close(); err != nil {
		return err
	}
	items, err := importer.LoadVocabulary(name)
	if err != nil {
		return err
	}
	_, err = db.FillVocabularyTranslations(items)
	return err
}

func (a *App) Shutdown(context.Context) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.store != nil {
		_ = a.store.Close()
	}
}

func (a *App) requireStore() (*store.Store, error) {
	a.mu.RLock()
	defer a.mu.RUnlock()
	if a.store == nil {
		return nil, errors.New("database is not available: " + a.initError)
	}
	return a.store, nil
}

func (a *App) GetAppInfo() (store.AppInfo, error) {
	s, err := a.requireStore()
	if err != nil {
		return store.AppInfo{Version: appVersion, DataDir: a.dataDir, InitError: a.initError}, err
	}
	d, err := s.Dashboard()
	return store.AppInfo{Version: appVersion, DataDir: a.dataDir, Database: s.Path(), SourceFile: filepath.Join(a.dataDir, "source", "words.xlsx"), InitError: a.initError, Dashboard: d}, err
}
func (a *App) ListVocabulary(q store.VocabularyQuery) (store.VocabularyPage, error) {
	s, e := a.requireStore()
	if e != nil {
		return store.VocabularyPage{}, e
	}
	return s.ListVocabulary(q)
}
func (a *App) GetVocabulary(id int64) (store.Vocabulary, error) {
	s, e := a.requireStore()
	if e != nil {
		return store.Vocabulary{}, e
	}
	return s.GetVocabulary(id)
}
func (a *App) GetFilterOptions() (store.FilterOptions, error) {
	s, e := a.requireStore()
	if e != nil {
		return store.FilterOptions{}, e
	}
	return s.FilterOptions()
}
func (a *App) SelectWords(q store.VocabularyQuery, count int, random bool) ([]store.Vocabulary, error) {
	s, e := a.requireStore()
	if e != nil {
		return nil, e
	}
	return s.SelectVocabulary(q, count, random)
}

func (a *App) SetVocabularyArchived(id int64, archived bool) (store.Vocabulary, error) {
	s, err := a.requireStore()
	if err != nil {
		return store.Vocabulary{}, err
	}
	return s.SetVocabularyArchived(id, archived)
}

func (a *App) SetVocabularyBatchArchived(ids []int64, archived bool) (int, error) {
	s, err := a.requireStore()
	if err != nil {
		return 0, err
	}
	return s.SetVocabularyBatchArchived(ids, archived)
}

// SetVocabularyPageArchived archives or restores exactly the vocabulary rows represented
// by the current filtered page. Keeping the page query on the Go side avoids WebView
// array-binding issues and guarantees that the visible page and the archived page match.
func (a *App) SetVocabularyPageArchived(q store.VocabularyQuery, archived bool) (int, error) {
	s, err := a.requireStore()
	if err != nil {
		return 0, err
	}
	return s.SetVocabularyPageArchived(q, archived)
}

func (a *App) BuildArticlePrompt(r PromptRequest) (PromptResult, error) {
	s, e := a.requireStore()
	if e != nil {
		return PromptResult{}, e
	}
	if len(r.WordIDs) == 0 {
		return PromptResult{}, errors.New("select at least one word")
	}
	if len(r.WordIDs) > 200 {
		return PromptResult{}, errors.New("select at most 200 words")
	}
	words, e := s.GetVocabularyByIDs(r.WordIDs)
	if e != nil {
		return PromptResult{}, e
	}
	purpose := "study"
	prefix := "AR-"
	if strings.EqualFold(strings.TrimSpace(r.Purpose), "review") {
		purpose = "review"
		prefix = "RR-"
		for _, w := range words {
			if !w.Archived {
				return PromptResult{}, fmt.Errorf("review word %q is not in the learned vocabulary archive", w.PromptWord)
			}
		}
	}
	selected := make([]string, 0, len(words))
	for _, w := range words {
		selected = append(selected, w.PromptWord)
	}
	if len(selected) == 0 {
		return PromptResult{}, errors.New("select at least one word")
	}
	targetLength := r.TargetLength
	lengthMode := "manual"
	if !r.ManualTargetLength {
		targetLength = protocol.SuggestArticleLength(len(selected), r.ArticleType)
		lengthMode = "auto"
	} else if targetLength < 80 || targetLength > 2500 {
		return PromptResult{}, errors.New("manual target length must be between 80 and 2500 words")
	}

	code := prefix + time.Now().Format("20060102-150405") + "-" + randomHex(3)
	gr := store.GenerationRequest{RequestCode: code, SelectedWords: selected, Purpose: purpose, ArticleType: r.ArticleType, Topic: r.Topic, CEFRLevel: r.CEFRLevel, TargetLength: targetLength, Style: r.Style, MustUseAll: r.MustUseAll, Status: "created"}
	gr.PromptText = protocol.BuildArticlePrompt(gr)
	if _, e = s.CreateGenerationRequest(gr); e != nil {
		return PromptResult{}, e
	}
	return PromptResult{RequestCode: code, Words: selected, Prompt: gr.PromptText, EffectiveTargetLength: targetLength, LengthMode: lengthMode}, nil
}

// RepairJSON is used by the paste workflow to show the repaired response
// before import. ImportArticleJSON also calls the same repair path through the
// protocol package, so pasting is convenient but not required for correctness.
func (a *App) RepairJSON(raw string) (string, error) {
	if err := protocol.UTF8Valid(raw); err != nil {
		return "", err
	}
	return protocol.RepairJSON(raw)
}

func (a *App) ImportArticleJSON(raw string) (store.ArticleSummary, error) {
	if err := protocol.UTF8Valid(raw); err != nil {
		return store.ArticleSummary{}, err
	}
	clean := protocol.CleanJSON(raw)
	var requestID struct {
		RequestID string `json:"request_id"`
	}
	if err := jsonUnmarshal(clean, &requestID); err != nil {
		return store.ArticleSummary{}, fmt.Errorf("invalid JSON: %w", err)
	}
	if strings.TrimSpace(requestID.RequestID) == "" {
		return store.ArticleSummary{}, errors.New("request_id is missing")
	}
	s, e := a.requireStore()
	if e != nil {
		return store.ArticleSummary{}, e
	}
	req, e := s.GetGenerationRequest(requestID.RequestID)
	if e != nil {
		return store.ArticleSummary{}, fmt.Errorf("generation request not found: %w", e)
	}
	exists, e := s.ArticleExistsForRequest(req.ID)
	if e != nil {
		return store.ArticleSummary{}, e
	}
	if exists {
		return store.ArticleSummary{}, errors.New("this generation request has already been imported")
	}
	article, cleaned, e := protocol.ParseArticle(raw, req, s.FindVocabularyByPromptWord)
	if e != nil {
		return store.ArticleSummary{}, e
	}
	return s.CreateArticle(req, article, cleaned)
}

func (a *App) BuildVocabularyEnrichmentPrompt(ids []int64) (EnrichmentPromptResult, error) {
	s, e := a.requireStore()
	if e != nil {
		return EnrichmentPromptResult{}, e
	}
	if len(ids) > 30 {
		return EnrichmentPromptResult{}, errors.New("use at most 30 words per enrichment batch")
	}
	words, e := s.GetVocabularyByIDs(ids)
	if e != nil {
		return EnrichmentPromptResult{}, e
	}
	names := make([]string, 0, len(words))
	for _, w := range words {
		names = append(names, w.PromptWord)
	}
	return EnrichmentPromptResult{WordIDs: ids, Words: names, Prompt: protocol.BuildEnrichmentPrompt(words)}, nil
}

func (a *App) ImportVocabularyEnrichmentJSON(ids []int64, raw string) (ImportResult, error) {
	s, e := a.requireStore()
	if e != nil {
		return ImportResult{}, e
	}
	expected, e := s.GetVocabularyByIDs(ids)
	if e != nil {
		return ImportResult{}, e
	}
	items, _, e := protocol.ParseEnrichment(raw, expected)
	if e != nil {
		return ImportResult{}, e
	}
	result := ImportResult{}
	for _, item := range items {
		v, e := s.FindVocabularyByPromptWord(item.InputWord)
		if e != nil {
			return result, e
		}
		if e = s.ReplaceWordSenses(v.ID, item.MeaningZH, item.Senses, "generated"); e != nil {
			return result, e
		}
		result.Imported++
		result.Words = append(result.Words, v.PromptWord)
	}
	return result, nil
}

func (a *App) ListArticles(limit int, archived bool, purpose string) ([]store.ArticleSummary, error) {
	s, e := a.requireStore()
	if e != nil {
		return nil, e
	}
	return s.ListArticles(limit, archived, purpose)
}
func (a *App) GetArticle(id int64) (store.Article, error) {
	s, e := a.requireStore()
	if e != nil {
		return store.Article{}, e
	}
	article, e := s.GetArticle(id)
	if article.Audio != nil {
		article.Audio.URL = "/local-audio/" + article.Audio.StoragePath
	}
	return article, e
}

func (a *App) SetArticleArchived(id int64, archived bool) (store.ArticleSummary, error) {
	s, err := a.requireStore()
	if err != nil {
		return store.ArticleSummary{}, err
	}
	return s.SetArticleArchived(id, archived)
}

func (a *App) SetArticleStudied(id int64, studied bool) (store.ArticleSummary, error) {
	s, err := a.requireStore()
	if err != nil {
		return store.ArticleSummary{}, err
	}
	return s.SetArticleStudied(id, studied)
}

func (a *App) DeleteArticle(id int64) error {
	s, err := a.requireStore()
	if err != nil {
		return err
	}
	storagePath, err := s.DeleteArticle(id)
	if err != nil {
		return err
	}
	if storagePath == "" {
		return nil
	}
	err = os.Remove(filepath.Join(a.dataDir, "audio", storagePath))
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	return err
}

func (a *App) BuildReviewExercisePrompt(ids []int64, exerciseType string) (store.ReviewExercise, error) {
	s, err := a.requireStore()
	if err != nil {
		return store.ReviewExercise{}, err
	}
	if len(ids) == 0 {
		return store.ReviewExercise{}, errors.New("select at least one archived word")
	}
	if len(ids) > 5 {
		return store.ReviewExercise{}, errors.New("translation and sentence exercises support at most 5 words")
	}
	kind := strings.ToLower(strings.TrimSpace(exerciseType))
	if kind != "translation" && kind != "sentence" {
		return store.ReviewExercise{}, errors.New("exercise_type must be translation or sentence")
	}
	words, err := s.GetVocabularyByIDs(ids)
	if err != nil {
		return store.ReviewExercise{}, err
	}
	names := make([]string, 0, len(words))
	for _, w := range words {
		if !w.Archived {
			return store.ReviewExercise{}, fmt.Errorf("word %q is not archived as learned", w.PromptWord)
		}
		names = append(names, w.PromptWord)
	}
	code := "EX-" + time.Now().Format("20060102-150405") + "-" + randomHex(3)
	exercise := store.ReviewExercise{RequestCode: code, ExerciseType: kind, VocabularyIDs: ids, Words: names}
	exercise.CreationPrompt = protocol.BuildReviewQuestionPrompt(code, kind, words)
	return s.CreateReviewExercise(exercise)
}

func (a *App) ImportReviewQuestionJSON(requestCode, raw string) (store.ReviewExercise, error) {
	s, err := a.requireStore()
	if err != nil {
		return store.ReviewExercise{}, err
	}
	exercise, err := s.GetReviewExerciseByCode(requestCode)
	if err != nil {
		return store.ReviewExercise{}, err
	}
	question, cleaned, err := protocol.ParseReviewQuestion(raw, exercise)
	if err != nil {
		return store.ReviewExercise{}, err
	}
	return s.SaveReviewQuestion(requestCode, question, cleaned)
}

func (a *App) BuildReviewGradingPrompt(requestCode, answer string) (store.ReviewExercise, error) {
	s, err := a.requireStore()
	if err != nil {
		return store.ReviewExercise{}, err
	}
	exercise, err := s.GetReviewExerciseByCode(requestCode)
	if err != nil {
		return store.ReviewExercise{}, err
	}
	prompt, err := protocol.BuildReviewGradingPrompt(exercise, answer)
	if err != nil {
		return store.ReviewExercise{}, err
	}
	return s.SaveReviewAnswerAndPrompt(requestCode, strings.TrimSpace(answer), prompt)
}

func (a *App) ImportReviewEvaluationJSON(requestCode, raw string) (store.ReviewExercise, error) {
	s, err := a.requireStore()
	if err != nil {
		return store.ReviewExercise{}, err
	}
	exercise, err := s.GetReviewExerciseByCode(requestCode)
	if err != nil {
		return store.ReviewExercise{}, err
	}
	evaluation, cleaned, err := protocol.ParseReviewEvaluation(raw, exercise)
	if err != nil {
		return store.ReviewExercise{}, err
	}
	return s.SaveReviewEvaluation(requestCode, evaluation, cleaned)
}

func (a *App) ListReviewExercises(limit int) ([]store.ReviewExercise, error) {
	s, err := a.requireStore()
	if err != nil {
		return nil, err
	}
	return s.ListReviewExercises(limit)
}

func (a *App) DeleteReviewExercise(id int64) error {
	s, err := a.requireStore()
	if err != nil {
		return err
	}
	return s.DeleteReviewExercise(id)
}

func (a *App) ChooseAndAttachAudio(articleID int64) (store.AudioFile, error) {
	path, e := wailsruntime.OpenFileDialog(a.ctx, wailsruntime.OpenDialogOptions{Title: "选择文章语音", Filters: []wailsruntime.FileFilter{{DisplayName: "Audio", Pattern: "*.mp3;*.m4a;*.wav;*.ogg;*.aac"}}})
	if e != nil {
		return store.AudioFile{}, e
	}
	if path == "" {
		return store.AudioFile{}, errors.New("no file selected")
	}
	info, e := os.Stat(path)
	if e != nil {
		return store.AudioFile{}, e
	}
	ext := strings.ToLower(filepath.Ext(path))
	name := fmt.Sprintf("article_%d_%d%s", articleID, time.Now().Unix(), ext)
	rel := name
	dest := filepath.Join(a.dataDir, "audio", name)
	if e = copyFile(path, dest); e != nil {
		return store.AudioFile{}, e
	}
	mimeType := mime.TypeByExtension(ext)
	if mimeType == "" {
		mimeType = "audio/mpeg"
	}
	s, e := a.requireStore()
	if e != nil {
		return store.AudioFile{}, e
	}
	old, _ := s.GetAudio(articleID)
	audio, e := s.UpsertAudio(store.AudioFile{ArticleID: articleID, OriginalFilename: filepath.Base(path), StoragePath: rel, MIMEType: mimeType, FileSize: info.Size()})
	if e != nil {
		return store.AudioFile{}, e
	}
	if old.StoragePath != "" && old.StoragePath != rel {
		_ = os.Remove(filepath.Join(a.dataDir, "audio", old.StoragePath))
	}
	audio.URL = "/local-audio/" + rel
	return audio, nil
}

func (a *App) RemoveAudio(articleID int64) error {
	s, e := a.requireStore()
	if e != nil {
		return e
	}
	path, e := s.DeleteAudio(articleID)
	if e != nil {
		return e
	}
	e = os.Remove(filepath.Join(a.dataDir, "audio", path))
	if errors.Is(e, os.ErrNotExist) {
		return nil
	}
	return e
}

func (a *App) ImportVocabularyFile(replace bool) (int, error) {
	path, e := wailsruntime.OpenFileDialog(a.ctx, wailsruntime.OpenDialogOptions{Title: "选择词汇表", Filters: []wailsruntime.FileFilter{{DisplayName: "Vocabulary", Pattern: "*.xlsx;*.xlsm;*.csv"}}})
	if e != nil {
		return 0, e
	}
	if path == "" {
		return 0, errors.New("no file selected")
	}
	if replace {
		dest := filepath.Join(a.dataDir, "source", "words"+strings.ToLower(filepath.Ext(path)))
		if e = copyFile(path, dest); e != nil {
			return 0, e
		}
	}
	items, e := importer.LoadVocabulary(path)
	if e != nil {
		return 0, e
	}
	s, e := a.requireStore()
	if e != nil {
		return 0, e
	}
	if e = s.UpsertVocabulary(items, replace); e != nil {
		return 0, e
	}
	return len(items), nil
}
func (a *App) ReloadDefaultVocabulary() (int, error) {
	path := filepath.Join(a.dataDir, "source", "words.xlsx")
	if _, e := os.Stat(path); e != nil {
		return 0, e
	}
	items, e := importer.LoadVocabulary(path)
	if e != nil {
		return 0, e
	}
	s, e := a.requireStore()
	if e != nil {
		return 0, e
	}
	if e = s.UpsertVocabulary(items, true); e != nil {
		return 0, e
	}
	return len(items), nil
}
func (a *App) importVocabulary(path string, replace bool) error {
	items, e := importer.LoadVocabulary(path)
	if e != nil {
		return e
	}
	return a.store.UpsertVocabulary(items, replace)
}

func (a *App) AudioHandler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasPrefix(r.URL.Path, "/local-audio/") {
			http.NotFound(w, r)
			return
		}
		name := strings.TrimPrefix(r.URL.Path, "/local-audio/")
		name = filepath.Base(filepath.Clean(name))
		if name == "." || name == "" {
			http.NotFound(w, r)
			return
		}
		path := filepath.Join(a.dataDir, "audio", name)
		http.ServeFile(w, r, path)
	})
}

func randomHex(n int) string {
	b := make([]byte, n)
	if _, e := rand.Read(b); e != nil {
		return "000000"
	}
	return strings.ToUpper(hex.EncodeToString(b))
}
