import { WordEntry } from "./components/result-card";

export const isTauri = typeof window !== "undefined" && "__TAURI_INTERNALS__" in window;
export const isWails = () =>
  typeof window !== "undefined" &&
  Boolean((window as any).go?.app?.App || (window as any).go?.main?.App);

/** Opens an external https:// URL in the user's system browser (Wails WKWebView ignores target="_blank"). */
export function openExternalUrl(url: string): void {
  const trimmed = (url || "").trim();
  if (!trimmed.startsWith("https://") && !trimmed.startsWith("http://")) {
    return;
  }
  const win = window as any;
  if (win.runtime?.BrowserOpenURL) {
    win.runtime.BrowserOpenURL(trimmed);
    return;
  }
  window.open(trimmed, "_blank", "noopener,noreferrer");
}

export interface ProsodySyllable {
  onset: string;
  nucleus: string;
  coda: string;
  text: string;
  weight: "Light" | "Heavy" | "Superheavy";
  is_diphthong: boolean;
  is_stressed: boolean;
}

export interface ProsodyComponent {
  component: string;
  syllables: ProsodySyllable[];
  stress_index: number;
  formatted: string;
  ipa: string;
}

export interface ProsodyWordAnalysis {
  word: string;
  lang: string;
  lang_group: string;
  supported: boolean;
  formatted: string;
  ipa: string;
  components: ProsodyComponent[];
}

export interface WordElement {
  element_v: string;
  element_lang: string;
  form?: string;
  mark?: string;
  position: number;
  resolved_page_id?: number;
  resolved_gloss?: string;
}

export interface WordInflection {
  form: string;
  surface_v: string;
  ref_source?: string;
  gloss?: string;
  variant?: string;
}

export interface WordRelation {
  rel_type: "deprecated" | "combine" | "related" | "see" | string;
  target_v: string;
  target_lang: string;
  mark?: string;
  resolved_page_id?: number;
  resolved_gloss?: string;
}

export interface CognateMatrixRow {
  page_id: number;
  v: string;
  l: string;
  lang_name: string;
  era: string;
  speech: string;
  gloss: string;
  mark?: string;
  relation_kind: string;
}

export interface CognateMatrix {
  focus_entry: WordEntry;
  shared_root?: string;
  rows: CognateMatrixRow[];
}

export interface WordSoundChange {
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
}

export interface PhoneticRuleSummary {
  rule_page_id: number;
  lang: string;
  title: string;
  rule_from: string;
  rule_to: string;
  example_count: number;
}

export interface SoundLawExample {
  entry: WordEntry;
  deriv_source_v?: string;
  start_stage?: string;
  result_stage: string;
  rule_from?: string;
  rule_to: string;
  ref_source?: string;
}

export interface SoundLawExamplesResult {
  rule?: PhoneticRuleSummary;
  examples: SoundLawExample[];
  total_count: number;
  page: number;
  page_size: number;
}

export interface SourceDefinition {
  prefix: string;
  name: string;
  source_type?: string;
  cite?: string;
  notes_clean?: string;
  eldamo_url?: string;
}

export interface CitationBundle {
  page_id: number;
  eldamo_url: string;
  cite_tolkien_url?: string;
  dataset_version: string;
  markdown: string;
  plain: string;
  bibtex: string;
}

export interface FullEntryDetail {
  entry: WordEntry;
  refs: Array<{ source: string; v: string; gloss: string }>;
  derivations: Array<{ source_v: string; source_lang?: string; ref_source?: string; resolved_page_id?: number }>;
  cognates: Array<{ cognate_v: string; cognate_lang?: string; ref_source?: string; resolved_page_id?: number }>;
  children: Array<WordEntry>;
  elements?: WordElement[];
  used_in_compounds?: WordEntry[];
  used_in_count?: number;
  inflections?: WordInflection[];
  relations?: WordRelation[];
  sound_changes?: WordSoundChange[];
  source_defs?: Record<string, SourceDefinition>;
  eldamo_url?: string;
}

export interface Category {
  id: string;
  group_id: string;
  group_label: string;
  num: string;
  label: string;
  word_count: number;
}

export interface CategoryGroup {
  group_id: string;
  group_label: string;
  categories: Category[];
}

