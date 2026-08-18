package store

import "time"

type Vocabulary struct {
	ID                int64       `json:"id"`
	LearningOrder     int         `json:"learning_order"`
	Word              string      `json:"word"`
	PromptWord        string      `json:"prompt_word"`
	LemmaKey          string      `json:"lemma_key"`
	MeaningZH         string      `json:"meaning_zh"`
	MeaningTH         string      `json:"meaning_th"`
	OxfordLevel       string      `json:"oxford_level"`
	FrequencyRank     string      `json:"frequency_rank"`
	FrequencyBand     string      `json:"frequency_band"`
	PartOfSpeech      string      `json:"part_of_speech"`
	UsageSceneMajor   string      `json:"usage_scene_major"`
	UsageSceneSub     string      `json:"usage_scene_sub"`
	LearningFocus     string      `json:"learning_focus"`
	StudyBatch        string      `json:"study_batch"`
	Phrase            string      `json:"phrase"`
	ExampleSentence   string      `json:"example_sentence"`
	ExampleQuality    string      `json:"example_quality"`
	LearningNoteZH    string      `json:"learning_note_zh"`
	ListeningNoteZH   string      `json:"listening_note_zh"`
	StudyAction       string      `json:"study_action"`
	OriginalSceneAuto string      `json:"original_scene_auto"`
	Priority          string      `json:"priority"`
	SourceType        string      `json:"source_type"`
	ManualScene       string      `json:"manual_scene"`
	LearningStatus    string      `json:"learning_status"`
	EnrichmentStatus  string      `json:"enrichment_status"`
	Archived          bool        `json:"archived"`
	ArchivedAt        string      `json:"archived_at"`
	SenseCount        int         `json:"sense_count"`
	Senses            []WordSense `json:"senses,omitempty"`
}

type WordSense struct {
	ID                 int64    `json:"id"`
	VocabularyID       int64    `json:"vocabulary_id"`
	SenseOrder         int      `json:"sense_order"`
	PartOfSpeech       string   `json:"part_of_speech"`
	DefinitionEN       string   `json:"definition_en"`
	UsageContextEN     string   `json:"usage_context_en"`
	Register           string   `json:"register"`
	Importance         string   `json:"importance"`
	GrammarPattern     string   `json:"grammar_pattern"`
	CommonCollocations []string `json:"common_collocations"`
	Examples           []string `json:"examples"`
	CautionEN          string   `json:"caution_en"`
}

type VocabularyQuery struct {
	Search           string `json:"search"`
	OxfordLevel      string `json:"oxford_level"`
	UsageSceneMajor  string `json:"usage_scene_major"`
	Priority         string `json:"priority"`
	LearningStatus   string `json:"learning_status"`
	EnrichmentStatus string `json:"enrichment_status"`
	Archived         bool   `json:"archived"`
	Limit            int    `json:"limit"`
	Offset           int    `json:"offset"`
}

type VocabularyPage struct {
	Items  []Vocabulary `json:"items"`
	Total  int          `json:"total"`
	Limit  int          `json:"limit"`
	Offset int          `json:"offset"`
}

type FilterOptions struct {
	OxfordLevels       []string `json:"oxford_levels"`
	UsageScenesMajor   []string `json:"usage_scenes_major"`
	Priorities         []string `json:"priorities"`
	LearningStatuses   []string `json:"learning_statuses"`
	EnrichmentStatuses []string `json:"enrichment_statuses"`
}

type GenerationRequest struct {
	ID            int64    `json:"id"`
	RequestCode   string   `json:"request_code"`
	SelectedWords []string `json:"selected_words"`
	Purpose       string   `json:"purpose"`
	ArticleType   string   `json:"article_type"`
	Topic         string   `json:"topic"`
	CEFRLevel     string   `json:"cefr_level"`
	TargetLength  int      `json:"target_length"`
	Style         string   `json:"style"`
	MustUseAll    bool     `json:"must_use_all"`
	PromptText    string   `json:"prompt_text"`
	Status        string   `json:"status"`
	CreatedAt     string   `json:"created_at"`
}

type ArticleSummary struct {
	ID          int64  `json:"id"`
	RequestCode string `json:"request_code"`
	Purpose     string `json:"purpose"`
	Title       string `json:"title"`
	ArticleType string `json:"article_type"`
	Topic       string `json:"topic"`
	CEFRLevel   string `json:"cefr_level"`
	WordCount   int    `json:"word_count"`
	CreatedAt   string `json:"created_at"`
	HasAudio    bool   `json:"has_audio"`
	Archived    bool   `json:"archived"`
	ArchivedAt  string `json:"archived_at"`
	Studied     bool   `json:"studied"`
	StudiedAt   string `json:"studied_at"`
}

type Article struct {
	ArticleSummary
	Content                string                  `json:"content"`
	SummaryEN              string                  `json:"summary_en"`
	GeneralNotes           []string                `json:"general_notes"`
	ComprehensionQuestions []ComprehensionQuestion `json:"comprehension_questions"`
	UsedWords              []ArticleWord           `json:"used_words"`
	UnusedWords            []ArticleWord           `json:"unused_words"`
	Audio                  *AudioFile              `json:"audio,omitempty"`
}

