package store

import (
	"database/sql"
	"encoding/json"
	"errors"
)

func (s *Store) CreateReviewExercise(e ReviewExercise) (ReviewExercise, error) {
	ids, _ := json.Marshal(e.VocabularyIDs)
	words, _ := json.Marshal(e.Words)
	created := nowText()
	res, err := s.db.Exec(`INSERT INTO review_exercises(
		request_code,exercise_type,vocabulary_ids_json,words_json,creation_prompt,status,created_at,updated_at
	) VALUES(?,?,?,?,?,'created',?,?)`, e.RequestCode, e.ExerciseType, string(ids), string(words), e.CreationPrompt, created, created)
	if err != nil {
		return e, err
	}
	e.ID, _ = res.LastInsertId()
	e.Status = "created"
	e.CreatedAt = created
	e.UpdatedAt = created
	return e, nil
}

func (s *Store) GetReviewExerciseByCode(code string) (ReviewExercise, error) {
	var e ReviewExercise
	var ids, words, question, evaluation string
	err := s.db.QueryRow(`SELECT id,request_code,exercise_type,vocabulary_ids_json,words_json,
		creation_prompt,question_json,raw_question_json,user_answer,grading_prompt,
		evaluation_json,raw_evaluation_json,status,created_at,updated_at
		FROM review_exercises WHERE request_code=?`, code).Scan(&e.ID, &e.RequestCode, &e.ExerciseType,
		&ids, &words, &e.CreationPrompt, &question, &e.RawQuestionJSON, &e.UserAnswer,
		&e.GradingPrompt, &evaluation, &e.RawEvaluationJSON, &e.Status, &e.CreatedAt, &e.UpdatedAt)
	if err != nil {
		return e, err
	}
	_ = json.Unmarshal([]byte(ids), &e.VocabularyIDs)
	_ = json.Unmarshal([]byte(words), &e.Words)
	if question != "" && question != "{}" {
		_ = json.Unmarshal([]byte(question), &e.Question)
	}
	if evaluation != "" && evaluation != "{}" {
		var v ReviewEvaluation
		if json.Unmarshal([]byte(evaluation), &v) == nil {
			e.Evaluation = &v
		}
	}
	return e, nil
}

func (s *Store) GetReviewExercise(id int64) (ReviewExercise, error) {
	var code string
	if err := s.db.QueryRow("SELECT request_code FROM review_exercises WHERE id=?", id).Scan(&code); err != nil {
		return ReviewExercise{}, err
	}
	return s.GetReviewExerciseByCode(code)
}

func (s *Store) ListReviewExercises(limit int) ([]ReviewExercise, error) {
	if limit <= 0 || limit > 200 {
		limit = 30
	}
	rows, err := s.db.Query(`SELECT request_code FROM review_exercises ORDER BY id DESC LIMIT ?`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []ReviewExercise
	for rows.Next() {
		var code string
		if err = rows.Scan(&code); err != nil {
			return nil, err
		}
		e, readErr := s.GetReviewExerciseByCode(code)
		if readErr != nil {
			return nil, readErr
		}
		out = append(out, e)
	}
	return out, rows.Err()
}

func (s *Store) SaveReviewQuestion(code string, q ReviewQuestion, raw string) (ReviewExercise, error) {
	data, _ := json.Marshal(q)
	res, err := s.db.Exec(`UPDATE review_exercises SET question_json=?,raw_question_json=?,status='question_ready',updated_at=? WHERE request_code=?`, string(data), raw, nowText(), code)
	if err != nil {
		return ReviewExercise{}, err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ReviewExercise{}, sql.ErrNoRows
	}
	return s.GetReviewExerciseByCode(code)
}

func (s *Store) SaveReviewAnswerAndPrompt(code, answer, prompt string) (ReviewExercise, error) {
	if answer == "" {
		return ReviewExercise{}, errors.New("answer is empty")
	}
	res, err := s.db.Exec(`UPDATE review_exercises SET user_answer=?,grading_prompt=?,status='answer_ready',updated_at=? WHERE request_code=?`, answer, prompt, nowText(), code)
	if err != nil {
		return ReviewExercise{}, err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ReviewExercise{}, sql.ErrNoRows
	}
	return s.GetReviewExerciseByCode(code)
}

func (s *Store) SaveReviewEvaluation(code string, evaluation ReviewEvaluation, raw string) (ReviewExercise, error) {
	data, _ := json.Marshal(evaluation)
	res, err := s.db.Exec(`UPDATE review_exercises SET evaluation_json=?,raw_evaluation_json=?,status='evaluated',updated_at=? WHERE request_code=?`, string(data), raw, nowText(), code)
	if err != nil {
		return ReviewExercise{}, err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ReviewExercise{}, sql.ErrNoRows
	}
	return s.GetReviewExerciseByCode(code)
}

func (s *Store) DeleteReviewExercise(id int64) error {
	res, err := s.db.Exec("DELETE FROM review_exercises WHERE id=?", id)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return sql.ErrNoRows
	}
	return nil
}