export interface SourceMeta {
  source: string;
  word_count: number;
}

export interface BrowseResult {
  entries: WordEntry[];
  total_count: number;
  page: number;
  page_size: number;
}

export interface NotificationEvent {
  level: "info" | "warning" | "error";
  category?: string;
  message: string;
  timestamp: string;
}

export interface DiagnosticsBundle {
  app_version: string;
  os: string;
  arch: string;
  generated_at: string;
  log_path: string;
  log_level: string;
  db_info: DBInfo;
  gemini_model: string;
  api_key_installed: boolean;
  history: NotificationEvent[];
  recent_logs: string[];
  report: string;
}

export function onAppNotification(callback: (event: NotificationEvent) => void): () => void {
  const win = window as any;
  if (win.runtime?.EventsOn) {
    win.runtime.EventsOn("app_notification", callback);
    return () => win.runtime?.EventsOff("app_notification", callback);
  }
  return () => {};
}

export function onAppActivity(callback: (event: NotificationEvent) => void): () => void {
  const win = window as any;
  if (win.runtime?.EventsOn) {
    win.runtime.EventsOn("app_activity", callback);
    return () => win.runtime?.EventsOff("app_activity", callback);
  }
  return () => {};
}

export interface ProgressEvent {
  stage: string;
  status_text: string;
  percent: number;
  completed: boolean;
  error?: string;
}

export interface DBInfo {
  exists: boolean;
  path: string;
  word_count: number;
  language_count: number;
  embedding_model: string;
  size_bytes: number;
  dataset_version?: string;
  dataset_sha256?: string;
  built_at?: string;
}

export interface UpdateCheckResult {
  checked_at: string;
  current_app_version: string;
  latest_app_version?: string;
  app_update_available: boolean;
  app_release_url?: string;
  current_dataset_version?: string;
  current_dataset_sha256?: string;
  latest_dataset_version?: string;
  latest_dataset_sha256?: string;
  dataset_update_available: boolean;
  app_check_error?: string;
  dataset_check_error?: string;
}

export function onDBProgress(callback: (event: ProgressEvent) => void): () => void {
  const win = window as any;
  if (win.runtime?.EventsOn) {
    win.runtime.EventsOn("db_progress", callback);
    return () => win.runtime?.EventsOff("db_progress", callback);
  }
  return () => {};
}

export function onOpenAbout(callback: () => void): () => void {
  const win = window as any;
  if (win.runtime?.EventsOn) {
    win.runtime.EventsOn("menu_open_about", callback);
    return () => win.runtime?.EventsOff("menu_open_about", callback);
  }
  return () => {};
}

export function onOpenConfig(callback: () => void): () => void {
  const win = window as any;
  if (win.runtime?.EventsOn) {
    win.runtime.EventsOn("menu_open_config", callback);
    return () => win.runtime?.EventsOff("menu_open_config", callback);
  }
  return () => {};
}

export interface AssistantStreamEvent {
  turn_id: string;
  type: "delta" | "tool_start" | "tool_done" | "done" | "cancelled" | "error";
  delta?: string;
  text?: string;
  tool_name?: string;
  tools_used?: string[];
  citations?: WordEntry[];
  error?: string;
}

export function onAssistantStream(callback: (event: AssistantStreamEvent) => void): () => void {
  const win = window as any;
  if (win.runtime?.EventsOn) {
    win.runtime.EventsOn("assistant_stream", callback);
    return () => win.runtime?.EventsOff("assistant_stream", callback);
  }
  return () => {};
}

export function onOpenNotifications(callback: () => void): () => void {
  const win = window as any;
  if (win.runtime?.EventsOn) {
    win.runtime.EventsOn("menu_open_notifications", callback);
    return () => win.runtime?.EventsOff("menu_open_notifications", callback);
  }
  return () => {};
}

