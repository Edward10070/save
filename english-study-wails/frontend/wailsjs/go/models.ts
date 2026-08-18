export namespace main {
	
	export class EnrichmentPromptResult {
	    word_ids: number[];
	    words: string[];
	    prompt: string;
	
	    static createFrom(source: any = {}) {
	        return new EnrichmentPromptResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.word_ids = source["word_ids"];
	        this.words = source["words"];
	        this.prompt = source["prompt"];
	    }
	}
	export class ImportResult {
	    imported: number;
	    words: string[];
	
	    static createFrom(source: any = {}) {
	        return new ImportResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.imported = source["imported"];
	        this.words = source["words"];
	    }
	}
	export class PromptRequest {
	    purpose: string;
	    word_ids: number[];
	    article_type: string;
	    topic: string;
	    cefr_level: string;
	    target_length: number;
	    manual_target_length: boolean;
	    style: string;
	    must_use_all: boolean;
	
	    static createFrom(source: any = {}) {
	        return new PromptRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.purpose = source["purpose"];
	        this.word_ids = source["word_ids"];
	        this.article_type = source["article_type"];
	        this.topic = source["topic"];
	        this.cefr_level = source["cefr_level"];
	        this.target_length = source["target_length"];
	        this.manual_target_length = source["manual_target_length"];
	        this.style = source["style"];
	        this.must_use_all = source["must_use_all"];
	    }
	}
	export class PromptResult {
	    request_code: string;
	    words: string[];
	    prompt: string;
	    effective_target_length: number;
	    length_mode: string;
	
	    static createFrom(source: any = {}) {
	        return new PromptResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.request_code = source["request_code"];
	        this.words = source["words"];
	        this.prompt = source["prompt"];
	        this.effective_target_length = source["effective_target_length"];
	        this.length_mode = source["length_mode"];
	    }
	}

}

export namespace store {
	
	export class Dashboard {
	    vocabulary_count: number;
	    archived_vocabulary_count: number;
	    enriched_count: number;
	    article_count: number;
	    study_article_count: number;
	    review_article_count: number;
	    archived_count: number;
	    studied_count: number;
	    audio_count: number;
	    practice_count: number;
	
	    static createFrom(source: any = {}) {
	        return new Dashboard(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.vocabulary_count = source["vocabulary_count"];
	        this.archived_vocabulary_count = source["archived_vocabulary_count"];
	        this.enriched_count = source["enriched_count"];
	        this.article_count = source["article_count"];
	        this.study_article_count = source["study_article_count"];
	        this.review_article_count = source["review_article_count"];
	        this.archived_count = source["archived_count"];
	        this.studied_count = source["studied_count"];
	        this.audio_count = source["audio_count"];
	        this.practice_count = source["practice_count"];
	    }
	}
	export class AppInfo {
	    version: string;
	    data_dir: string;
	    database: string;
	    source_file: string;
	    init_error: string;
	    dashboard: Dashboard;
	
