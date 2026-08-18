package store

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	_ "modernc.org/sqlite"
)

type Store struct {
	db   *sql.DB
	path string
}

func Open(path string) (*Store, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, err
	}
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	for _, pragma := range []string{
		"PRAGMA journal_mode=WAL",
		"PRAGMA foreign_keys=ON",
		"PRAGMA busy_timeout=5000",
		"PRAGMA synchronous=NORMAL",
	} {
		if _, err = db.Exec(pragma); err != nil {
			db.Close()
			return nil, fmt.Errorf("%s: %w", pragma, err)
		}
	}
	s := &Store{db: db, path: path}
	if err = s.Migrate(); err != nil {
		db.Close()
		return nil, err
	}
	return s, nil
}

func (s *Store) Close() error {
	if s == nil || s.db == nil {
		return nil
	}
	return s.db.Close()
}

func (s *Store) Path() string { return s.path }

func (s *Store) Checkpoint() error {
	_, err := s.db.Exec("PRAGMA wal_checkpoint(FULL)")
	return err
}

func (s *Store) Migrate() error {
	statements := []string{
		`CREATE TABLE IF NOT EXISTS vocabulary (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			learning_order INTEGER NOT NULL UNIQUE,
			word TEXT NOT NULL,
			prompt_word TEXT NOT NULL,
			lemma_key TEXT NOT NULL,
			meaning_zh TEXT NOT NULL DEFAULT '',
			meaning_th TEXT NOT NULL DEFAULT '',
			oxford_level TEXT NOT NULL DEFAULT '',
			frequency_rank TEXT NOT NULL DEFAULT '',
			frequency_band TEXT NOT NULL DEFAULT '',
			part_of_speech TEXT NOT NULL DEFAULT '',
			usage_scene_major TEXT NOT NULL DEFAULT '',
			usage_scene_sub TEXT NOT NULL DEFAULT '',
			learning_focus TEXT NOT NULL DEFAULT '',
			study_batch TEXT NOT NULL DEFAULT '',
			phrase TEXT NOT NULL DEFAULT '',
			example_sentence TEXT NOT NULL DEFAULT '',
			example_quality TEXT NOT NULL DEFAULT '',
			learning_note_zh TEXT NOT NULL DEFAULT '',
			listening_note_zh TEXT NOT NULL DEFAULT '',
			study_action TEXT NOT NULL DEFAULT '',
			original_scene_auto TEXT NOT NULL DEFAULT '',
			priority TEXT NOT NULL DEFAULT '',
			source_type TEXT NOT NULL DEFAULT '',
			manual_scene TEXT NOT NULL DEFAULT '',
			learning_status TEXT NOT NULL DEFAULT 'new',
			enrichment_status TEXT NOT NULL DEFAULT 'pending',
			created_at TEXT NOT NULL,
			updated_at TEXT NOT NULL
		)`,
		`CREATE INDEX IF NOT EXISTS idx_vocab_word ON vocabulary(word)`,
		`CREATE INDEX IF NOT EXISTS idx_vocab_filters ON vocabulary(usage_scene_major, oxford_level, priority, learning_status)`,
		`CREATE TABLE IF NOT EXISTS vocabulary_archives (
			vocabulary_id INTEGER PRIMARY KEY REFERENCES vocabulary(id) ON DELETE CASCADE,
			archived_at TEXT NOT NULL
		)`,
		`CREATE INDEX IF NOT EXISTS idx_vocab_archive_time ON vocabulary_archives(archived_at)`,
		`CREATE TABLE IF NOT EXISTS word_senses (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			vocabulary_id INTEGER NOT NULL REFERENCES vocabulary(id) ON DELETE CASCADE,
			sense_order INTEGER NOT NULL,
			part_of_speech TEXT NOT NULL DEFAULT '',
			definition_en TEXT NOT NULL,
			usage_context_en TEXT NOT NULL DEFAULT '',
			register_name TEXT NOT NULL DEFAULT '',
			importance TEXT NOT NULL DEFAULT 'useful',
			grammar_pattern TEXT NOT NULL DEFAULT '',
			common_collocations_json TEXT NOT NULL DEFAULT '[]',
			examples_json TEXT NOT NULL DEFAULT '[]',
			caution_en TEXT NOT NULL DEFAULT '',
			UNIQUE(vocabulary_id, sense_order)
		)`,
		`CREATE TABLE IF NOT EXISTS generation_requests (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			request_code TEXT NOT NULL UNIQUE,
			selected_words_json TEXT NOT NULL,
			purpose TEXT NOT NULL DEFAULT 'study',
			article_type TEXT NOT NULL DEFAULT '',
			topic TEXT NOT NULL DEFAULT '',
			cefr_level TEXT NOT NULL DEFAULT '',
			target_length INTEGER NOT NULL DEFAULT 0,
			style TEXT NOT NULL DEFAULT '',
			must_use_all INTEGER NOT NULL DEFAULT 0,
			prompt_text TEXT NOT NULL,
			status TEXT NOT NULL DEFAULT 'created',
			created_at TEXT NOT NULL
		)`,
		`CREATE TABLE IF NOT EXISTS articles (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			generation_request_id INTEGER NOT NULL REFERENCES generation_requests(id),
			purpose TEXT NOT NULL DEFAULT 'study',
			title TEXT NOT NULL,
			article_type TEXT NOT NULL DEFAULT '',
			topic TEXT NOT NULL DEFAULT '',
			cefr_level TEXT NOT NULL DEFAULT '',
			word_count INTEGER NOT NULL DEFAULT 0,
			content TEXT NOT NULL,
			summary_en TEXT NOT NULL DEFAULT '',
			general_notes_json TEXT NOT NULL DEFAULT '[]',
			comprehension_questions_json TEXT NOT NULL DEFAULT '[]',
			raw_response_json TEXT NOT NULL,
			archived_at TEXT NOT NULL DEFAULT '',
			studied_at TEXT NOT NULL DEFAULT '',
			created_at TEXT NOT NULL
		)`,
		`CREATE TABLE IF NOT EXISTS article_words (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			article_id INTEGER NOT NULL REFERENCES articles(id) ON DELETE CASCADE,
			vocabulary_id INTEGER NOT NULL REFERENCES vocabulary(id),
			input_word TEXT NOT NULL,
			used INTEGER NOT NULL,
			surface_forms_json TEXT NOT NULL DEFAULT '[]',
			occurrence_count INTEGER NOT NULL DEFAULT 0,
			occurrences_json TEXT NOT NULL DEFAULT '[]',
			common_meanings_json TEXT NOT NULL DEFAULT '[]',
			common_patterns_json TEXT NOT NULL DEFAULT '[]',
			cautions_json TEXT NOT NULL DEFAULT '[]',
			is_key INTEGER NOT NULL DEFAULT 0,
			unused_reason_en TEXT NOT NULL DEFAULT '',
			suggested_sentence_en TEXT NOT NULL DEFAULT '',
			UNIQUE(article_id, input_word)
		)`,
		`CREATE TABLE IF NOT EXISTS audio_files (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			article_id INTEGER NOT NULL UNIQUE REFERENCES articles(id) ON DELETE CASCADE,
			original_filename TEXT NOT NULL,
			storage_path TEXT NOT NULL,
			mime_type TEXT NOT NULL DEFAULT '',
			file_size INTEGER NOT NULL DEFAULT 0,
			duration_seconds INTEGER NOT NULL DEFAULT 0,
			created_at TEXT NOT NULL
		)`,
		`CREATE TABLE IF NOT EXISTS review_exercises (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			request_code TEXT NOT NULL UNIQUE,
			exercise_type TEXT NOT NULL,
			vocabulary_ids_json TEXT NOT NULL DEFAULT '[]',
			words_json TEXT NOT NULL DEFAULT '[]',
			creation_prompt TEXT NOT NULL,
			question_json TEXT NOT NULL DEFAULT '{}',
			raw_question_json TEXT NOT NULL DEFAULT '',
			user_answer TEXT NOT NULL DEFAULT '',
			grading_prompt TEXT NOT NULL DEFAULT '',
			evaluation_json TEXT NOT NULL DEFAULT '{}',
			raw_evaluation_json TEXT NOT NULL DEFAULT '',
			status TEXT NOT NULL DEFAULT 'created',
			created_at TEXT NOT NULL,
			updated_at TEXT NOT NULL
		)`,
		`CREATE INDEX IF NOT EXISTS idx_review_exercises_created ON review_exercises(id DESC)`,
		`CREATE TABLE IF NOT EXISTS settings (
			key TEXT PRIMARY KEY,
			value TEXT NOT NULL
		)`,
	}
	for _, stmt := range statements {
		if _, err := s.db.Exec(stmt); err != nil {
			return fmt.Errorf("migration failed: %w", err)
		}
	}
	for _, c := range []struct {
		table      string
		column     string
		definition string
	}{
		{"vocabulary", "meaning_zh", "TEXT NOT NULL DEFAULT ''"},
		{"vocabulary", "meaning_th", "TEXT NOT NULL DEFAULT ''"},
		{"articles", "archived_at", "TEXT NOT NULL DEFAULT ''"},
		{"articles", "studied_at", "TEXT NOT NULL DEFAULT ''"},
		{"generation_requests", "purpose", "TEXT NOT NULL DEFAULT 'study'"},
		{"articles", "purpose", "TEXT NOT NULL DEFAULT 'study'"},
	} {
		if err := s.ensureColumn(c.table, c.column, c.definition); err != nil {
			return err
		}
	}
	if _, err := s.db.Exec("CREATE INDEX IF NOT EXISTS idx_articles_purpose_archive ON articles(purpose, archived_at, id DESC)"); err != nil {
		return err
	}
	return nil
}

