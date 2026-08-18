package store

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
)

func normalizePurpose(v string) string {
	if strings.EqualFold(strings.TrimSpace(v), "review") {
		return "review"
	}
	return "study"
}

func (s *Store) CreateGenerationRequest(r GenerationRequest) (GenerationRequest, error) {
	words, _ := json.Marshal(r.SelectedWords)
	r.Purpose = normalizePurpose(r.Purpose)
	created := nowText()
	res, err := s.db.Exec(`INSERT INTO generation_requests(
		request_code,selected_words_json,purpose,article_type,topic,cefr_level,target_length,
		style,must_use_all,prompt_text,status,created_at
	) VALUES(?,?,?,?,?,?,?,?,?,?,?,?)`, r.RequestCode, string(words), r.Purpose, r.ArticleType, r.Topic,
		r.CEFRLevel, r.TargetLength, r.Style, boolInt(r.MustUseAll), r.PromptText,
		defaultText(r.Status, "created"), created)
	if err != nil {
		return r, err
	}
	r.ID, _ = res.LastInsertId()
	r.Status = defaultText(r.Status, "created")
	r.CreatedAt = created
	return r, nil
}

func (s *Store) GetGenerationRequest(code string) (GenerationRequest, error) {
	var r GenerationRequest
	var words string
	var must int
	err := s.db.QueryRow(`SELECT id,request_code,selected_words_json,purpose,article_type,topic,
		cefr_level,target_length,style,must_use_all,prompt_text,status,created_at
		FROM generation_requests WHERE request_code=?`, code).Scan(&r.ID, &r.RequestCode, &words,
		&r.Purpose, &r.ArticleType, &r.Topic, &r.CEFRLevel, &r.TargetLength, &r.Style, &must, &r.PromptText, &r.Status, &r.CreatedAt)
	if err != nil {
		return r, err
	}
	r.Purpose = normalizePurpose(r.Purpose)
	r.MustUseAll = must != 0
	_ = json.Unmarshal([]byte(words), &r.SelectedWords)
	return r, nil
}

func (s *Store) ArticleExistsForRequest(requestID int64) (bool, error) {
	var n int
	err := s.db.QueryRow("SELECT COUNT(*) FROM articles WHERE generation_request_id=?", requestID).Scan(&n)
	return n > 0, err
}

func (s *Store) CreateArticle(request GenerationRequest, a Article, raw string) (ArticleSummary, error) {
	tx, err := s.db.Begin()
	if err != nil {
		return ArticleSummary{}, err
	}
	defer tx.Rollback()
	request.Purpose = normalizePurpose(request.Purpose)
	notes, _ := json.Marshal(a.GeneralNotes)
	questions, _ := json.Marshal(a.ComprehensionQuestions)
	created := nowText()
	res, err := tx.Exec(`INSERT INTO articles(generation_request_id,purpose,title,article_type,topic,cefr_level,
		word_count,content,summary_en,general_notes_json,comprehension_questions_json,raw_response_json,
		archived_at,studied_at,created_at)
		VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`, request.ID, request.Purpose, a.Title, defaultText(a.ArticleType, request.ArticleType),
		defaultText(a.Topic, request.Topic), defaultText(a.CEFRLevel, request.CEFRLevel), a.WordCount,
		a.Content, a.SummaryEN, string(notes), string(questions), raw, "", "", created)
	if err != nil {
		return ArticleSummary{}, err
	}
	articleID, _ := res.LastInsertId()
	stmt, err := tx.Prepare(`INSERT INTO article_words(article_id,vocabulary_id,input_word,used,
		surface_forms_json,occurrence_count,occurrences_json,common_meanings_json,common_patterns_json,
		cautions_json,is_key,unused_reason_en,suggested_sentence_en) VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?)`)
	if err != nil {
		return ArticleSummary{}, err
	}
	defer stmt.Close()
	all := append(append([]ArticleWord{}, a.UsedWords...), a.UnusedWords...)
	for _, w := range all {
		surface, _ := json.Marshal(w.SurfaceForms)
		occ, _ := json.Marshal(w.Occurrences)
		meanings, _ := json.Marshal(w.CommonMeanings)
		patterns, _ := json.Marshal(w.CommonPatterns)
		cautions, _ := json.Marshal(w.Cautions)
		if w.OccurrenceCount == 0 {
			w.OccurrenceCount = len(w.Occurrences)
		}
		_, err = stmt.Exec(articleID, w.VocabularyID, w.InputWord, boolInt(w.Used), string(surface), w.OccurrenceCount,
			string(occ), string(meanings), string(patterns), string(cautions), boolInt(w.IsKey), w.UnusedReasonEN, w.SuggestedSentenceEN)
		if err != nil {
			return ArticleSummary{}, fmt.Errorf("save word %s: %w", w.InputWord, err)
		}
	}
	if _, err = tx.Exec("UPDATE generation_requests SET status='imported' WHERE id=?", request.ID); err != nil {
		return ArticleSummary{}, err
	}
	if err = tx.Commit(); err != nil {
		return ArticleSummary{}, err
	}
	return ArticleSummary{ID: articleID, RequestCode: request.RequestCode, Purpose: request.Purpose, Title: a.Title,
		ArticleType: defaultText(a.ArticleType, request.ArticleType), Topic: defaultText(a.Topic, request.Topic),
		CEFRLevel: defaultText(a.CEFRLevel, request.CEFRLevel), WordCount: a.WordCount, CreatedAt: created}, nil
}