type ArticleWord struct {
	ID                  int64        `json:"id"`
	VocabularyID        int64        `json:"vocabulary_id"`
	InputWord           string       `json:"input_word"`
	Used                bool         `json:"used"`
	SurfaceForms        []string     `json:"surface_forms"`
	OccurrenceCount     int          `json:"occurrence_count"`
	Occurrences         []Occurrence `json:"occurrences"`
	CommonMeanings      []Meaning    `json:"common_meanings"`
	CommonPatterns      []string     `json:"common_patterns"`
	Cautions            []string     `json:"cautions"`
	IsKey               bool         `json:"is_key"`
	UnusedReasonEN      string       `json:"unused_reason_en"`
	SuggestedSentenceEN string       `json:"suggested_sentence_en"`
}

type Occurrence struct {
	Sentence         string `json:"sentence"`
	MeaningInContext string `json:"meaning_in_context"`
	UsageExplanation string `json:"usage_explanation"`
	Grammar          string `json:"grammar"`
	WhyItIsNatural   string `json:"why_it_is_natural"`
}

type Meaning struct {
	Definition string `json:"definition"`
	Importance string `json:"importance"`
}

type ComprehensionQuestion struct {
	Question string `json:"question"`
	Answer   string `json:"answer"`
}

type AudioFile struct {
	ID               int64  `json:"id"`
	ArticleID        int64  `json:"article_id"`
	OriginalFilename string `json:"original_filename"`
	StoragePath      string `json:"storage_path"`
	MIMEType         string `json:"mime_type"`
	FileSize         int64  `json:"file_size"`
	DurationSeconds  int    `json:"duration_seconds"`
	URL              string `json:"url"`
	CreatedAt        string `json:"created_at"`
}

// ReviewQuestion is produced by ChatGPT and then answered by the learner.
type ReviewQuestion struct {
	ExerciseType     string   `json:"exercise_type"`
	InstructionZH    string   `json:"instruction_zh"`
	QuestionZH       string   `json:"question_zh"`
	ScenarioEN       string   `json:"scenario_en"`
	RequiredWords    []string `json:"required_words"`
	ReferenceAnswer  string   `json:"reference_answer"`
	EvaluationPoints []string `json:"evaluation_points"`
}

type VocabularyFeedback struct {
	Word        string `json:"word"`
	Used        bool   `json:"used"`
	Natural     bool   `json:"natural"`
	FeedbackZH  string `json:"feedback_zh"`
	BetterUsage string `json:"better_usage"`
}

type ReviewEvaluation struct {
	Score              int                  `json:"score"`
	Level              string               `json:"level"`
	VerdictZH          string               `json:"verdict_zh"`
	CorrectedAnswer    string               `json:"corrected_answer"`
	FeedbackZH         string               `json:"feedback_zh"`
	ExplanationZH      string               `json:"explanation_zh"`
	ExplanationEN      string               `json:"explanation_en"`
	GrammarIssues      []string             `json:"grammar_issues"`
	NaturalExpressions []string             `json:"natural_expressions"`
	VocabularyFeedback []VocabularyFeedback `json:"vocabulary_feedback"`
}

type ReviewExercise struct {
	ID                int64             `json:"id"`
	RequestCode       string            `json:"request_code"`
	ExerciseType      string            `json:"exercise_type"`
	VocabularyIDs     []int64           `json:"vocabulary_ids"`
	Words             []string          `json:"words"`
	CreationPrompt    string            `json:"creation_prompt"`
	Question          ReviewQuestion    `json:"question"`
	RawQuestionJSON   string            `json:"raw_question_json"`
	UserAnswer        string            `json:"user_answer"`
	GradingPrompt     string            `json:"grading_prompt"`
	Evaluation        *ReviewEvaluation `json:"evaluation,omitempty"`
	RawEvaluationJSON string            `json:"raw_evaluation_json"`
	Status            string            `json:"status"`
	CreatedAt         string            `json:"created_at"`
	UpdatedAt         string            `json:"updated_at"`
}

type Dashboard struct {
	VocabularyCount         int `json:"vocabulary_count"`
	ArchivedVocabularyCount int `json:"archived_vocabulary_count"`
	EnrichedCount           int `json:"enriched_count"`
	ArticleCount            int `json:"article_count"`
	StudyArticleCount       int `json:"study_article_count"`
	ReviewArticleCount      int `json:"review_article_count"`
	ArchivedCount           int `json:"archived_count"`
	StudiedCount            int `json:"studied_count"`
	AudioCount              int `json:"audio_count"`
	PracticeCount           int `json:"practice_count"`
}

type AppInfo struct {
	Version    string    `json:"version"`
	DataDir    string    `json:"data_dir"`
	Database   string    `json:"database"`
	SourceFile string    `json:"source_file"`
	InitError  string    `json:"init_error"`
	Dashboard  Dashboard `json:"dashboard"`
}

func nowText() string { return time.Now().Format(time.RFC3339) }