func (s *Store) ensureColumn(table, column, definition string) error {
	rows, err := s.db.Query("PRAGMA table_info(" + table + ")")
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var cid int
		var name, columnType string
		var notNull, pk int
		var defaultValue any
		if err = rows.Scan(&cid, &name, &columnType, &notNull, &defaultValue, &pk); err != nil {
			return err
		}
		if strings.EqualFold(name, column) {
			return nil
		}
	}
	if err = rows.Err(); err != nil {
		return err
	}
	_, err = s.db.Exec("ALTER TABLE " + table + " ADD COLUMN " + column + " " + definition)
	if err != nil {
		return fmt.Errorf("add column %s.%s: %w", table, column, err)
	}
	return nil
}

func (s *Store) VocabularyCount() (int, error) {
	var n int
	err := s.db.QueryRow("SELECT COUNT(*) FROM vocabulary").Scan(&n)
	return n, err
}

func (s *Store) VocabularyMeaningUpgradeNeeded() (bool, error) {
	var n int
	err := s.db.QueryRow(`SELECT COUNT(*) FROM vocabulary
		WHERE TRIM(meaning_zh)='' OR meaning_zh=learning_note_zh`).Scan(&n)
	return n > 0, err
}

func (s *Store) VocabularyTranslationUpgradeNeeded() (bool, error) {
	var n int
	err := s.db.QueryRow(`SELECT COUNT(*) FROM vocabulary WHERE TRIM(meaning_th)=''`).Scan(&n)
	return n > 0, err
}