func (s *Store) ListArticles(limit int, archived bool, purpose string) ([]ArticleSummary, error) {
	if limit <= 0 || limit > 500 {
		limit = 100
	}
	archiveWhere := "a.archived_at=''"
	if archived {
		archiveWhere = "a.archived_at<>''"
	}
	where := archiveWhere
	args := []any{}
	if purpose = strings.TrimSpace(strings.ToLower(purpose)); purpose == "study" || purpose == "review" {
		where += " AND a.purpose=?"
		args = append(args, purpose)
	}
	args = append(args, limit)
	rows, err := s.db.Query(`SELECT a.id,g.request_code,a.purpose,a.title,a.article_type,a.topic,a.cefr_level,
		a.word_count,a.created_at,CASE WHEN af.id IS NULL THEN 0 ELSE 1 END,a.archived_at,a.studied_at
		FROM articles a JOIN generation_requests g ON g.id=a.generation_request_id
		LEFT JOIN audio_files af ON af.article_id=a.id WHERE `+where+` ORDER BY a.id DESC LIMIT ?`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []ArticleSummary
	for rows.Next() {
		var a ArticleSummary
		var has int
		if err = rows.Scan(&a.ID, &a.RequestCode, &a.Purpose, &a.Title, &a.ArticleType, &a.Topic, &a.CEFRLevel,
			&a.WordCount, &a.CreatedAt, &has, &a.ArchivedAt, &a.StudiedAt); err != nil {
			return nil, err
		}
		a.Purpose = normalizePurpose(a.Purpose)
		a.HasAudio = has != 0
		a.Archived = a.ArchivedAt != ""
		a.Studied = a.StudiedAt != ""
		out = append(out, a)
	}
	return out, rows.Err()
}

func (s *Store) GetArticleSummary(id int64) (ArticleSummary, error) {
	var a ArticleSummary
	var has int
	err := s.db.QueryRow(`SELECT a.id,g.request_code,a.purpose,a.title,a.article_type,a.topic,a.cefr_level,
		a.word_count,a.created_at,CASE WHEN af.id IS NULL THEN 0 ELSE 1 END,a.archived_at,a.studied_at
		FROM articles a JOIN generation_requests g ON g.id=a.generation_request_id
		LEFT JOIN audio_files af ON af.article_id=a.id WHERE a.id=?`, id).
		Scan(&a.ID, &a.RequestCode, &a.Purpose, &a.Title, &a.ArticleType, &a.Topic, &a.CEFRLevel,
			&a.WordCount, &a.CreatedAt, &has, &a.ArchivedAt, &a.StudiedAt)
	if err != nil {
		return a, err
	}
	a.Purpose = normalizePurpose(a.Purpose)
	a.HasAudio = has != 0
	a.Archived = a.ArchivedAt != ""
	a.Studied = a.StudiedAt != ""
	return a, nil
}

func (s *Store) GetArticle(id int64) (Article, error) {
	var a Article
	var notes, questions string
	err := s.db.QueryRow(`SELECT a.id,g.request_code,a.purpose,a.title,a.article_type,a.topic,a.cefr_level,
		a.word_count,a.created_at,a.content,a.summary_en,a.general_notes_json,a.comprehension_questions_json,
		a.archived_at,a.studied_at
		FROM articles a JOIN generation_requests g ON g.id=a.generation_request_id WHERE a.id=?`, id).
		Scan(&a.ID, &a.RequestCode, &a.Purpose, &a.Title, &a.ArticleType, &a.Topic, &a.CEFRLevel, &a.WordCount, &a.CreatedAt,
			&a.Content, &a.SummaryEN, &notes, &questions, &a.ArchivedAt, &a.StudiedAt)
	if err != nil {
		return a, err
	}
	a.Purpose = normalizePurpose(a.Purpose)
	a.Archived = a.ArchivedAt != ""
	a.Studied = a.StudiedAt != ""
	_ = json.Unmarshal([]byte(notes), &a.GeneralNotes)
	_ = json.Unmarshal([]byte(questions), &a.ComprehensionQuestions)
	rows, err := s.db.Query(`SELECT id,vocabulary_id,input_word,used,surface_forms_json,occurrence_count,
		occurrences_json,common_meanings_json,common_patterns_json,cautions_json,is_key,
		unused_reason_en,suggested_sentence_en FROM article_words WHERE article_id=? ORDER BY id`, id)
	if err != nil {
		return a, err
	}
	defer rows.Close()
	for rows.Next() {
		var w ArticleWord
		var used, key int
		var surface, occ, meanings, patterns, cautions string
		if err = rows.Scan(&w.ID, &w.VocabularyID, &w.InputWord, &used, &surface, &w.OccurrenceCount,
			&occ, &meanings, &patterns, &cautions, &key, &w.UnusedReasonEN, &w.SuggestedSentenceEN); err != nil {
			return a, err
		}
		w.Used = used != 0
		w.IsKey = key != 0
		_ = json.Unmarshal([]byte(surface), &w.SurfaceForms)
		_ = json.Unmarshal([]byte(occ), &w.Occurrences)
		_ = json.Unmarshal([]byte(meanings), &w.CommonMeanings)
		_ = json.Unmarshal([]byte(patterns), &w.CommonPatterns)
		_ = json.Unmarshal([]byte(cautions), &w.Cautions)
		if w.Used {
			a.UsedWords = append(a.UsedWords, w)
		} else {
			a.UnusedWords = append(a.UnusedWords, w)
		}
	}
	if err = rows.Err(); err != nil {
		return a, err
	}
	audio, err := s.GetAudio(id)
	if err == nil {
		a.Audio = &audio
	} else if !errors.Is(err, sql.ErrNoRows) {
		return a, err
	}
	return a, nil
}

func (s *Store) SetArticleArchived(id int64, archived bool) (ArticleSummary, error) {
	value := ""
	if archived {
		value = nowText()
	}
	res, err := s.db.Exec("UPDATE articles SET archived_at=? WHERE id=?", value, id)
	if err != nil {
		return ArticleSummary{}, err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ArticleSummary{}, sql.ErrNoRows
	}
	return s.GetArticleSummary(id)
}

func (s *Store) SetArticleStudied(id int64, studied bool) (ArticleSummary, error) {
	value := ""
	if studied {
		value = nowText()
	}
	res, err := s.db.Exec("UPDATE articles SET studied_at=? WHERE id=?", value, id)
	if err != nil {
		return ArticleSummary{}, err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ArticleSummary{}, sql.ErrNoRows
	}
	return s.GetArticleSummary(id)
}

func (s *Store) DeleteArticle(id int64) (string, error) {
	tx, err := s.db.Begin()
	if err != nil {
		return "", err
	}
	defer tx.Rollback()
	var requestID int64
	var storagePath sql.NullString
	err = tx.QueryRow(`SELECT a.generation_request_id,af.storage_path FROM articles a
		LEFT JOIN audio_files af ON af.article_id=a.id WHERE a.id=?`, id).Scan(&requestID, &storagePath)
	if err != nil {
		return "", err
	}
	if _, err = tx.Exec("DELETE FROM articles WHERE id=?", id); err != nil {
		return "", err
	}
	if _, err = tx.Exec("UPDATE generation_requests SET status='deleted' WHERE id=?", requestID); err != nil {
		return "", err
	}
	if err = tx.Commit(); err != nil {
		return "", err
	}
	return storagePath.String, nil
}

func (s *Store) UpsertAudio(a AudioFile) (AudioFile, error) {
	created := nowText()
	res, err := s.db.Exec(`INSERT INTO audio_files(article_id,original_filename,storage_path,mime_type,file_size,duration_seconds,created_at)
		VALUES(?,?,?,?,?,?,?) ON CONFLICT(article_id) DO UPDATE SET original_filename=excluded.original_filename,
		storage_path=excluded.storage_path,mime_type=excluded.mime_type,file_size=excluded.file_size,
		duration_seconds=excluded.duration_seconds,created_at=excluded.created_at`, a.ArticleID, a.OriginalFilename, a.StoragePath, a.MIMEType, a.FileSize, a.DurationSeconds, created)
	if err != nil {
		return a, err
	}
	a.ID, _ = res.LastInsertId()
	a.CreatedAt = created
	return a, nil
}

func (s *Store) GetAudio(articleID int64) (AudioFile, error) {
	var a AudioFile
	err := s.db.QueryRow(`SELECT id,article_id,original_filename,storage_path,mime_type,file_size,duration_seconds,created_at FROM audio_files WHERE article_id=?`, articleID).Scan(&a.ID, &a.ArticleID, &a.OriginalFilename, &a.StoragePath, &a.MIMEType, &a.FileSize, &a.DurationSeconds, &a.CreatedAt)
	return a, err
}

func (s *Store) DeleteAudio(articleID int64) (string, error) {
	var path string
	err := s.db.QueryRow("SELECT storage_path FROM audio_files WHERE article_id=?", articleID).Scan(&path)
	if err != nil {
		return "", err
	}
	_, err = s.db.Exec("DELETE FROM audio_files WHERE article_id=?", articleID)
	return path, err
}

func (s *Store) Dashboard() (Dashboard, error) {
	var d Dashboard
	queries := []struct {
		sql  string
		dest *int
	}{
		{"SELECT COUNT(*) FROM vocabulary", &d.VocabularyCount},
		{"SELECT COUNT(*) FROM vocabulary_archives", &d.ArchivedVocabularyCount},
		{"SELECT COUNT(*) FROM vocabulary WHERE enrichment_status IN ('generated','reviewed')", &d.EnrichedCount},
		{"SELECT COUNT(*) FROM articles WHERE archived_at=''", &d.ArticleCount},
		{"SELECT COUNT(*) FROM articles WHERE archived_at='' AND purpose='study'", &d.StudyArticleCount},
		{"SELECT COUNT(*) FROM articles WHERE archived_at='' AND purpose='review'", &d.ReviewArticleCount},
		{"SELECT COUNT(*) FROM articles WHERE archived_at<>''", &d.ArchivedCount},
		{"SELECT COUNT(*) FROM articles WHERE studied_at<>''", &d.StudiedCount},
		{"SELECT COUNT(*) FROM audio_files", &d.AudioCount},
		{"SELECT COUNT(*) FROM review_exercises WHERE status='evaluated'", &d.PracticeCount},
	}
	for _, q := range queries {
		if err := s.db.QueryRow(q.sql).Scan(q.dest); err != nil {
			return d, err
		}
	}
	return d, nil
}

func boolInt(v bool) int {
	if v {
		return 1
	}
	return 0
}