export async function invokeApi<T>(cmd: string, args?: Record<string, unknown>): Promise<T> {
  const win = window as any;
  const app = win.go?.app?.App || win.go?.main?.App;

  if (app) {
    if (cmd === "get_db_info") {
      return (await app.GetDBInfo()) as T;
    }
    if (cmd === "start_download_db") {
      return (await app.StartDownloadDB(args?.url ?? null)) as T;
    }
    if (cmd === "start_build_local_db") {
      return (await app.StartBuildLocalDB(args?.generate_vectors ?? false)) as T;
    }
    if (cmd === "search_fts") {
      return (await app.SearchFTS(args?.query, args?.lang ?? null, args?.speech ?? null, args?.limit ?? null)) as T;
    }
    if (cmd === "search_fts_filtered") {
      return (await app.SearchFTSFiltered(
        args?.query,
        args?.lang ?? null,
        args?.speech ?? null,
        args?.era ?? null,
        args?.reliability ?? null,
        args?.limit ?? null
      )) as T;
    }
    if (cmd === "search_vector_query") {
      return (await app.SearchVectorQuery(args?.query, args?.limit ?? null)) as T;
    }
    if (cmd === "search_vector") {
      return (await app.SearchVector(args?.query_vector, args?.limit ?? null)) as T;
    }
    if (cmd === "browse_words") {
      return (await app.BrowseWords(args?.letter ?? null, args?.lang ?? null, args?.page ?? null, args?.page_size ?? args?.pageSize ?? null)) as T;
    }
    if (cmd === "browse_words_filtered") {
      return (await app.BrowseWordsFiltered(
        args?.letter ?? null,
        args?.lang ?? null,
        args?.era ?? null,
        args?.reliability ?? null,
        args?.page ?? null,
        args?.page_size ?? args?.pageSize ?? null
      )) as T;
    }
    if (cmd === "get_cognate_matrix") {
      const pid = Number(args?.page_id ?? args?.pageId);
      return (await app.GetCognateMatrix(pid)) as T;
    }
    if (cmd === "get_entry_citations") {
      const pid = Number(args?.page_id ?? args?.pageId);
      return (await app.GetEntryCitations(pid)) as T;
    }
    if (cmd === "get_source_definitions") {
      return (await app.GetSourceDefinitions()) as T;
    }
    if (cmd === "list_phonetic_rules") {
      return (await app.ListPhoneticRules(args?.lang ?? null, args?.query ?? null, args?.limit ?? null)) as T;
    }
    if (cmd === "get_sound_law_examples") {
      const pid = Number(args?.rule_page_id ?? args?.rulePageId);
      return (await app.GetSoundLawExamples(pid, args?.page ?? null, args?.page_size ?? args?.pageSize ?? null)) as T;
    }
    if (cmd === "get_entry") {
      const pid = Number(args?.page_id ?? args?.pageId);
      return (await app.GetEntry(pid)) as T;
    }
    if (cmd === "get_compounds_by_element") {
      return (await app.GetCompoundsByElement(
        args?.element_v ?? args?.elementV ?? "",
        args?.lang ?? null,
        args?.page ?? null,
        args?.page_size ?? args?.pageSize ?? null
      )) as T;
    }
    if (cmd === "analyze_prosody") {
      return (await app.AnalyzeProsody(args?.text ?? "", args?.lang ?? "")) as T;
    }
    if (cmd === "get_category_tree") {
      return (await app.GetCategoryTree()) as T;
    }
    if (cmd === "browse_by_category") {
      return (await app.BrowseByCategory(args?.cat_id ?? args?.catId, args?.page ?? null, args?.page_size ?? args?.pageSize ?? null)) as T;
    }
    if (cmd === "get_sources_list") {
      return (await app.GetSourcesList()) as T;
    }
    if (cmd === "get_concordance") {
      return (await app.GetConcordance(args?.root, args?.page ?? null, args?.page_size ?? args?.pageSize ?? null)) as T;
    }
    if (cmd === "get_attestations_by_source") {
      return (await app.GetAttestationsBySource(args?.source, args?.page ?? null, args?.page_size ?? args?.pageSize ?? null)) as T;
    }
    if (cmd === "get_languages") {
      return (await app.GetLanguages()) as T;
    }
    if (cmd === "set_api_key") {
      return (await app.SetAPIKey(args?.key)) as T;
    }
    if (cmd === "get_api_key") {
      return (await app.GetAPIKey()) as T;
    }
    if (cmd === "set_gemini_model") {
      return (await app.SetGeminiModel(args?.model)) as T;
    }
    if (cmd === "get_gemini_model") {
      return (await app.GetGeminiModel()) as T;
    }
    if (cmd === "get_app_version") {
      return (await app.GetAppVersion()) as T;
    }
    if (cmd === "check_for_updates") {
      return (await app.CheckForUpdates()) as T;
    }
    if (cmd === "ask_assistant") {
      return (await app.AskAssistant(args?.prompt)) as T;
    }
    if (cmd === "start_assistant_turn") {
      return (await app.StartAssistantTurn(args?.prompt)) as T;
    }
    if (cmd === "cancel_assistant_turn") {
      return (await app.CancelAssistantTurn()) as T;
    }
    if (cmd === "reset_assistant_session") {
      return (await app.ResetAssistantSession()) as T;
    }
    if (cmd === "get_notification_history") {
      return (await app.GetNotificationHistory()) as T;
    }
    if (cmd === "clear_notification_history") {
      return (await app.ClearNotificationHistory()) as T;
    }
    if (cmd === "export_diagnostics") {
      return (await app.ExportDiagnostics()) as T;
    }
  }

  console.warn(`[Web Dev Mode] IPC not active. Using mock fallback for '${cmd}'.`);
  return getMockResponse<T>(cmd, args);
}