// FillVocabularyMeanings upgrades databases created by older app versions without
// overwriting meanings that the learner has already enriched or edited.
func (s *Store) FillVocabularyMeanings(items []Vocabulary) (int, error) {
	if len(items) == 0 {
		return 0, nil
	}
	tx, err := s.db.Begin()
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()
	stmt, err := tx.Prepare(`UPDATE vocabulary
		SET meaning_zh=?, updated_at=?
		WHERE learning_order=? AND TRIM(?)<>''
		AND (TRIM(meaning_zh)='' OR meaning_zh=learning_note_zh)`)
	if err != nil {
		return 0, err
	}
	defer stmt.Close()
	now := nowText()
	updated := 0
	for _, item := range items {
		meaning := strings.TrimSpace(item.MeaningZH)
		if meaning == "" {
			continue
		}
		res, execErr := stmt.Exec(meaning, now, item.LearningOrder, meaning)
		if execErr != nil {
			return updated, fmt.Errorf("update Chinese meaning for %q: %w", item.Word, execErr)
		}
		if n, rowsErr := res.RowsAffected(); rowsErr == nil {
			updated += int(n)
		}
	}
	if err = tx.Commit(); err != nil {
		return updated, err
	}
	return updated, nil
}

func (s *Store) FillVocabularyTranslations(items []Vocabulary) (int, error) {
	if len(items) == 0 {
		return 0, nil
	}
	tx, err := s.db.Begin()
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()
	stmt, err := tx.Prepare(`UPDATE vocabulary
		SET meaning_th=?, updated_at=?
		WHERE learning_order=? AND TRIM(?)<>'' AND TRIM(meaning_th)=''`)
	if err != nil {
		return 0, err
	}
	defer stmt.Close()
	now := nowText()
	updated := 0
	for _, item := range items {
		meaning := strings.TrimSpace(item.MeaningTH)
		if meaning == "" {
			continue
		}
		res, execErr := stmt.Exec(meaning, now, item.LearningOrder, meaning)
		if execErr != nil {
			return updated, fmt.Errorf("update Thai translation for %q: %w", item.Word, execErr)
		}
		if n, rowsErr := res.RowsAffected(); rowsErr == nil {
			updated += int(n)
		}
	}
	if err = tx.Commit(); err != nil {
		return updated, err
	}
	return updated, nil
}

