import * as backend from '../../wailsjs/go/main/App'

export type WordSense = {
  sense_order:number; part_of_speech:string; definition_en:string; usage_context_en:string;
  register:string; importance:string; grammar_pattern:string; common_collocations:string[];
  examples:string[]; caution_en:string
}

export type Vocabulary = {
  id:number; learning_order:number; word:string; prompt_word:string; lemma_key:string; meaning_zh:string; meaning_th:string;
  oxford_level:string; frequency_rank:string; frequency_band:string; part_of_speech:string;
  usage_scene_major:string; usage_scene_sub:string; learning_focus:string; study_batch:string;
  phrase:string; example_sentence:string; example_quality:string; learning_note_zh:string;
  listening_note_zh:string; study_action:string; priority:string; source_type:string;
  learning_status:string; enrichment_status:string; archived:boolean; archived_at:string;
  sense_count:number; senses?:WordSense[]
}

export type VocabularyQuery = {
  search:string; oxford_level:string; usage_scene_major:string; priority:string;
  learning_status:string; enrichment_status:string; archived:boolean; limit:number; offset:number
}

export type ArticleSummary = {
  id:number; request_code:string; purpose:'study'|'review'; title:string; article_type:string;
  topic:string; cefr_level:string; word_count:number; created_at:string; has_audio:boolean;
  archived:boolean; archived_at:string; studied:boolean; studied_at:string
}

export type ReviewQuestion = {
  exercise_type:'translation'|'sentence'; instruction_zh:string; question_zh:string;
  scenario_en:string; required_words:string[]; reference_answer:string; evaluation_points:string[]
}

export type VocabularyFeedback = {
  word:string; used:boolean; natural:boolean; feedback_zh:string; better_usage:string
}

export type ReviewEvaluation = {
  score:number; level:string; verdict_zh:string; corrected_answer:string; feedback_zh:string;
  explanation_zh:string; explanation_en:string; grammar_issues:string[];
  natural_expressions:string[]; vocabulary_feedback:VocabularyFeedback[]
}

export type ReviewExercise = {
  id:number; request_code:string; exercise_type:'translation'|'sentence'; vocabulary_ids:number[];
  words:string[]; creation_prompt:string; question:ReviewQuestion; raw_question_json:string;
  user_answer:string; grading_prompt:string; evaluation?:ReviewEvaluation;
  raw_evaluation_json:string; status:string; created_at:string; updated_at:string
}

export const api = {
  GetAppInfo: (...args:any[]) => (backend.GetAppInfo as any)(...args),
  ListVocabulary: (...args:any[]) => (backend.ListVocabulary as any)(...args),
  GetVocabulary: (...args:any[]) => (backend.GetVocabulary as any)(...args),
  GetFilterOptions: (...args:any[]) => (backend.GetFilterOptions as any)(...args),
  SelectWords: (...args:any[]) => (backend.SelectWords as any)(...args),
  SetVocabularyArchived: (...args:any[]) => (backend.SetVocabularyArchived as any)(...args),
  SetVocabularyBatchArchived: (...args:any[]) => (backend.SetVocabularyBatchArchived as any)(...args),
  SetVocabularyPageArchived: (...args:any[]) => (backend.SetVocabularyPageArchived as any)(...args),
  BuildArticlePrompt: (...args:any[]) => (backend.BuildArticlePrompt as any)(...args),
  RepairJSON: (...args:any[]) => (backend.RepairJSON as any)(...args),
  ImportArticleJSON: (...args:any[]) => (backend.ImportArticleJSON as any)(...args),
  BuildVocabularyEnrichmentPrompt: (...args:any[]) => (backend.BuildVocabularyEnrichmentPrompt as any)(...args),
  ImportVocabularyEnrichmentJSON: (...args:any[]) => (backend.ImportVocabularyEnrichmentJSON as any)(...args),
  ListArticles: (...args:any[]) => (backend.ListArticles as any)(...args),
  GetArticle: (...args:any[]) => (backend.GetArticle as any)(...args),
  SetArticleArchived: (...args:any[]) => (backend.SetArticleArchived as any)(...args),
  SetArticleStudied: (...args:any[]) => (backend.SetArticleStudied as any)(...args),
  DeleteArticle: (...args:any[]) => (backend.DeleteArticle as any)(...args),
  BuildReviewExercisePrompt: (...args:any[]) => (backend.BuildReviewExercisePrompt as any)(...args),
  ImportReviewQuestionJSON: (...args:any[]) => (backend.ImportReviewQuestionJSON as any)(...args),
  BuildReviewGradingPrompt: (...args:any[]) => (backend.BuildReviewGradingPrompt as any)(...args),
  ImportReviewEvaluationJSON: (...args:any[]) => (backend.ImportReviewEvaluationJSON as any)(...args),
  ListReviewExercises: (...args:any[]) => (backend.ListReviewExercises as any)(...args),
  DeleteReviewExercise: (...args:any[]) => (backend.DeleteReviewExercise as any)(...args),
  ChooseAndAttachAudio: (...args:any[]) => (backend.ChooseAndAttachAudio as any)(...args),
  RemoveAudio: (...args:any[]) => (backend.RemoveAudio as any)(...args),
  ImportVocabularyFile: (...args:any[]) => (backend.ImportVocabularyFile as any)(...args),
  ReloadDefaultVocabulary: (...args:any[]) => (backend.ReloadDefaultVocabulary as any)(...args),
  ExportBackup: (...args:any[]) => (backend.ExportBackup as any)(...args),
  ImportBackup: (...args:any[]) => (backend.ImportBackup as any)(...args)
}