	    static createFrom(source: any = {}) {
	        return new AppInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.version = source["version"];
	        this.data_dir = source["data_dir"];
	        this.database = source["database"];
	        this.source_file = source["source_file"];
	        this.init_error = source["init_error"];
	        this.dashboard = this.convertValues(source["dashboard"], Dashboard);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class AudioFile {
	    id: number;
	    article_id: number;
	    original_filename: string;
	    storage_path: string;
	    mime_type: string;
	    file_size: number;
	    duration_seconds: number;
	    url: string;
	    created_at: string;
	
	    static createFrom(source: any = {}) {
	        return new AudioFile(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.article_id = source["article_id"];
	        this.original_filename = source["original_filename"];
	        this.storage_path = source["storage_path"];
	        this.mime_type = source["mime_type"];
	        this.file_size = source["file_size"];
	        this.duration_seconds = source["duration_seconds"];
	        this.url = source["url"];
	        this.created_at = source["created_at"];
	    }
	}
	export class Meaning {
	    definition: string;
	    importance: string;
	
	    static createFrom(source: any = {}) {
	        return new Meaning(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.definition = source["definition"];
	        this.importance = source["importance"];
	    }
	}
	export class Occurrence {
	    sentence: string;
	    meaning_in_context: string;
	    usage_explanation: string;
	    grammar: string;
	    why_it_is_natural: string;
	
	    static createFrom(source: any = {}) {
	        return new Occurrence(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.sentence = source["sentence"];
	        this.meaning_in_context = source["meaning_in_context"];
	        this.usage_explanation = source["usage_explanation"];
	        this.grammar = source["grammar"];
	        this.why_it_is_natural = source["why_it_is_natural"];
	    }
	}
	export class ArticleWord {
	    id: number;
	    vocabulary_id: number;
	    input_word: string;
	    used: boolean;
	    surface_forms: string[];
	    occurrence_count: number;
	    occurrences: Occurrence[];
	    common_meanings: Meaning[];
	    common_patterns: string[];
	    cautions: string[];
	    is_key: boolean;
	    unused_reason_en: string;
	    suggested_sentence_en: string;
	
	    static createFrom(source: any = {}) {
	        return new ArticleWord(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.vocabulary_id = source["vocabulary_id"];
	        this.input_word = source["input_word"];
	        this.used = source["used"];
	        this.surface_forms = source["surface_forms"];
	        this.occurrence_count = source["occurrence_count"];
	        this.occurrences = this.convertValues(source["occurrences"], Occurrence);
	        this.common_meanings = this.convertValues(source["common_meanings"], Meaning);
	        this.common_patterns = source["common_patterns"];
	        this.cautions = source["cautions"];
	        this.is_key = source["is_key"];
	        this.unused_reason_en = source["unused_reason_en"];
	        this.suggested_sentence_en = source["suggested_sentence_en"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ComprehensionQuestion {
	    question: string;
	    answer: string;
	
	    static createFrom(source: any = {}) {
	        return new ComprehensionQuestion(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.question = source["question"];
	        this.answer = source["answer"];
	    }
	}
	export class Article {
	    id: number;
	    request_code: string;
	    purpose: string;
	    title: string;
	    article_type: string;
	    topic: string;
	    cefr_level: string;
	    word_count: number;
	    created_at: string;
	    has_audio: boolean;
	    archived: boolean;
	    archived_at: string;
	    studied: boolean;
	    studied_at: string;
	    content: string;
	    summary_en: string;
	    general_notes: string[];
	    comprehension_questions: ComprehensionQuestion[];
	    used_words: ArticleWord[];
	    unused_words: ArticleWord[];
	    audio?: AudioFile;
	
	    static createFrom(source: any = {}) {
	        return new Article(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.request_code = source["request_code"];
	        this.purpose = source["purpose"];
	        this.title = source["title"];
	        this.article_type = source["article_type"];
	        this.topic = source["topic"];
	        this.cefr_level = source["cefr_level"];
	        this.word_count = source["word_count"];
	        this.created_at = source["created_at"];
	        this.has_audio = source["has_audio"];
	        this.archived = source["archived"];
	        this.archived_at = source["archived_at"];
	        this.studied = source["studied"];
	        this.studied_at = source["studied_at"];
	        this.content = source["content"];
	        this.summary_en = source["summary_en"];
	        this.general_notes = source["general_notes"];
	        this.comprehension_questions = this.convertValues(source["comprehension_questions"], ComprehensionQuestion);
	        this.used_words = this.convertValues(source["used_words"], ArticleWord);
	        this.unused_words = this.convertValues(source["unused_words"], ArticleWord);
	        this.audio = this.convertValues(source["audio"], AudioFile);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ArticleSummary {
	    id: number;
	    request_code: string;
	    purpose: string;
	    title: string;
	    article_type: string;
	    topic: string;
	    cefr_level: string;
	    word_count: number;
	    created_at: string;
	    has_audio: boolean;
	    archived: boolean;
	    archived_at: string;
	    studied: boolean;
	    studied_at: string;
	
	    static createFrom(source: any = {}) {
	        return new ArticleSummary(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.request_code = source["request_code"];
	        this.purpose = source["purpose"];
	        this.title = source["title"];
	        this.article_type = source["article_type"];
	        this.topic = source["topic"];
	        this.cefr_level = source["cefr_level"];
	        this.word_count = source["word_count"];
	        this.created_at = source["created_at"];
	        this.has_audio = source["has_audio"];
	        this.archived = source["archived"];
	        this.archived_at = source["archived_at"];
	        this.studied = source["studied"];
	        this.studied_at = source["studied_at"];
	    }
	}
	
	
	
	
	export class FilterOptions {
	    oxford_levels: string[];
	    usage_scenes_major: string[];
	    priorities: string[];
	    learning_statuses: string[];
	    enrichment_statuses: string[];
	
	    static createFrom(source: any = {}) {
	        return new FilterOptions(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.oxford_levels = source["oxford_levels"];
	        this.usage_scenes_major = source["usage_scenes_major"];
	        this.priorities = source["priorities"];
	        this.learning_statuses = source["learning_statuses"];
	        this.enrichment_statuses = source["enrichment_statuses"];
	    }
	}
	
	
	export class VocabularyFeedback {
	    word: string;
	    used: boolean;
	    natural: boolean;
	    feedback_zh: string;
	    better_usage: string;
	
	    static createFrom(source: any = {}) {
	        return new VocabularyFeedback(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.word = source["word"];
	        this.used = source["used"];
	        this.natural = source["natural"];
	        this.feedback_zh = source["feedback_zh"];
	        this.better_usage = source["better_usage"];
	    }
	}
	export class ReviewEvaluation {
	    score: number;
	    level: string;
	    verdict_zh: string;
	    corrected_answer: string;
	    feedback_zh: string;
	    explanation_zh: string;
	    explanation_en: string;
	    grammar_issues: string[];
	    natural_expressions: string[];
	    vocabulary_feedback: VocabularyFeedback[];
	
	    static createFrom(source: any = {}) {
	        return new ReviewEvaluation(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.score = source["score"];
	        this.level = source["level"];
	        this.verdict_zh = source["verdict_zh"];
	        this.corrected_answer = source["corrected_answer"];
	        this.feedback_zh = source["feedback_zh"];
	        this.explanation_zh = source["explanation_zh"];
	        this.explanation_en = source["explanation_en"];
	        this.grammar_issues = source["grammar_issues"];
	        this.natural_expressions = source["natural_expressions"];
	        this.vocabulary_feedback = this.convertValues(source["vocabulary_feedback"], VocabularyFeedback);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ReviewQuestion {
	    exercise_type: string;
	    instruction_zh: string;
	    question_zh: string;
	    scenario_en: string;
	    required_words: string[];
	    reference_answer: string;
	    evaluation_points: string[];
	
	    static createFrom(source: any = {}) {
	        return new ReviewQuestion(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.exercise_type = source["exercise_type"];
	        this.instruction_zh = source["instruction_zh"];
	        this.question_zh = source["question_zh"];
	        this.scenario_en = source["scenario_en"];
	        this.required_words = source["required_words"];
	        this.reference_answer = source["reference_answer"];
	        this.evaluation_points = source["evaluation_points"];
	    }
	}
	export class ReviewExercise {
	    id: number;
	    request_code: string;
	    exercise_type: string;
	    vocabulary_ids: number[];
	    words: string[];
	    creation_prompt: string;
	    question: ReviewQuestion;
	    raw_question_json: string;
	    user_answer: string;
	    grading_prompt: string;
	    evaluation?: ReviewEvaluation;
	    raw_evaluation_json: string;
	    status: string;
	    created_at: string;
	    updated_at: string;
	
	    static createFrom(source: any = {}) {
	        return new ReviewExercise(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.request_code = source["request_code"];
	        this.exercise_type = source["exercise_type"];
	        this.vocabulary_ids = source["vocabulary_ids"];
	        this.words = source["words"];
	        this.creation_prompt = source["creation_prompt"];
	        this.question = this.convertValues(source["question"], ReviewQuestion);
	        this.raw_question_json = source["raw_question_json"];
	        this.user_answer = source["user_answer"];
	        this.grading_prompt = source["grading_prompt"];
	        this.evaluation = this.convertValues(source["evaluation"], ReviewEvaluation);
	        this.raw_evaluation_json = source["raw_evaluation_json"];
	        this.status = source["status"];
	        this.created_at = source["created_at"];
	        this.updated_at = source["updated_at"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	
	export class WordSense {
	    id: number;
	    vocabulary_id: number;
	    sense_order: number;
	    part_of_speech: string;
	    definition_en: string;
	    usage_context_en: string;
	    register: string;
	    importance: string;
	    grammar_pattern: string;
	    common_collocations: string[];
	    examples: string[];
	    caution_en: string;
	
	    static createFrom(source: any = {}) {
	        return new WordSense(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.vocabulary_id = source["vocabulary_id"];
	        this.sense_order = source["sense_order"];
	        this.part_of_speech = source["part_of_speech"];
	        this.definition_en = source["definition_en"];
	        this.usage_context_en = source["usage_context_en"];
	        this.register = source["register"];
	        this.importance = source["importance"];
	        this.grammar_pattern = source["grammar_pattern"];
	        this.common_collocations = source["common_collocations"];
	        this.examples = source["examples"];
	        this.caution_en = source["caution_en"];
	    }
	}
	export class Vocabulary {
	    id: number;
	    learning_order: number;
	    word: string;
	    prompt_word: string;
	    lemma_key: string;
	    meaning_zh: string;
	    meaning_th: string;
	    oxford_level: string;
	    frequency_rank: string;
	    frequency_band: string;
	    part_of_speech: string;
	    usage_scene_major: string;
	    usage_scene_sub: string;
	    learning_focus: string;
	    study_batch: string;
	    phrase: string;
	    example_sentence: string;
	    example_quality: string;
	    learning_note_zh: string;
	    listening_note_zh: string;
	    study_action: string;
	    original_scene_auto: string;
	    priority: string;
	    source_type: string;
	    manual_scene: string;
	    learning_status: string;
	    enrichment_status: string;
	    archived: boolean;
	    archived_at: string;
	    sense_count: number;
	    senses?: WordSense[];
	
	    static createFrom(source: any = {}) {
	        return new Vocabulary(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.learning_order = source["learning_order"];
	        this.word = source["word"];
	        this.prompt_word = source["prompt_word"];
	        this.lemma_key = source["lemma_key"];
	        this.meaning_zh = source["meaning_zh"];
	        this.meaning_th = source["meaning_th"];
	        this.oxford_level = source["oxford_level"];
	        this.frequency_rank = source["frequency_rank"];
	        this.frequency_band = source["frequency_band"];
	        this.part_of_speech = source["part_of_speech"];
	        this.usage_scene_major = source["usage_scene_major"];
	        this.usage_scene_sub = source["usage_scene_sub"];
	        this.learning_focus = source["learning_focus"];
	        this.study_batch = source["study_batch"];
	        this.phrase = source["phrase"];
	        this.example_sentence = source["example_sentence"];
	        this.example_quality = source["example_quality"];
	        this.learning_note_zh = source["learning_note_zh"];
	        this.listening_note_zh = source["listening_note_zh"];
	        this.study_action = source["study_action"];
	        this.original_scene_auto = source["original_scene_auto"];
	        this.priority = source["priority"];
	        this.source_type = source["source_type"];
	        this.manual_scene = source["manual_scene"];
	        this.learning_status = source["learning_status"];
	        this.enrichment_status = source["enrichment_status"];
	        this.archived = source["archived"];
	        this.archived_at = source["archived_at"];
	        this.sense_count = source["sense_count"];
	        this.senses = this.convertValues(source["senses"], WordSense);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	
	export class VocabularyPage {
	    items: Vocabulary[];
	    total: number;
	    limit: number;
	    offset: number;
	
	    static createFrom(source: any = {}) {
	        return new VocabularyPage(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.items = this.convertValues(source["items"], Vocabulary);
	        this.total = source["total"];
	        this.limit = source["limit"];
	        this.offset = source["offset"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class VocabularyQuery {
	    search: string;
	    oxford_level: string;
	    usage_scene_major: string;
	    priority: string;
	    learning_status: string;
	    enrichment_status: string;
	    archived: boolean;
	    limit: number;
	    offset: number;
	
	    static createFrom(source: any = {}) {
	        return new VocabularyQuery(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.search = source["search"];
	        this.oxford_level = source["oxford_level"];
	        this.usage_scene_major = source["usage_scene_major"];
	        this.priority = source["priority"];
	        this.learning_status = source["learning_status"];
	        this.enrichment_status = source["enrichment_status"];
	        this.archived = source["archived"];
	        this.limit = source["limit"];
	        this.offset = source["offset"];
	    }
	}

}