func (s *Store) UpsertVocabulary(items []Vocabulary, replace bool) error {
	if len(items) == 0 {
		return errors.New("no vocabulary rows found")
	}
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if replace {
		if _, err = tx.Exec("DELETE FROM vocabulary"); err != nil {
			return err
		}
	}
	stmt, err := tx.Prepare(`INSERT INTO vocabulary (
		learning_order, word, prompt_word, lemma_key, meaning_zh, meaning_th, oxford_level, frequency_rank,
		frequency_band, part_of_speech, usage_scene_major, usage_scene_sub,
		learning_focus, study_batch, phrase, example_sentence, example_quality,
		learning_note_zh, listening_note_zh, study_action, original_scene_auto,
		priority, source_type, manual_scene, learning_status, enrichment_status,
		created_at, updated_at
	) VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)
	ON CONFLICT(learning_order) DO UPDATE SET
		word=excluded.word, prompt_word=excluded.prompt_word, lemma_key=excluded.lemma_key, meaning_zh=excluded.meaning_zh,
		meaning_th=CASE WHEN TRIM(excluded.meaning_th)<>'' THEN excluded.meaning_th ELSE vocabulary.meaning_th END,
		oxford_level=excluded.oxford_level, frequency_rank=excluded.frequency_rank,
		frequency_band=excluded.frequency_band, part_of_speech=excluded.part_of_speech,
		usage_scene_major=excluded.usage_scene_major, usage_scene_sub=excluded.usage_scene_sub,
		learning_focus=excluded.learning_focus, study_batch=excluded.study_batch,
		phrase=excluded.phrase, example_sentence=excluded.example_sentence,
		example_quality=excluded.example_quality, learning_note_zh=excluded.learning_note_zh,
		listening_note_zh=excluded.listening_note_zh, study_action=excluded.study_action,
		original_scene_auto=excluded.original_scene_auto, priority=excluded.priority,
		source_type=excluded.source_type, manual_scene=excluded.manual_scene,
		learning_status=excluded.learning_status, updated_at=excluded.updated_at`)
	if err != nil {
		return err
	}
	defer stmt.Close()
	now := nowText()
	for _, v := range items {
		status := v.EnrichmentStatus
		if status == "" {
			status = "pending"
		}
		_, err = stmt.Exec(v.LearningOrder, v.Word, v.PromptWord, v.LemmaKey, v.MeaningZH, v.MeaningTH,
			v.OxfordLevel, v.FrequencyRank, v.FrequencyBand, v.PartOfSpeech,
			v.UsageSceneMajor, v.UsageSceneSub, v.LearningFocus, v.StudyBatch,
			v.Phrase, v.ExampleSentence, v.ExampleQuality, v.LearningNoteZH,
			v.ListeningNoteZH, v.StudyAction, v.OriginalSceneAuto, v.Priority,
			v.SourceType, v.ManualScene, defaultText(v.LearningStatus, "new"), status, now, now)
		if err != nil {
			return fmt.Errorf("import %q: %w", v.Word, err)
		}
	}
	return tx.Commit()
}

func (s *Store) ListVocabulary(q VocabularyQuery) (VocabularyPage, error) {
	if q.Limit <= 0 || q.Limit > 500 {
		q.Limit = 100
	}
	if q.Offset < 0 {
		q.Offset = 0
	}
	where, args := vocabWhere(q)
	var total int
	if err := s.db.QueryRow("SELECT COUNT(*) FROM vocabulary v LEFT JOIN vocabulary_archives va ON va.vocabulary_id=v.id "+where, args...).Scan(&total); err != nil {
		return VocabularyPage{}, err
	}
	args = append(args, q.Limit, q.Offset)
	rows, err := s.db.Query(vocabularySelectSQL()+` `+where+` ORDER BY v.learning_order LIMIT ? OFFSET ?`, args...)
	if err != nil {
		return VocabularyPage{}, err
	}
	defer rows.Close()
	items := make([]Vocabulary, 0, q.Limit)
	for rows.Next() {
		v, err := scanVocabulary(rows)
		if err != nil {
			return VocabularyPage{}, err
		}
		items = append(items, v)
	}
	return VocabularyPage{Items: items, Total: total, Limit: q.Limit, Offset: q.Offset}, rows.Err()
}