export const DB_DOWNLOAD_URLS = {
  fts: "https://github.com/ghchinoy/eldamo-app/releases/latest/download/eldamo-db-fts.zip",
  vectors: "https://github.com/ghchinoy/eldamo-app/releases/latest/download/eldamo-db.zip",
} as const;

export type DBVariant = keyof typeof DB_DOWNLOAD_URLS;

const AI_ENABLED_KEY = "eldamo_ai_enabled";

export function loadAIEnabled(): boolean {
  try {
    const raw = localStorage.getItem(AI_ENABLED_KEY);
    return raw === null ? true : raw === "true";
  } catch {
    return true;
  }
}

export function saveAIEnabled(enabled: boolean): void {
  try {
    localStorage.setItem(AI_ENABLED_KEY, enabled ? "true" : "false");
  } catch (e) {
    console.error("Failed to save AI preference to localStorage:", e);
  }
}

export function hasVectorEmbeddings(info?: DBInfo | null): boolean {
  return Boolean(info?.exists && info.embedding_model && info.embedding_model !== "none");
}

export function saveApiKey(key: string): void {
  const trimmed = key.trim();
  try {
    localStorage.setItem("eldamo_gemini_key", trimmed);
  } catch (e) {
    console.error("Failed to save API key to localStorage:", e);
  }
  if (isTauri || isWails()) {
    invokeApi("set_api_key", { key: trimmed }).catch((err) => console.error("Error saving API key in IPC:", err));
  }
}

export async function loadApiKey(): Promise<string> {
  let key = "";
  if (isTauri || isWails()) {
    try {
      const savedKey = await invokeApi<string | null>("get_api_key");
      if (savedKey) key = savedKey;
    } catch (e) {
      console.warn("Could not read API key from IPC storage:", e);
    }
  }
  if (!key) {
    try {
      key = localStorage.getItem("eldamo_gemini_key") || "";
    } catch (e) {
      // ignore
    }
  }
  return key;
}

export function saveGeminiModel(model: string): void {
  const trimmed = model.trim();
  try {
    localStorage.setItem("eldamo_gemini_model", trimmed);
  } catch (e) {
    console.error("Failed to save Gemini model to localStorage:", e);
  }
  if (isTauri || isWails()) {
    invokeApi("set_gemini_model", { model: trimmed }).catch((err) => console.error("Error saving Gemini model in IPC:", err));
  }
}

export async function loadGeminiModel(): Promise<string> {
  let model = "";
  if (isTauri || isWails()) {
    try {
      const savedModel = await invokeApi<string | null>("get_gemini_model");
      if (savedModel) model = savedModel;
    } catch (e) {
      console.warn("Could not read Gemini model from IPC storage:", e);
    }
  }
  if (!model) {
    try {
      model = localStorage.getItem("eldamo_gemini_model") || "";
    } catch (e) {
      // ignore
    }
  }
  return model || "gemini-helium";
}

