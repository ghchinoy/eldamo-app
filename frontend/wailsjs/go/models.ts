export namespace app {
	
	export class AssistantResponse {
	    answer: string;
	    citations: db.WordEntry[];
	
	    static createFrom(source: any = {}) {
	        return new AssistantResponse(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.answer = source["answer"];
	        this.citations = this.convertValues(source["citations"], db.WordEntry);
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
	export class NotificationEvent {
	    level: string;
	    category?: string;
	    message: string;
	    timestamp: string;
	
	    static createFrom(source: any = {}) {
	        return new NotificationEvent(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.level = source["level"];
	        this.category = source["category"];
	        this.message = source["message"];
	        this.timestamp = source["timestamp"];
	    }
	}
	export class DiagnosticsBundle {
	    app_version: string;
	    os: string;
	    arch: string;
	    generated_at: string;
	    log_path: string;
	    log_level: string;
	    db_info: db.DBInfo;
	    gemini_model: string;
	    api_key_installed: boolean;
	    history: NotificationEvent[];
	    recent_logs: string[];
	    report: string;
	
	    static createFrom(source: any = {}) {
	        return new DiagnosticsBundle(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.app_version = source["app_version"];
	        this.os = source["os"];
	        this.arch = source["arch"];
	        this.generated_at = source["generated_at"];
	        this.log_path = source["log_path"];
	        this.log_level = source["log_level"];
	        this.db_info = this.convertValues(source["db_info"], db.DBInfo);
	        this.gemini_model = source["gemini_model"];
	        this.api_key_installed = source["api_key_installed"];
	        this.history = this.convertValues(source["history"], NotificationEvent);
	        this.recent_logs = source["recent_logs"];
	        this.report = source["report"];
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

}

export namespace db {
	
	export class WordEntry {
	    page_id: number;
	    v: string;
	    l: string;
	    speech: string;
	    gloss: string;
	    cat: string;
	    mark: string;
	    stem: string;
	    from_v: string;
	    tengwar: string;
	    orthography: string;
	    parent_page_id?: number;
	    notes_clean: string;
	    notes_raw: string;
	
	    static createFrom(source: any = {}) {
	        return new WordEntry(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.page_id = source["page_id"];
	        this.v = source["v"];
	        this.l = source["l"];
	        this.speech = source["speech"];
	        this.gloss = source["gloss"];
	        this.cat = source["cat"];
	        this.mark = source["mark"];
	        this.stem = source["stem"];
	        this.from_v = source["from_v"];
	        this.tengwar = source["tengwar"];
	        this.orthography = source["orthography"];
	        this.parent_page_id = source["parent_page_id"];
	        this.notes_clean = source["notes_clean"];
	        this.notes_raw = source["notes_raw"];
	    }
	}
	export class BrowseResult {
	    entries: WordEntry[];
	    total_count: number;
	    page: number;
	    page_size: number;
	
	    static createFrom(source: any = {}) {
	        return new BrowseResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.entries = this.convertValues(source["entries"], WordEntry);
	        this.total_count = source["total_count"];
	        this.page = source["page"];
	        this.page_size = source["page_size"];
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
	export class Category {
	    id: string;
	    group_id: string;
	    group_label: string;
	    num: string;
	    label: string;
	    word_count: number;
	
	    static createFrom(source: any = {}) {
	        return new Category(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.group_id = source["group_id"];
	        this.group_label = source["group_label"];
	        this.num = source["num"];
	        this.label = source["label"];
	        this.word_count = source["word_count"];
	    }
	}
	export class CategoryGroup {
	    group_id: string;
	    group_label: string;
	    categories: Category[];
	
	    static createFrom(source: any = {}) {
	        return new CategoryGroup(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.group_id = source["group_id"];
	        this.group_label = source["group_label"];
	        this.categories = this.convertValues(source["categories"], Category);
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
	export class CitationBundle {
	    page_id: number;
	    eldamo_url: string;
	    cite_tolkien_url?: string;
	    dataset_version: string;
	    markdown: string;
	    plain: string;
	    bibtex: string;
	
	    static createFrom(source: any = {}) {
	        return new CitationBundle(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.page_id = source["page_id"];
	        this.eldamo_url = source["eldamo_url"];
	        this.cite_tolkien_url = source["cite_tolkien_url"];
	        this.dataset_version = source["dataset_version"];
	        this.markdown = source["markdown"];
	        this.plain = source["plain"];
	        this.bibtex = source["bibtex"];
	    }
	}
	export class CognateMatrixRow {
	    page_id: number;
	    v: string;
	    l: string;
	    lang_name: string;
	    era: string;
	    speech: string;
	    gloss: string;
	    mark?: string;
	    relation_kind: string;
	
	    static createFrom(source: any = {}) {
	        return new CognateMatrixRow(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.page_id = source["page_id"];
	        this.v = source["v"];
	        this.l = source["l"];
	        this.lang_name = source["lang_name"];
	        this.era = source["era"];
	        this.speech = source["speech"];
	        this.gloss = source["gloss"];
	        this.mark = source["mark"];
	        this.relation_kind = source["relation_kind"];
	    }
	}
	export class CognateMatrix {
	    focus_entry: WordEntry;
	    shared_root?: string;
	    rows: CognateMatrixRow[];
	
	    static createFrom(source: any = {}) {
	        return new CognateMatrix(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.focus_entry = this.convertValues(source["focus_entry"], WordEntry);
	        this.shared_root = source["shared_root"];
	        this.rows = this.convertValues(source["rows"], CognateMatrixRow);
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
	
	export class DBInfo {
	    exists: boolean;
	    path: string;
	    word_count: number;
	    language_count: number;
	    embedding_model: string;
	    size_bytes: number;
	    dataset_version: string;
	    dataset_sha256: string;
	    built_at: string;
	
	    static createFrom(source: any = {}) {
	        return new DBInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.exists = source["exists"];
	        this.path = source["path"];
	        this.word_count = source["word_count"];
	        this.language_count = source["language_count"];
	        this.embedding_model = source["embedding_model"];
	        this.size_bytes = source["size_bytes"];
	        this.dataset_version = source["dataset_version"];
	        this.dataset_sha256 = source["dataset_sha256"];
	        this.built_at = source["built_at"];
	    }
	}
	export class SourceDefinition {
	    prefix: string;
	    name: string;
	    source_type?: string;
	    cite?: string;
	    notes_clean?: string;
	    eldamo_url?: string;
	
	    static createFrom(source: any = {}) {
	        return new SourceDefinition(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.prefix = source["prefix"];
	        this.name = source["name"];
	        this.source_type = source["source_type"];
	        this.cite = source["cite"];
	        this.notes_clean = source["notes_clean"];
	        this.eldamo_url = source["eldamo_url"];
	    }
	}
	export class WordSoundChange {
	    deriv_source_v?: string;
	    start_stage?: string;
	    rule_lang: string;
	    rule_from?: string;
	    rule_to: string;
	    result_stage: string;
	    step_order: number;
	    ref_source?: string;
	    rule_page_id?: number;
	    rule_title?: string;
	
	    static createFrom(source: any = {}) {
	        return new WordSoundChange(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.deriv_source_v = source["deriv_source_v"];
	        this.start_stage = source["start_stage"];
	        this.rule_lang = source["rule_lang"];
	        this.rule_from = source["rule_from"];
	        this.rule_to = source["rule_to"];
	        this.result_stage = source["result_stage"];
	        this.step_order = source["step_order"];
	        this.ref_source = source["ref_source"];
	        this.rule_page_id = source["rule_page_id"];
	        this.rule_title = source["rule_title"];
	    }
	}
	export class WordRelation {
	    rel_type: string;
	    target_v: string;
	    target_lang: string;
	    mark?: string;
	    resolved_page_id?: number;
	    resolved_gloss?: string;
	
	    static createFrom(source: any = {}) {
	        return new WordRelation(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.rel_type = source["rel_type"];
	        this.target_v = source["target_v"];
	        this.target_lang = source["target_lang"];
	        this.mark = source["mark"];
	        this.resolved_page_id = source["resolved_page_id"];
	        this.resolved_gloss = source["resolved_gloss"];
	    }
	}
	export class WordInflection {
	    form: string;
	    surface_v: string;
	    ref_source?: string;
	    gloss?: string;
	    variant?: string;
	
	    static createFrom(source: any = {}) {
	        return new WordInflection(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.form = source["form"];
	        this.surface_v = source["surface_v"];
	        this.ref_source = source["ref_source"];
	        this.gloss = source["gloss"];
	        this.variant = source["variant"];
	    }
	}
	export class WordElement {
	    element_v: string;
	    element_lang: string;
	    form?: string;
	    mark?: string;
	    position: number;
	    resolved_page_id?: number;
	    resolved_gloss?: string;
	
	    static createFrom(source: any = {}) {
	        return new WordElement(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.element_v = source["element_v"];
	        this.element_lang = source["element_lang"];
	        this.form = source["form"];
	        this.mark = source["mark"];
	        this.position = source["position"];
	        this.resolved_page_id = source["resolved_page_id"];
	        this.resolved_gloss = source["resolved_gloss"];
	    }
	}
	export class WordCognate {
	    cognate_v: string;
	    cognate_lang?: string;
	    ref_source?: string;
	    resolved_page_id?: number;
	
	    static createFrom(source: any = {}) {
	        return new WordCognate(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.cognate_v = source["cognate_v"];
	        this.cognate_lang = source["cognate_lang"];
	        this.ref_source = source["ref_source"];
	        this.resolved_page_id = source["resolved_page_id"];
	    }
	}
	export class WordDerivation {
	    source_v: string;
	    source_lang?: string;
	    ref_source?: string;
	    resolved_page_id?: number;
	
	    static createFrom(source: any = {}) {
	        return new WordDerivation(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.source_v = source["source_v"];
	        this.source_lang = source["source_lang"];
	        this.ref_source = source["ref_source"];
	        this.resolved_page_id = source["resolved_page_id"];
	    }
	}
	export class WordRef {
	    source: string;
	    v: string;
	    gloss: string;
	
	    static createFrom(source: any = {}) {
	        return new WordRef(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.source = source["source"];
	        this.v = source["v"];
	        this.gloss = source["gloss"];
	    }
	}
	export class FullEntryDetail {
	    entry: WordEntry;
	    refs: WordRef[];
	    derivations: WordDerivation[];
	    cognates: WordCognate[];
	    children: WordEntry[];
	    elements?: WordElement[];
	    used_in_compounds?: WordEntry[];
	    used_in_count?: number;
	    inflections?: WordInflection[];
	    relations?: WordRelation[];
	    sound_changes?: WordSoundChange[];
	    source_defs?: Record<string, SourceDefinition>;
	    eldamo_url?: string;
	
	    static createFrom(source: any = {}) {
	        return new FullEntryDetail(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.entry = this.convertValues(source["entry"], WordEntry);
	        this.refs = this.convertValues(source["refs"], WordRef);
	        this.derivations = this.convertValues(source["derivations"], WordDerivation);
	        this.cognates = this.convertValues(source["cognates"], WordCognate);
	        this.children = this.convertValues(source["children"], WordEntry);
	        this.elements = this.convertValues(source["elements"], WordElement);
	        this.used_in_compounds = this.convertValues(source["used_in_compounds"], WordEntry);
	        this.used_in_count = source["used_in_count"];
	        this.inflections = this.convertValues(source["inflections"], WordInflection);
	        this.relations = this.convertValues(source["relations"], WordRelation);
	        this.sound_changes = this.convertValues(source["sound_changes"], WordSoundChange);
	        this.source_defs = this.convertValues(source["source_defs"], SourceDefinition, true);
	        this.eldamo_url = source["eldamo_url"];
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
	export class LanguageMeta {
	    id: string;
	    name: string;
	    era: string;
	    display_order: number;
	
	    static createFrom(source: any = {}) {
	        return new LanguageMeta(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.era = source["era"];
	        this.display_order = source["display_order"];
	    }
	}
	export class PhoneticRuleSummary {
	    rule_page_id: number;
	    lang: string;
	    title: string;
	    rule_from: string;
	    rule_to: string;
	    example_count: number;
	
	    static createFrom(source: any = {}) {
	        return new PhoneticRuleSummary(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.rule_page_id = source["rule_page_id"];
	        this.lang = source["lang"];
	        this.title = source["title"];
	        this.rule_from = source["rule_from"];
	        this.rule_to = source["rule_to"];
	        this.example_count = source["example_count"];
	    }
	}
	export class SearchResult {
	    entry: WordEntry;
	    score: number;
	
	    static createFrom(source: any = {}) {
	        return new SearchResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.entry = this.convertValues(source["entry"], WordEntry);
	        this.score = source["score"];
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
	export class SoundLawExample {
	    entry: WordEntry;
	    deriv_source_v?: string;
	    start_stage?: string;
	    result_stage: string;
	    rule_from?: string;
	    rule_to: string;
	    ref_source?: string;
	
	    static createFrom(source: any = {}) {
	        return new SoundLawExample(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.entry = this.convertValues(source["entry"], WordEntry);
	        this.deriv_source_v = source["deriv_source_v"];
	        this.start_stage = source["start_stage"];
	        this.result_stage = source["result_stage"];
	        this.rule_from = source["rule_from"];
	        this.rule_to = source["rule_to"];
	        this.ref_source = source["ref_source"];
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
	export class SoundLawExamplesResult {
	    rule?: PhoneticRuleSummary;
	    examples: SoundLawExample[];
	    total_count: number;
	    page: number;
	    page_size: number;
	
	    static createFrom(source: any = {}) {
	        return new SoundLawExamplesResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.rule = this.convertValues(source["rule"], PhoneticRuleSummary);
	        this.examples = this.convertValues(source["examples"], SoundLawExample);
	        this.total_count = source["total_count"];
	        this.page = source["page"];
	        this.page_size = source["page_size"];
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
	
	export class SourceMeta {
	    source: string;
	    word_count: number;
	
	    static createFrom(source: any = {}) {
	        return new SourceMeta(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.source = source["source"];
	        this.word_count = source["word_count"];
	    }
	}
	
	
	
	
	
	
	

}

export namespace prosody {
	
	export class Syllable {
	    onset: string;
	    nucleus: string;
	    coda: string;
	    text: string;
	    weight: string;
	    is_diphthong: boolean;
	    is_stressed: boolean;
	
	    static createFrom(source: any = {}) {
	        return new Syllable(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.onset = source["onset"];
	        this.nucleus = source["nucleus"];
	        this.coda = source["coda"];
	        this.text = source["text"];
	        this.weight = source["weight"];
	        this.is_diphthong = source["is_diphthong"];
	        this.is_stressed = source["is_stressed"];
	    }
	}
	export class ComponentAnalysis {
	    component: string;
	    syllables: Syllable[];
	    stress_index: number;
	    formatted: string;
	    ipa: string;
	
	    static createFrom(source: any = {}) {
	        return new ComponentAnalysis(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.component = source["component"];
	        this.syllables = this.convertValues(source["syllables"], Syllable);
	        this.stress_index = source["stress_index"];
	        this.formatted = source["formatted"];
	        this.ipa = source["ipa"];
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
	
	export class WordAnalysis {
	    word: string;
	    lang: string;
	    lang_group: string;
	    supported: boolean;
	    formatted: string;
	    ipa: string;
	    components: ComponentAnalysis[];
	
	    static createFrom(source: any = {}) {
	        return new WordAnalysis(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.word = source["word"];
	        this.lang = source["lang"];
	        this.lang_group = source["lang_group"];
	        this.supported = source["supported"];
	        this.formatted = source["formatted"];
	        this.ipa = source["ipa"];
	        this.components = this.convertValues(source["components"], ComponentAnalysis);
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

}