func vocabularySelectSQL() string {
	return `SELECT v.id, v.learning_order, v.word, v.prompt_word, v.lemma_key, v.meaning_zh, v.meaning_th,
		v.oxford_level, v.frequency_rank, v.frequency_band, v.part_of_speech,
		v.usage_scene_major, v.usage_scene_sub, v.learning_focus, v.study_batch,
		v.phrase, v.example_sentence, v.example_quality, v.learning_note_zh,
		v.listening_note_zh, v.study_action, v.original_scene_auto, v.priority,
		v.source_type, v.manual_scene, v.learning_status, v.enrichment_status,
		CASE WHEN va.vocabulary_id IS NULL THEN 0 ELSE 1 END,
		COALESCE(va.archived_at,''),
		(SELECT COUNT(*) FROM word_senses ws WHERE ws.vocabulary_id=v.id)
		FROM vocabulary v LEFT JOIN vocabulary_archives va ON va.vocabulary_id=v.id`
}

func vocabWhere(q VocabularyQuery) (string, []any) {
	clauses := []string{"1=1"}
	args := make([]any, 0, 8)
	if q.Archived {
		clauses = append(clauses, "va.vocabulary_id IS NOT NULL")
	} else {
		clauses = append(clauses, "va.vocabulary_id IS NULL")
	}
	if t := strings.TrimSpace(q.Search); t != "" {
		clauses = append(clauses, "(v.word LIKE ? OR v.lemma_key LIKE ? OR v.meaning_zh LIKE ? OR v.meaning_th LIKE ? OR v.phrase LIKE ? OR v.example_sentence LIKE ?)")
		like := "%" + t + "%"
		args = append(args, like, like, like, like, like, like)
	}
	pairs := []struct{ val, col string }{
		{q.OxfordLevel, "v.oxford_level"}, {q.UsageSceneMajor, "v.usage_scene_major"},
		{q.Priority, "v.priority"}, {q.LearningStatus, "v.learning_status"},
		{q.EnrichmentStatus, "v.enrichment_status"},
	}
	for _, p := range pairs {
		if p.val != "" {
			clauses = append(clauses, p.col+"=?")
			args = append(args, p.val)
		}
	}
	return "WHERE " + strings.Join(clauses, " AND "), args
}

type rowScanner interface{ Scan(dest ...any) error }

func scanVocabulary(r rowScanner) (Vocabulary, error) {
	var v Vocabulary
	var archived int
	err := r.Scan(&v.ID, &v.LearningOrder, &v.Word, &v.PromptWord, &v.LemmaKey, &v.MeaningZH, &v.MeaningTH,
		&v.OxfordLevel, &v.FrequencyRank, &v.FrequencyBand, &v.PartOfSpeech,
		&v.UsageSceneMajor, &v.UsageSceneSub, &v.LearningFocus, &v.StudyBatch,
		&v.Phrase, &v.ExampleSentence, &v.ExampleQuality, &v.LearningNoteZH,
		&v.ListeningNoteZH, &v.StudyAction, &v.OriginalSceneAuto, &v.Priority,
		&v.SourceType, &v.ManualScene, &v.LearningStatus, &v.EnrichmentStatus,
		&archived, &v.ArchivedAt, &v.SenseCount)
	v.Archived = archived != 0
	return v, err
}