function getMockResponse<T>(cmd: string, _args?: Record<string, unknown>): T {
  if (cmd === "get_category_tree") {
    return [
      {
        group_id: "PW",
        group_label: "Physical World",
        categories: [
          { id: "PW_ST", group_id: "PW", group_label: "Physical World", num: "1.1", label: "Star", word_count: 42 },
          { id: "PW_LT", group_id: "PW", group_label: "Physical World", num: "1.2", label: "Light", word_count: 58 },
        ],
      },
    ] as unknown as T;
  }
  if (cmd === "browse_by_category") {
    return {
      entries: [
        {
          page_id: 1825557517,
          v: "elen",
          l: "q",
          speech: "n",
          gloss: "star",
          cat: "PW_ST",
          mark: "",
          stem: "elen-",
          from_v: "EL",
          tengwar: "",
          orthography: "elen",
          notes_clean: "Quenya word for star.",
          notes_raw: "",
        },
      ],
      total_count: 1,
      page: 1,
      page_size: 50,
    } as unknown as T;
  }
  if (cmd === "get_db_info") {
    return {
      exists: true,
      path: "dist/eldamo.db",
      word_count: 35994,
      language_count: 48,
      embedding_model: "gemini-embedding-2",
      size_bytes: 157286400,
      dataset_version: "0.8.14",
      dataset_sha256: "4e561d4dfc15919d300adcb3ef8cb93298cb0b6fe0291f8fd1bef93abeea7979",
      built_at: "2026-12-24T15:13:45Z",
    } as unknown as T;
  }
  if (cmd === "get_app_version") {
    return "0.3.3" as unknown as T;
  }
  if (cmd === "check_for_updates") {
    return {
      checked_at: new Date().toISOString(),
      current_app_version: "0.3.2",
      latest_app_version: "0.3.2",
      app_update_available: false,
      app_release_url: "https://github.com/ghchinoy/eldamo-app/releases/latest",
      current_dataset_version: "0.8.14",
      latest_dataset_version: "0.8.14",
      dataset_update_available: false,
    } as unknown as T;
  }
  if (cmd === "get_gemini_model") {
    return "gemini-helium" as unknown as T;
  }
  if (cmd === "get_notification_history") {
    return [
      {
        level: "info",
        category: "database",
        message: "Loaded Eldamo database (35,994 words, dataset v0.8.14)",
        timestamp: "12:00:00",
      },
    ] as unknown as T;
  }
  if (cmd === "clear_notification_history") {
    return undefined as unknown as T;
  }
  if (cmd === "cancel_assistant_turn" || cmd === "reset_assistant_session") {
    return undefined as unknown as T;
  }
  if (cmd === "start_assistant_turn") {
    return `mock-turn-${Date.now()}` as unknown as T;
  }
  if (cmd === "export_diagnostics") {
    return {
      app_version: getMockResponse<string>("get_app_version"),
      os: "web",
      arch: "dev",
      generated_at: new Date().toISOString(),
      log_path: "(web dev mode)",
      log_level: "info",
      db_info: {
        exists: true,
        path: "dist/eldamo.db",
        word_count: 35994,
        language_count: 48,
        embedding_model: "gemini-embedding-2",
        size_bytes: 157286400,
        dataset_version: "0.8.14",
      },
      gemini_model: "gemini-helium",
      api_key_installed: false,
      history: [],
      recent_logs: [],
      report: "Mithlond Reader for Eldamo Diagnostics (Web Dev Mode)",
    } as unknown as T;
  }
  if (cmd === "get_languages") {
    return [
      { id: "q", name: "Quenya" },
      { id: "s", name: "Sindarin" },
      { id: "p", name: "Primitive Elvish" },
      { id: "ad", name: "Adûnaic" },
      { id: "n", name: "Noldorin" },
    ] as unknown as T;
  }
  if (cmd === "browse_words") {
    return {
      entries: [
        {
          page_id: 1825557517,
          v: "aew",
          l: "s",
          speech: "n",
          gloss: "small bird",
          cat: "",
          mark: "",
          stem: "",
          from_v: "",
          tengwar: "",
          orthography: "",
          notes_clean: "Sindarin word for small bird.",
          notes_raw: "",
        },
        {
          page_id: 2800476029,
          v: "alda",
          l: "q",
          speech: "n",
          gloss: "tree",
          cat: "",
          mark: "",
          stem: "ald-",
          from_v: "",
          tengwar: "",
          orthography: "",
          notes_clean: "Quenya word for tree.",
          notes_raw: "",
        },
      ],
      total_count: 2,
      page: 1,
      page_size: 50,
    } as unknown as T;
  }
  if (cmd === "search_fts" || cmd === "search_vector") {
    return [
      {
        entry: {
          page_id: 1825557517,
          v: "elen",
          l: "q",
          speech: "n",
          gloss: "star",
          cat: "PW_ST",
          mark: "",
          stem: "elen-",
          from_v: "EL",
          tengwar: "",
          orthography: "elen",
          notes_clean: "Quenya word for star, derived from Primitive Elvish *elēnā under the root √EL. Famous from the greeting Elen síla lúmenn' omentielvo.",
          notes_raw: "<p>Quenya word for star derived from root EL.</p>",
        },
        score: 1.0,
      },
      {
        entry: {
          page_id: 2800476029,
          v: "êl",
          l: "s",
          speech: "n",
          gloss: "star",
          cat: "PW_ST",
          mark: "",
          stem: "el-",
          from_v: "EL",
          tengwar: "",
          orthography: "êl",
          notes_clean: "Sindarin word for star, plural elin, cognate with Quenya elen and used in compounds such as Elbereth and Elrond.",
          notes_raw: "",
        },
        score: 0.94,
      },
      {
        entry: {
          page_id: 2800476030,
          v: "gil",
          l: "s",
          speech: "n",
          gloss: "star, bright spark",
          cat: "PW_ST",
          mark: "",
          stem: "gil-",
          from_v: "GIL",
          tengwar: "",
          orthography: "gil",
          notes_clean: "Sindarin poetic word for star or silver spark, appearing in Gil-galad ('Star of Radiance') and Gilthoniel.",
          notes_raw: "",
        },
        score: 0.91,
      },
      {
        entry: {
          page_id: 2800476031,
          v: "tinwë",
          l: "q",
          speech: "n",
          gloss: "spark, gleam, small star",
          cat: "PW_ST",
          mark: "",
          stem: "tinw-",
          from_v: "TIN",
          tengwar: "",
          orthography: "tinwë",
          notes_clean: "Quenya noun meaning spark or glint of starlight, derived from √TIN 'sparkle, emit slender silver beams'.",
          notes_raw: "",
        },
        score: 0.87,
      },
    ] as unknown as T;
  }
  if (cmd === "get_entry") {
    return {
      entry: {
        page_id: 1825557517,
        v: "elen",
        l: "q",
        speech: "n",
        gloss: "star",
        cat: "PW_ST",
        mark: "",
        stem: "elen-",
        from_v: "EL",
        tengwar: "",
        orthography: "elen",
        notes_clean: "Quenya word for star, derived from Primitive Elvish *elēnā under the root √EL. Famous from Frodo's greeting Elen síla lúmenn' omentielvo ('a star shines on the hour of our meeting').",
        notes_raw: "<p>Quenya word for star derived from root EL.</p>",
      },
      refs: [
        { source: "LotR/0080", v: "elen", gloss: "star" },
        { source: "PE17/067", v: "elen", gloss: "star" },
        { source: "PE17/152", v: "eleni", gloss: "stars (pl.)" },
        { source: "WJ/362", v: "elen", gloss: "star" },
        { source: "Let/382", v: "elen", gloss: "star" },
      ],
      derivations: [{ source_v: "EL", source_lang: "p", ref_source: "WJ/362" }],
      cognates: [{ cognate_v: "êl", cognate_lang: "s", ref_source: "WJ/362" }],
      children: [
        {
          page_id: 2800476040,
          v: "elenath",
          l: "s",
          speech: "n",
          gloss: "all the stars, starry host",
          cat: "PW_ST",
          mark: "",
          stem: "",
          from_v: "EL",
          tengwar: "",
          orthography: "elenath",
          notes_clean: "",
          notes_raw: "",
        },
        {
          page_id: 2800476041,
          v: "elendil",
          l: "q",
          speech: "n",
          gloss: "star-lover, Elf-friend",
          cat: "PW_ST",
          mark: "",
          stem: "",
          from_v: "EL",
          tengwar: "",
          orthography: "elendil",
          notes_clean: "",
          notes_raw: "",
        },
      ],
    } as unknown as T;
  }
  return [] as unknown as T;
}