func (s *Store) GetVocabulary(id int64) (Vocabulary, error) {
	row := s.db.QueryRow(vocabularySelectSQL()+` WHERE v.id=?`, id)
	v, err := scanVocabulary(row)
	if err != nil {
		return v, err
	}
	rows, err := s.db.Query(`SELECT id, vocabulary_id, sense_order, part_of_speech,
		definition_en, usage_context_en, register_name, importance, grammar_pattern,
		common_collocations_json, examples_json, caution_en
		FROM word_senses WHERE vocabulary_id=? ORDER BY sense_order`, id)
	if err != nil {
		return v, err
	}
	defer rows.Close()
	for rows.Next() {
		var ws WordSense
		var collocations, examples string
		if err = rows.Scan(&ws.ID, &ws.VocabularyID, &ws.SenseOrder, &ws.PartOfSpeech,
			&ws.DefinitionEN, &ws.UsageContextEN, &ws.Register, &ws.Importance,
			&ws.GrammarPattern, &collocations, &examples, &ws.CautionEN); err != nil {
			return v, err
		}
		_ = json.Unmarshal([]byte(collocations), &ws.CommonCollocations)
		_ = json.Unmarshal([]byte(examples), &ws.Examples)
		v.Senses = append(v.Senses, ws)
	}
	return v, rows.Err()
}

func (s *Store) GetVocabularyByIDs(ids []int64) ([]Vocabulary, error) {
	if len(ids) == 0 {
		return nil, errors.New("no words selected")
	}
	placeholders := strings.TrimRight(strings.Repeat("?,", len(ids)), ",")
	args := make([]any, len(ids))
	for i, id := range ids {
		args[i] = id
	}
	rows, err := s.db.Query(vocabularySelectSQL()+` WHERE v.id IN (`+placeholders+`) ORDER BY v.learning_order`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var result []Vocabulary
	for rows.Next() {
		v, e := scanVocabulary(rows)
		if e != nil {
			return nil, e
		}
		result = append(result, v)
	}
	return result, rows.Err()
}

func (s *Store) SelectVocabulary(q VocabularyQuery, count int, random bool) ([]Vocabulary, error) {
	if count <= 0 {
		count = 15
	}
	if count > 200 {
		count = 200
	}
	where, args := vocabWhere(q)
	order := "v.learning_order"
	if random {
		order = "RANDOM()"
	}
	args = append(args, count)
	rows, err := s.db.Query(vocabularySelectSQL()+` `+where+` ORDER BY `+order+` LIMIT ?`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var result []Vocabulary
	for rows.Next() {
		v, e := scanVocabulary(rows)
		if e != nil {
			return nil, e
		}
		result = append(result, v)
	}
	return result, rows.Err()
}

func (s *Store) SetVocabularyArchived(id int64, archived bool) (Vocabulary, error) {
	if archived {
		if _, err := s.db.Exec(`INSERT INTO vocabulary_archives(vocabulary_id,archived_at)
			VALUES(?,?) ON CONFLICT(vocabulary_id) DO UPDATE SET archived_at=excluded.archived_at`, id, nowText()); err != nil {
			return Vocabulary{}, err
		}
	} else {
		if _, err := s.db.Exec("DELETE FROM vocabulary_archives WHERE vocabulary_id=?", id); err != nil {
			return Vocabulary{}, err
		}
	}
	return s.GetVocabulary(id)
}

// SetVocabularyPageArchived resolves the current page inside the database and then
// archives/restores those rows in one operation. q.Archived is normalised from the
// requested action so callers cannot accidentally archive from the wrong collection.
func (s *Store) SetVocabularyPageArchived(q VocabularyQuery, archived bool) (int, error) {
	if q.Limit <= 0 || q.Limit > 500 {
		q.Limit = 50
	}
	if q.Offset < 0 {
		q.Offset = 0
	}

	// When archiving, the source page must come from the active learning list.
	// When restoring, it must come from the learned vocabulary archive.
	q.Archived = !archived
	where, args := vocabWhere(q)
	args = append(args, q.Limit, q.Offset)
	rows, err := s.db.Query(`SELECT v.id
		FROM vocabulary v
		LEFT JOIN vocabulary_archives va ON va.vocabulary_id=v.id `+where+`
		ORDER BY v.learning_order LIMIT ? OFFSET ?`, args...)
	if err != nil {
		return 0, err
	}
	ids := make([]int64, 0, q.Limit)
	for rows.Next() {
		var id int64
		if err = rows.Scan(&id); err != nil {
			return 0, err
		}
		ids = append(ids, id)
	}
	if err = rows.Err(); err != nil {
		rows.Close()
		return 0, err
	}
	// The store intentionally uses a single SQLite connection. Close the read
	// cursor before starting the write transaction or the operation would wait
	// for its own connection.
	if err = rows.Close(); err != nil {
		return 0, err
	}
	if len(ids) == 0 {
		return 0, nil
	}
	return s.SetVocabularyBatchArchived(ids, archived)
}

func (s *Store) SetVocabularyBatchArchived(ids []int64, archived bool) (int, error) {
	if len(ids) == 0 {
		return 0, errors.New("no vocabulary selected")
	}
	tx, err := s.db.Begin()
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()
	changed := 0
	if archived {
		stmt, e := tx.Prepare(`INSERT INTO vocabulary_archives(vocabulary_id,archived_at)
			VALUES(?,?) ON CONFLICT(vocabulary_id) DO UPDATE SET archived_at=excluded.archived_at`)
		if e != nil {
			return 0, e
		}
		defer stmt.Close()
		now := nowText()
		for _, id := range ids {
			res, e := stmt.Exec(id, now)
			if e != nil {
				return changed, e
			}
			if n, _ := res.RowsAffected(); n > 0 {
				changed++
			}
		}
	} else {
		stmt, e := tx.Prepare("DELETE FROM vocabulary_archives WHERE vocabulary_id=?")
		if e != nil {
			return 0, e
		}
		defer stmt.Close()
		for _, id := range ids {
			res, e := stmt.Exec(id)
			if e != nil {
				return changed, e
			}
			if n, _ := res.RowsAffected(); n > 0 {
				changed++
			}
		}
	}
	if err = tx.Commit(); err != nil {
		return changed, err
	}
	return changed, nil
}

func (s *Store) FilterOptions() (FilterOptions, error) {
	opt := FilterOptions{EnrichmentStatuses: []string{"pending", "generated", "reviewed", "needs_fix"}}
	queries := []struct {
		col    string
		target *[]string
	}{
		{"oxford_level", &opt.OxfordLevels}, {"usage_scene_major", &opt.UsageScenesMajor},
		{"priority", &opt.Priorities}, {"learning_status", &opt.LearningStatuses},
	}
	for _, q := range queries {
		rows, err := s.db.Query("SELECT DISTINCT " + q.col + " FROM vocabulary WHERE " + q.col + "<>'' ORDER BY " + q.col)
		if err != nil {
			return opt, err
		}
		for rows.Next() {
			var v string
			if err = rows.Scan(&v); err != nil {
				rows.Close()
				return opt, err
			}
			*q.target = append(*q.target, v)
		}
		rows.Close()
	}
	return opt, nil
}

func (s *Store) ReplaceWordSenses(vocabID int64, meaningZH string, senses []WordSense, status string) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err = tx.Exec("DELETE FROM word_senses WHERE vocabulary_id=?", vocabID); err != nil {
		return err
	}
	stmt, err := tx.Prepare(`INSERT INTO word_senses(vocabulary_id,sense_order,part_of_speech,definition_en,
		usage_context_en,register_name,importance,grammar_pattern,common_collocations_json,examples_json,caution_en)
		VALUES(?,?,?,?,?,?,?,?,?,?,?)`)
	if err != nil {
		return err
	}
	defer stmt.Close()
	for i, ws := range senses {
		if ws.SenseOrder <= 0 {
			ws.SenseOrder = i + 1
		}
		coll, _ := json.Marshal(ws.CommonCollocations)
		ex, _ := json.Marshal(ws.Examples)
		if _, err = stmt.Exec(vocabID, ws.SenseOrder, ws.PartOfSpeech, ws.DefinitionEN, ws.UsageContextEN,
			ws.Register, defaultText(ws.Importance, "useful"), ws.GrammarPattern, string(coll), string(ex), ws.CautionEN); err != nil {
			return err
		}
	}
	if status == "" {
		status = "generated"
	}
	_, err = tx.Exec("UPDATE vocabulary SET meaning_zh=?, enrichment_status=?, updated_at=? WHERE id=?", strings.TrimSpace(meaningZH), status, nowText(), vocabID)
	if err != nil {
		return err
	}
	return tx.Commit()
}

func (s *Store) FindVocabularyByPromptWord(word string) (Vocabulary, error) {
	row := s.db.QueryRow(vocabularySelectSQL()+` WHERE lower(v.prompt_word)=lower(?) OR lower(v.word)=lower(?) LIMIT 1`, word, word)
	return scanVocabulary(row)
}

func defaultText(v, fallback string) string {
	if strings.TrimSpace(v) == "" {
		return fallback
	}
	return v
}
