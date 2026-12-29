import { LitElement, html, css } from "lit";
import { customElement, state } from "lit/decorators.js";
import { LustrousShortcutController } from "@ghchinoy/lustrous-lit/theme";
import "@ghchinoy/lustrous-lit/components/lustrous-banner";
import "@ghchinoy/lustrous-lit/components/lustrous-box";
import "@ghchinoy/lustrous-lit/components/lustrous-button";
import "@ghchinoy/lustrous-lit/components/lustrous-flex";
import "@ghchinoy/lustrous-lit/components/lustrous-spinner";
import "@ghchinoy/lustrous-lit/components/lustrous-text";
import { showSnack } from "@ghchinoy/lustrous-lit/components/lustrous-snackbar";
import {
  invokeApi,
  onDBProgress,
  onAppNotification,
  onAppActivity,
  onOpenAbout,
  onOpenConfig,
  onOpenNotifications,
  loadAIEnabled,
  loadApiKey,
  hasVectorEmbeddings,
  BrowseResult,
  CognateMatrix,
  DBInfo,
  FullEntryDetail,
  ProgressEvent,
  NotificationEvent,
  CategoryGroup,
  PhoneticRuleSummary,
  SoundLawExample,
  SoundLawExamplesResult,
  SourceMeta,
} from "../api";
import "./header";
import "./sidebar";
import "./right-rail";
import "./notification-drawer";
import { addRecentEntry, EldamoSidebar } from "./sidebar";
import "./search-bar";
import "./browse-bar";
import "./domain-bar";
import "./concordance-bar";
import "./transliterator-bar";
import "./chat-bar";
import "./settings-view";
import "./result-card";
import "./about-modal";
import "./cognate-matrix-modal";
import "./welcome-modal";
import "./status-footer";
import { SearchResult, WordEntry } from "./result-card";

@customElement("eldamo-app")
export class EldamoApp extends LitElement {
  @state() private viewMode: "search" | "browse" | "domain" | "concordance" | "transliterator" | "chat" | "settings" = "search";
  @state() private settingsTab: "appearance" | "database" | "apikey" = "appearance";
  @state() private sidebarCollapsed = false;

  // Search state
  @state() private searchResults: SearchResult[] = [];
  @state() private currentQuery = "star";
  @state() private searchLang = "";
  @state() private searchEra = "";
  @state() private searchReliability = "";
  @state() private searchMode: "fts" | "vector" = "fts";
  @state() private minSimilarity = 0.45;
  private lastVectorQuery = "";
  private lastVectorLimit = 0;
  private lastVectorRawResults: SearchResult[] = [];

  // Browse state
  @state() private browseEntries: WordEntry[] = [];
  @state() private browseTotal = 0;
  @state() private browsePage = 1;
  @state() private browseLetter = "ALL";
  @state() private browseLang = "";
  @state() private browseEra = "";
  @state() private browseReliability = "";

  // Domain state
  @state() private categoryGroups: CategoryGroup[] = [];
  @state() private selectedGroupID = "";
  @state() private selectedCategoryID = "";
  @state() private domainEntries: WordEntry[] = [];

  // Concordance & Sound-Law Explorer state
  @state() private sourcesList: SourceMeta[] = [];
  @state() private concordanceMode: "root" | "source" | "sound-laws" = "root";
  @state() private concordanceRoot = "KAL";
  @state() private concordanceSource = "PE17";
  @state() private concordanceEntries: WordEntry[] = [];
  @state() private phoneticRules: PhoneticRuleSummary[] = [];
  @state() private soundLawLang = "q";
  @state() private soundLawQuery = "";
  @state() private selectedSoundLawID = 0;
  @state() private soundLawExamples: SoundLawExample[] = [];

  // Common & DB state
  @state() private languages: Array<{ id: string; name: string; era?: string }> = [];
  @state() private selectedDetail: FullEntryDetail | null = null;
  @state() private railOpen = false;
  @state() private detailLoading = false;
  @state() private cognateMatrixOpen = false;
  @state() private cognateMatrixLoading = false;
  @state() private cognateMatrix: CognateMatrix | null = null;
  @state() private notificationsOpen = false;
  @state() private notificationEvents: NotificationEvent[] = [];
  @state() private hasUnreadNotifications = false;
  @state() private aboutOpen = false;
  @state() private welcomeOpen = false;
  @state() private loading = false;
  @state() private dbMissing = false;
  @state() private aiEnabled = true;
  @state() private hasApiKey = false;

  // Live DB progress state
  @state() private dbInfo: DBInfo = {
    exists: false,
    path: "",
    word_count: 0,
    language_count: 0,
    embedding_model: "",
    size_bytes: 0,
  };
  @state() private inProgress = false;
  @state() private progressPercent = 0;
  @state() private progressStatusText = "";

  private unbindProgress: (() => void) | null = null;
  private unbindNotification: (() => void) | null = null;
  private unbindActivity: (() => void) | null = null;
  private unbindOpenAbout: (() => void) | null = null;
  private unbindOpenConfig: (() => void) | null = null;
  private unbindOpenNotifications: (() => void) | null = null;
  private searchSeq = 0;
  private browseSeq = 0;
  private domainSeq = 0;
  private concordanceSeq = 0;
  private detailSeq = 0;

  protected readonly toggleSidebarShortcut = new LustrousShortcutController(this, {
    id: "eldamo.toggleSidebar",
    keys: "Mod+B",
    onTrigger: () => this.handleToggleSidebar(),
  });

  protected readonly openSettingsShortcut = new LustrousShortcutController(this, {
    id: "eldamo.openSettings",
    keys: "Mod+,",
    onTrigger: () => {
      this.viewMode = "settings";
    },
  });

  protected readonly toggleNotificationsShortcut = new LustrousShortcutController(this, {
    id: "eldamo.toggleNotifications",
    keys: "Mod+Shift+L",
    onTrigger: () => this.handleToggleNotifications(),
  });

  static styles = css`
    :host {
      display: block;
      height: 100vh;
      overflow: hidden;
      background-color: var(--lustrous-color-background);
      color: var(--lustrous-color-on-background);
    }

    .app-shell {
      display: flex;
      height: 100vh;
      overflow: hidden;
    }

    .sidebar-column {
      height: 100%;
      flex-shrink: 0;
    }

    .sidebar-column.hidden {
      display: none;
    }

    .main-column {
      display: flex;
      flex-direction: column;
      flex: 1;
      min-width: 0;
      height: 100vh;
      overflow: hidden;
    }

    .main-scroll {
      flex: 1;
      min-height: 0;
      overflow-y: auto;
      max-width: 1000px;
      width: 100%;
      margin-inline: auto;
      padding-block: var(--lustrous-space-2xl) var(--lustrous-space-4xl);
      padding-inline: var(--lustrous-space-2xl);
      box-sizing: border-box;
    }

    .main-scroll.chat-mode {
      overflow: hidden;
      display: flex;
      flex-direction: column;
      padding-block: var(--lustrous-space-l);
      padding-inline: var(--lustrous-space-2xl);
    }

    .main-scroll.chat-mode main {
      flex: 1;
      min-height: 0;
      display: flex;
      flex-direction: column;
    }

    .main-scroll.chat-mode eldamo-chat-bar {
      flex: 1;
      min-height: 0;
    }

    .sticky-top {
      position: sticky;
      top: 0;
      z-index: 40;
      background-color: var(--lustrous-color-background);
      padding-block: var(--lustrous-space-s);
      border-bottom: 1px solid var(--lustrous-color-outline-variant);
      margin-bottom: var(--lustrous-space-2xl);
    }

    .db-banner {
      display: block;
      margin-bottom: var(--lustrous-space-2xl);
    }

    .loader-center {
      display: flex;
      justify-content: center;
      padding-block: var(--lustrous-space-3xl);
    }

    .results-grid {
      display: flex;
      flex-direction: column;
      gap: var(--lustrous-space-m);
    }

    .sound-law-item {
      display: flex;
      flex-direction: column;
      gap: var(--lustrous-space-xs);
    }

    .sound-shift-strip {
      display: inline-flex;
      align-items: center;
      gap: var(--lustrous-space-s);
      flex-wrap: wrap;
      padding-inline: var(--lustrous-space-s);
      font-size: 0.78rem;
      color: var(--lustrous-color-on-surface-variant);
    }

    .sound-shift-stage {
      font-family: var(--lustrous-font-code);
      color: var(--eldamo-gold-bright);
    }

    .no-results {
      text-align: center;
      padding: var(--lustrous-space-4xl);
      background-color: var(--lustrous-color-surface);
      border-radius: var(--lustrous-radius-m);
      border: 1px solid var(--lustrous-color-outline-variant);
    }
  `;

  async firstUpdated() {
    this.aiEnabled = loadAIEnabled();
    this.hasApiKey = Boolean((await loadApiKey()).trim());

    try {
      if (localStorage.getItem("eldamo_hide_welcome") !== "true") {
        this.welcomeOpen = true;
      }
    } catch {
      // ignore storage errors
    }

    await this.fetchDBInfo();
    await this.loadLanguages();
    await this.loadCategories();
    await this.loadSources();
    await this.loadNotificationHistory();

    if (this.dbInfo.exists) {
      this.executeSearch(this.currentQuery, "", "fts");
    }

    this.unbindProgress = onDBProgress((evt: ProgressEvent) => {
      this.inProgress = !evt.completed && evt.stage !== "error";
      this.progressPercent = evt.percent;
      this.progressStatusText = evt.status_text;

      if (evt.stage === "error") {
        const msg = evt.error ? `${evt.status_text}: ${evt.error}` : evt.status_text;
        this.showToast("error", msg);
      }

      if (evt.completed) {
        this.showToast("info", "Database successfully installed!");
        this.fetchDBInfo();
        this.loadLanguages();
        this.executeSearch(this.currentQuery, "", "fts");
      }
    });

    this.unbindNotification = onAppNotification((evt: NotificationEvent) => {
      this.showToast(evt.level, evt.message);
      this.prependNotificationEvent(evt);
    });

    this.unbindActivity = onAppActivity((evt: NotificationEvent) => {
      this.prependNotificationEvent(evt);
    });

    this.unbindOpenAbout = onOpenAbout(() => {
      this.aboutOpen = true;
    });

    this.unbindOpenConfig = onOpenConfig(() => {
      this.viewMode = "settings";
    });

    this.unbindOpenNotifications = onOpenNotifications(() => {
      this.openNotificationsDrawer();
    });
  }

  disconnectedCallback() {
    super.disconnectedCallback();
    if (this.unbindProgress) this.unbindProgress();
    if (this.unbindNotification) this.unbindNotification();
    if (this.unbindActivity) this.unbindActivity();
    if (this.unbindOpenAbout) this.unbindOpenAbout();
    if (this.unbindOpenConfig) this.unbindOpenConfig();
    if (this.unbindOpenNotifications) this.unbindOpenNotifications();
  }

  private async loadNotificationHistory() {
    try {
      const history = await invokeApi<NotificationEvent[]>("get_notification_history");
      this.notificationEvents = Array.isArray(history) ? history : [];
    } catch (e) {
      console.warn("Error loading notification history:", e);
    }
  }

  private prependNotificationEvent(evt: NotificationEvent) {
    this.notificationEvents = [evt, ...this.notificationEvents].slice(0, 50);
    if (!this.notificationsOpen && (evt.level === "warning" || evt.level === "error")) {
      this.hasUnreadNotifications = true;
    }
  }

  private openNotificationsDrawer() {
    this.railOpen = false;
    this.notificationsOpen = true;
    this.hasUnreadNotifications = false;
    this.loadNotificationHistory();
  }

  private handleToggleNotifications() {
    if (this.notificationsOpen) {
      this.notificationsOpen = false;
    } else {
      this.openNotificationsDrawer();
    }
  }

  private showToast(level: string, message: string) {
    const variant =
      level === "error" ? "error" : level === "warning" ? "warning" : "positive";
    showSnack(message, { variant, duration: 4500 });
  }

  private async fetchDBInfo() {
    try {
      this.dbInfo = await invokeApi<DBInfo>("get_db_info");
      this.dbMissing = !this.dbInfo.exists;
    } catch (e) {
      console.warn("Error fetching DB info:", e);
      this.dbMissing = true;
    }
  }

  private async loadLanguages() {
    try {
      const langs = await invokeApi<Array<{ id: string; name: string }>>("get_languages");
      this.languages = Array.isArray(langs) ? langs : [];
      this.dbMissing = false;
    } catch (e: unknown) {
      console.warn("Language loading error:", e);
      if (typeof e === "string" && e.includes("Database not loaded")) {
        this.dbMissing = true;
      }
    }
  }

  private async loadCategories() {
    try {
      const groups = await invokeApi<CategoryGroup[]>("get_category_tree");
      this.categoryGroups = Array.isArray(groups) ? groups : [];
      if (this.categoryGroups.length > 0) {
        this.selectedGroupID = this.categoryGroups[0].group_id;
        if (this.categoryGroups[0].categories.length > 0) {
          this.selectedCategoryID = this.categoryGroups[0].categories[0].id;
        }
      }
    } catch (e) {
      console.warn("Error loading category tree:", e);
    }
  }

  private async loadSources() {
    try {
      const sources = await invokeApi<SourceMeta[]>("get_sources_list");
      this.sourcesList = Array.isArray(sources) ? sources : [];
    } catch (e) {
      console.warn("Error loading sources list:", e);
    }
  }

  private handleModeChange(e: CustomEvent<{ mode: "search" | "browse" | "domain" | "concordance" | "transliterator" | "chat" | "settings" }>) {
    const mode = e.detail.mode;
    this.viewMode = mode;
    if (mode === "browse" && this.browseEntries.length === 0) {
      this.executeBrowse(this.browseLetter, this.browseLang, 1);
    } else if (mode === "domain" && this.domainEntries.length === 0 && this.selectedCategoryID) {
      this.executeDomainBrowse(this.selectedCategoryID);
    } else if (mode === "concordance" && this.concordanceEntries.length === 0) {
      this.executeConcordance("root", "KAL");
    }
  }

  private async loadPhoneticRules(lang = this.soundLawLang, query = this.soundLawQuery) {
    try {
      const rules = await invokeApi<PhoneticRuleSummary[]>("list_phonetic_rules", {
        lang: lang || null,
        query: query || null,
        limit: 150,
      });
      this.phoneticRules = Array.isArray(rules) ? rules : [];
      if (this.phoneticRules.length > 0) {
        const stillValid = this.phoneticRules.some((r) => r.rule_page_id === this.selectedSoundLawID);
        if (!stillValid) {
          this.selectedSoundLawID = this.phoneticRules[0].rule_page_id;
        }
        if (this.concordanceMode === "sound-laws") {
          this.executeSoundLawExamples(this.selectedSoundLawID);
        }
      } else {
        this.selectedSoundLawID = 0;
        this.soundLawExamples = [];
      }
    } catch (e) {
      console.warn("Error loading phonetic rules:", e);
    }
  }

  private async executeSoundLawExamples(rulePageID: number) {
    if (!rulePageID) {
      this.soundLawExamples = [];
      return;
    }
    const seq = ++this.concordanceSeq;
    this.loading = true;
    this.soundLawExamples = [];
    try {
      const res = await invokeApi<SoundLawExamplesResult>("get_sound_law_examples", {
        rule_page_id: rulePageID,
        page: 1,
        page_size: 50,
      });
      if (seq !== this.concordanceSeq) return;
      this.soundLawExamples = Array.isArray(res?.examples) ? res.examples : [];
    } catch (e) {
      if (seq !== this.concordanceSeq) return;
      console.error("Sound-law examples error:", e);
    } finally {
      if (seq === this.concordanceSeq) {
        this.loading = false;
      }
    }
  }

  private handleSoundLawFilterChange(e: CustomEvent<{ lang: string; query: string }>) {
    this.soundLawLang = e.detail.lang;
    this.soundLawQuery = e.detail.query;
    this.loadPhoneticRules(this.soundLawLang, this.soundLawQuery);
  }

  private handleConcordanceChange(e: CustomEvent) {
    const { mode, query, rulePageID } = e.detail;
    this.concordanceMode = mode;
    if (mode === "sound-laws") {
      if (rulePageID) {
        this.selectedSoundLawID = rulePageID;
        this.executeSoundLawExamples(rulePageID);
      } else if (this.phoneticRules.length === 0) {
        this.loadPhoneticRules(this.soundLawLang, this.soundLawQuery);
      } else if (this.selectedSoundLawID) {
        this.executeSoundLawExamples(this.selectedSoundLawID);
      }
      return;
    }
    if (mode === "root") {
      this.concordanceRoot = query;
    } else {
      this.concordanceSource = query;
    }
    if (query) {
      this.executeConcordance(mode, query);
    }
  }

  private handleOpenConcordanceSource(e: CustomEvent<{ source: string }>) {
    const source = e.detail?.source;
    if (!source) return;
    this.viewMode = "concordance";
    this.concordanceMode = "source";
    this.concordanceSource = source;
    if (this.sourcesList.length === 0) {
      this.loadSources();
    }
    this.executeConcordance("source", source);
  }

  private async executeConcordance(mode: "root" | "source", query: string) {
    const seq = ++this.concordanceSeq;
    this.loading = true;
    this.concordanceEntries = [];
    try {
      const res: BrowseResult =
        mode === "root"
          ? await invokeApi("get_concordance", { root: query, page: 1, page_size: 50 })
          : await invokeApi("get_attestations_by_source", { source: query, page: 1, page_size: 50 });
      if (seq !== this.concordanceSeq) return;
      this.concordanceEntries = Array.isArray(res?.entries) ? res.entries : [];
    } catch (e) {
      if (seq !== this.concordanceSeq) return;
      console.error("Concordance query error:", e);
    } finally {
      if (seq === this.concordanceSeq) {
        this.loading = false;
      }
    }
  }

  private handleDomainChange(e: CustomEvent) {
    const { category_id, group_id } = e.detail;
    this.selectedCategoryID = category_id;
    this.selectedGroupID = group_id;
    if (category_id) {
      this.executeDomainBrowse(category_id);
    }
  }

  private async executeDomainBrowse(catID: string) {
    const seq = ++this.domainSeq;
    this.loading = true;
    this.domainEntries = [];
    try {
      const res: BrowseResult = await invokeApi("browse_by_category", { cat_id: catID, page: 1, page_size: 50 });
      if (seq !== this.domainSeq) return;
      this.domainEntries = Array.isArray(res?.entries) ? res.entries : [];
    } catch (e) {
      if (seq !== this.domainSeq) return;
      console.error("Domain browse error:", e);
    } finally {
      if (seq === this.domainSeq) {
        this.loading = false;
      }
    }
  }

  private async handleSearchChange(e: CustomEvent) {
    const { query, lang, era = "", reliability = "", mode, minSimilarity } = e.detail;
    this.currentQuery = query;
    this.searchLang = lang;
    this.searchEra = era;
    this.searchReliability = reliability;
    this.searchMode = mode;
    if (minSimilarity !== undefined) {
      this.minSimilarity = minSimilarity;
    }
    this.executeSearch(query, lang, mode, era, reliability);
  }

  private matchesStratigraphy(entry: WordEntry, era: string, reliability: string): boolean {
    const langMeta = this.languages.find((l) => l.id === entry.l);
    const entryEra = (langMeta?.era || "").toLowerCase();
    const mark = entry.mark || "";

    if (era && era !== "all" && entryEra !== era) {
      return false;
    }
    if (reliability === "attested") {
      if (entryEra === "neo") return false;
      if (mark.includes("!") || mark.includes("^") || mark.includes("*") || mark.includes("-")) return false;
    } else if (reliability === "no-neo") {
      if (entryEra === "neo" || mark.includes("!")) return false;
    } else if (reliability === "neo-reconstructed") {
      if (entryEra !== "neo" && !mark.includes("!") && !mark.includes("*") && !mark.includes("^")) return false;
    }
    return true;
  }

  private filterVectorResults(raw: SearchResult[], lang: string, era = this.searchEra, reliability = this.searchReliability): SearchResult[] {
    const filtered = raw.filter((r) => {
      if (lang && r.entry.l !== lang) return false;
      return this.matchesStratigraphy(r.entry, era, reliability);
    });
    // True cosine vector scores live in [0, 1]. If an API error caused a backend FTS BM25
    // fallback (scores > 1.0), keep the fallback results rather than dropping them.
    const isCosineScores = filtered.every((r) => r.score >= 0 && r.score <= 1.0001);
    return isCosineScores
      ? filtered.filter((r) => r.score >= this.minSimilarity)
      : filtered;
  }

  private async executeSearch(query: string, lang: string, mode: "fts" | "vector", era = this.searchEra, reliability = this.searchReliability) {
    const seq = ++this.searchSeq;
    const trimmed = query.trim();
    if (!trimmed) {
      this.searchResults = [];
      this.loading = false;
      return;
    }

    const canRunVector = mode === "vector" && this.aiEnabled && this.hasApiKey && hasVectorEmbeddings(this.dbInfo);
    const hasFilter = Boolean(lang || era || reliability);

    if (canRunVector) {
      const requestedLimit = hasFilter ? 150 : 50;
      if (this.lastVectorQuery === trimmed && this.lastVectorLimit >= requestedLimit && this.lastVectorRawResults.length > 0) {
        this.searchResults = this.filterVectorResults(this.lastVectorRawResults, lang, era, reliability);
        this.loading = false;
        return;
      }
    }

    this.loading = true;
    this.searchResults = [];
    try {
      if (!canRunVector) {
        const res = await invokeApi<SearchResult[]>("search_fts_filtered", {
          query: trimmed,
          lang: lang || null,
          speech: null,
          era: era || null,
          reliability: reliability || null,
          limit: 30,
        });
        if (seq !== this.searchSeq) return;
        this.searchResults = Array.isArray(res) ? res : [];
      } else {
        const requestedLimit = hasFilter ? 150 : 50;
        const rawResults = await invokeApi<SearchResult[]>("search_vector_query", {
          query: trimmed,
          limit: requestedLimit,
        });
        if (seq !== this.searchSeq) return;
        const list = Array.isArray(rawResults) ? rawResults : [];
        this.lastVectorQuery = trimmed;
        this.lastVectorLimit = requestedLimit;
        this.lastVectorRawResults = list;
        this.searchResults = this.filterVectorResults(list, lang, era, reliability);
      }
      this.dbMissing = false;
    } catch (e: unknown) {
      if (seq !== this.searchSeq) return;
      console.error("Search error:", e);
      this.searchResults = [];
      if (typeof e === "string" && e.includes("Database not loaded")) {
        this.dbMissing = true;
      }
    } finally {
      if (seq === this.searchSeq) {
        this.loading = false;
      }
    }
  }

  private async handleBrowseChange(e: CustomEvent) {
    const { letter, lang, era = "", reliability = "", page } = e.detail;
    this.browseLetter = letter;
    this.browseLang = lang;
    this.browseEra = era;
    this.browseReliability = reliability;
    this.browsePage = page;
    this.executeBrowse(letter, lang, page, era, reliability);
  }

  private async executeBrowse(letter: string, lang: string, page: number, era = this.browseEra, reliability = this.browseReliability) {
    const seq = ++this.browseSeq;
    this.loading = true;
    try {
      const res: BrowseResult = await invokeApi("browse_words_filtered", {
        letter: letter === "ALL" ? null : letter,
        lang: lang || null,
        era: era || null,
        reliability: reliability || null,
        page,
        page_size: 50,
      });
      if (seq !== this.browseSeq) return;
      this.browseEntries = Array.isArray(res?.entries) ? res.entries : [];
      this.browseTotal = res?.total_count ?? 0;
      this.browsePage = res?.page ?? page;
      this.dbMissing = false;
    } catch (e: unknown) {
      if (seq !== this.browseSeq) return;
      console.error("Browse error:", e);
      if (typeof e === "string" && e.includes("Database not loaded")) {
        this.dbMissing = true;
      }
    } finally {
      if (seq === this.browseSeq) {
        this.loading = false;
      }
    }
  }

  private handleToggleSidebar() {
    this.sidebarCollapsed = !this.sidebarCollapsed;
  }

  private handleOpenAISettings() {
    this.viewMode = "settings";
    this.settingsTab = "apikey";
  }

  private handleOpenDBSettings() {
    this.viewMode = "settings";
    this.settingsTab = "database";
  }

  private handleAIConfigChanged(e: CustomEvent<{ aiEnabled: boolean; hasApiKey: boolean }>) {
    this.aiEnabled = e.detail.aiEnabled;
    this.hasApiKey = e.detail.hasApiKey;
    if (!this.aiEnabled) {
      if (this.searchMode === "vector") {
        this.searchMode = "fts";
      }
      if (this.viewMode === "chat") {
        this.viewMode = "search";
      }
    }
  }

  private async handleOpenCognateMatrix(e: CustomEvent<{ page_id: number }>) {
    const pageID = e.detail?.page_id;
    if (!pageID) return;
    this.cognateMatrixOpen = true;
    this.cognateMatrixLoading = true;
    this.cognateMatrix = null;
    try {
      const matrix = await invokeApi<CognateMatrix | null>("get_cognate_matrix", { page_id: pageID });
      this.cognateMatrix = matrix;
    } catch (err) {
      console.error("Error fetching cognate matrix:", err);
    } finally {
      this.cognateMatrixLoading = false;
    }
  }

  private async handleSelectEntry(e: CustomEvent) {
    const { page_id } = e.detail;
    const seq = ++this.detailSeq;
    this.notificationsOpen = false;
    this.detailLoading = true;
    this.railOpen = true;
    try {
      const detail = await invokeApi<FullEntryDetail | null>("get_entry", { page_id });
      if (seq !== this.detailSeq) return;
      this.selectedDetail = detail;
      if (this.selectedDetail?.entry) {
        addRecentEntry(this.selectedDetail.entry);
        const sidebar = this.shadowRoot?.querySelector("eldamo-sidebar") as EldamoSidebar | null;
        if (sidebar) {
          sidebar.refreshHistory();
        }
      }
    } catch (err) {
      if (seq !== this.detailSeq) return;
      console.error("Error fetching entry detail:", err);
    } finally {
      if (seq === this.detailSeq) {
        this.detailLoading = false;
      }
    }
  }

  render() {
    const viewTitleMap: Record<string, string> = {
      search: "Lexicon Search",
      browse: "Browse A–Z",
      domain: "Semantic Domains",
      concordance: "Source Concordance",
      transliterator: "Tengwar Transliterator",
      chat: "Lexicon Assistant",
      settings: "Settings",
    };

    const showStickyControls =
      this.viewMode === "search" ||
      this.viewMode === "browse" ||
      this.viewMode === "domain" ||
      this.viewMode === "concordance";

    return html`
      <div class="app-shell">
        <div class="sidebar-column ${this.sidebarCollapsed ? "hidden" : ""}">
          <eldamo-sidebar
            .viewMode=${this.viewMode}
            .collapsed=${this.sidebarCollapsed}
            .aiEnabled=${this.aiEnabled}
            .hasApiKey=${this.hasApiKey}
            @mode-change=${this.handleModeChange}
            @toggle-sidebar=${this.handleToggleSidebar}
            @open-settings=${() => (this.viewMode = "settings")}
            @open-about=${() => (this.aboutOpen = true)}
            @select-entry=${this.handleSelectEntry}
          ></eldamo-sidebar>
        </div>

        <div class="main-column">
          <eldamo-header
            .viewTitle=${viewTitleMap[this.viewMode] || "Mithlond Reader"}
            .sidebarCollapsed=${this.sidebarCollapsed}
            .hasUnreadNotifications=${this.hasUnreadNotifications}
            @toggle-sidebar=${this.handleToggleSidebar}
            @open-notifications=${this.handleToggleNotifications}
          ></eldamo-header>

          <div class="main-scroll ${this.viewMode === "chat" ? "chat-mode" : ""}">
            ${showStickyControls
              ? html`
                  <div class="sticky-top">
                    ${this.viewMode === "search"
                      ? html`
                          <eldamo-search-bar
                            .query=${this.currentQuery}
                            .selectedLanguage=${this.searchLang}
                            .selectedEra=${this.searchEra}
                            .selectedReliability=${this.searchReliability}
                            .searchMode=${this.searchMode}
                            .minSimilarity=${this.minSimilarity}
                            .languages=${this.languages}
                            .aiEnabled=${this.aiEnabled}
                            .hasApiKey=${this.hasApiKey}
                            .hasVectors=${hasVectorEmbeddings(this.dbInfo)}
                            @search-change=${this.handleSearchChange}
                            @open-ai-settings=${this.handleOpenAISettings}
                            @open-db-settings=${this.handleOpenDBSettings}
                          ></eldamo-search-bar>
                        `
                      : this.viewMode === "browse"
                      ? html`
                          <eldamo-browse-bar
                            .selectedLetter=${this.browseLetter}
                            .selectedLanguage=${this.browseLang}
                            .selectedEra=${this.browseEra}
                            .selectedReliability=${this.browseReliability}
                            .currentPage=${this.browsePage}
                            .totalCount=${this.browseTotal}
                            .languages=${this.languages}
                            @browse-change=${this.handleBrowseChange}
                          ></eldamo-browse-bar>
                        `
                      : this.viewMode === "domain"
                      ? html`
                          <eldamo-domain-bar
                            .categoryGroups=${this.categoryGroups}
                            .selectedGroupID=${this.selectedGroupID}
                            .selectedCategoryID=${this.selectedCategoryID}
                            @domain-change=${this.handleDomainChange}
                          ></eldamo-domain-bar>
                        `
                      : html`
                          <eldamo-concordance-bar
                            .sources=${this.sourcesList}
                            .phoneticRules=${this.phoneticRules}
                            .languages=${this.languages}
                            .mode=${this.concordanceMode}
                            .rootQuery=${this.concordanceRoot}
                            .selectedSource=${this.concordanceSource}
                            .soundLawLang=${this.soundLawLang}
                            .soundLawQuery=${this.soundLawQuery}
                            .selectedSoundLawID=${this.selectedSoundLawID}
                            @concordance-change=${this.handleConcordanceChange}
                            @sound-law-filter-change=${this.handleSoundLawFilterChange}
                            @select-entry=${this.handleSelectEntry}
                          ></eldamo-concordance-bar>
                        `}
                  </div>
                `
              : ""}

            ${this.dbMissing
              ? html`
                  <lustrous-banner
                    class="db-banner"
                    variant="warning"
                    icon="warning"
                    heading="Eldamo Database Not Found"
                    description="Choose the compact offline/non-AI database (~15 MB), the full AI vector database (~114 MB), or build locally from XML."
                    primary-action="Settings & DB"
                    @lustrous-action=${this.handleOpenDBSettings}
                  ></lustrous-banner>
                `
              : ""}

            <main>
              ${this.loading
                ? html`
                    <div class="loader-center">
                      <lustrous-spinner label="Loading lexicon results"></lustrous-spinner>
                    </div>
                  `
                : ""}

              ${!this.loading && this.viewMode === "search" && this.searchResults.length > 0
                ? html`
                    <div class="results-grid">
                      ${this.searchResults.map(
                        (r) => html`
                          <eldamo-result-card
                            .result=${r}
                            .showScore=${this.searchMode === "vector" &&
                            this.aiEnabled &&
                            this.hasApiKey &&
                            hasVectorEmbeddings(this.dbInfo) &&
                            r.score <= 1.0001}
                            @select-entry=${this.handleSelectEntry}
                          ></eldamo-result-card>
                        `
                      )}
                    </div>
                  `
                : ""}

              ${!this.loading && this.viewMode === "browse" && this.browseEntries.length > 0
                ? html`
                    <div class="results-grid">
                      ${this.browseEntries.map(
                        (entry) => html`
                          <eldamo-result-card
                            .result=${{ entry, score: 0 }}
                            .showScore=${false}
                            @select-entry=${this.handleSelectEntry}
                          ></eldamo-result-card>
                        `
                      )}
                    </div>
                  `
                : ""}

              ${!this.loading && this.viewMode === "domain" && this.domainEntries.length > 0
                ? html`
                    <div class="results-grid">
                      ${this.domainEntries.map(
                        (entry) => html`
                          <eldamo-result-card
                            .result=${{ entry, score: 0 }}
                            .showScore=${false}
                            @select-entry=${this.handleSelectEntry}
                          ></eldamo-result-card>
                        `
                      )}
                    </div>
                  `
                : ""}

              ${!this.loading && this.viewMode === "concordance" && this.concordanceMode !== "sound-laws" && this.concordanceEntries.length > 0
                ? html`
                    <div class="results-grid">
                      ${this.concordanceEntries.map(
                        (entry) => html`
                          <eldamo-result-card
                            .result=${{ entry, score: 0 }}
                            .showScore=${false}
                            @select-entry=${this.handleSelectEntry}
                          ></eldamo-result-card>
                        `
                      )}
                    </div>
                  `
                : ""}

              ${!this.loading && this.viewMode === "concordance" && this.concordanceMode === "sound-laws" && this.soundLawExamples.length > 0
                ? html`
                    <div class="results-grid">
                      ${this.soundLawExamples.map(
                        (ex) => html`
                          <div class="sound-law-item">
                            <div class="sound-shift-strip">
                              <span class="sound-shift-stage">
                                ${ex.start_stage ? `${ex.start_stage} → ` : ""}${ex.result_stage}
                              </span>
                              <span>
                                (${ex.rule_from ? `${ex.rule_from} → ${ex.rule_to}` : ex.rule_to})
                              </span>
                              ${ex.ref_source ? html`<span>[${ex.ref_source}]</span>` : ""}
                            </div>
                            <eldamo-result-card
                              .result=${{ entry: ex.entry, score: 0 }}
                              .showScore=${false}
                              @select-entry=${this.handleSelectEntry}
                            ></eldamo-result-card>
                          </div>
                        `
                      )}
                    </div>
                  `
                : ""}

              ${this.viewMode === "transliterator"
                ? html`<eldamo-transliterator-bar></eldamo-transliterator-bar>`
                : ""}

              ${this.viewMode === "chat"
                ? html`
                    <eldamo-chat-bar
                      .hasApiKey=${this.hasApiKey}
                      @select-entry=${this.handleSelectEntry}
                    ></eldamo-chat-bar>
                  `
                : ""}

              ${this.viewMode === "settings"
                ? html`
                    <eldamo-settings-view
                      .activeTab=${this.settingsTab}
                      .dbInfo=${this.dbInfo}
                      .dbStatus=${this.dbMissing
                        ? "No database loaded"
                        : `${this.dbInfo.path || "dist/eldamo.db"} loaded (${this.dbInfo.word_count.toLocaleString()} entries)`}
                      .inProgress=${this.inProgress}
                      .progressPercent=${this.progressPercent}
                      .statusText=${this.progressStatusText}
                      @ai-config-changed=${this.handleAIConfigChanged}
                    ></eldamo-settings-view>
                  `
                : ""}

              ${!this.loading &&
              ((this.viewMode === "search" && this.searchResults.length === 0 && this.currentQuery) ||
                (this.viewMode === "browse" && this.browseEntries.length === 0) ||
                (this.viewMode === "domain" && this.domainEntries.length === 0) ||
                (this.viewMode === "concordance" &&
                  ((this.concordanceMode !== "sound-laws" && this.concordanceEntries.length === 0) ||
                    (this.concordanceMode === "sound-laws" && this.soundLawExamples.length === 0)))) &&
              !this.dbMissing
                ? (() => {
                    const filteredByThreshold =
                      this.viewMode === "search" &&
                      this.searchMode === "vector" &&
                      this.lastVectorQuery === this.currentQuery.trim() &&
                      this.lastVectorRawResults.length > 0 &&
                      this.minSimilarity > 0;
                    const bestPct = filteredByThreshold
                      ? Math.round((this.lastVectorRawResults[0]?.score ?? 0) * 100)
                      : 0;
                    return html`
                      <div class="no-results">
                        ${filteredByThreshold
                          ? html`
                              <lustrous-flex direction="column" align="center" gap="m">
                                <lustrous-text variant="body-medium" muted>
                                  Found ${this.lastVectorRawResults.length} semantic matches (best match: ${bestPct}%),
                                  all below your ${Math.round(this.minSimilarity * 100)}% minimum threshold.
                                </lustrous-text>
                                <lustrous-button
                                  size="s"
                                  variant="tonal"
                                  @click=${() => {
                                    this.minSimilarity = 0;
                                    this.searchResults = this.filterVectorResults(this.lastVectorRawResults, this.searchLang);
                                  }}
                                >
                                  Show All Matches
                                </lustrous-button>
                              </lustrous-flex>
                            `
                          : html`
                              <lustrous-text variant="body-medium" muted>
                                No Elvish entries found for current filter.
                              </lustrous-text>
                            `}
                      </div>
                    `;
                  })()
                : ""}
            </main>
          </div>

          <eldamo-status-footer
            .dbExists=${this.dbInfo.exists}
            .dbPath=${this.dbInfo.path}
            .wordCount=${this.dbInfo.word_count}
            .embeddingModel=${this.dbInfo.embedding_model}
            .inProgress=${this.inProgress}
            .progressPercent=${this.progressPercent}
            .statusText=${this.progressStatusText}
            .aiEnabled=${this.aiEnabled}
            .hasApiKey=${this.hasApiKey}
            @open-settings=${this.handleOpenDBSettings}
            @open-ai-settings=${this.handleOpenAISettings}
          ></eldamo-status-footer>
        </div>

        <eldamo-right-rail
          .detail=${this.selectedDetail}
          .open=${this.railOpen}
          .loading=${this.detailLoading}
          @select-entry=${this.handleSelectEntry}
          @open-concordance-source=${this.handleOpenConcordanceSource}
          @open-cognate-matrix=${this.handleOpenCognateMatrix}
          @close-rail=${() => (this.railOpen = false)}
        ></eldamo-right-rail>

        <eldamo-notification-drawer
          .open=${this.notificationsOpen}
          .events=${this.notificationEvents}
          @close-drawer=${() => (this.notificationsOpen = false)}
          @history-cleared=${() => {
            this.notificationEvents = [];
            this.hasUnreadNotifications = false;
          }}
        ></eldamo-notification-drawer>
      </div>

      <eldamo-about-modal
        .open=${this.aboutOpen}
        @open-welcome=${() => (this.welcomeOpen = true)}
        @open-db-settings=${this.handleOpenDBSettings}
        @modal-closed=${() => (this.aboutOpen = false)}
      ></eldamo-about-modal>

      <eldamo-cognate-matrix-modal
        .open=${this.cognateMatrixOpen}
        .loading=${this.cognateMatrixLoading}
        .matrix=${this.cognateMatrix}
        @select-entry=${this.handleSelectEntry}
        @close-cognate-matrix=${() => (this.cognateMatrixOpen = false)}
      ></eldamo-cognate-matrix-modal>

      <eldamo-welcome-modal
        .open=${this.welcomeOpen}
        .dbExists=${this.dbInfo.exists}
        .dbPath=${this.dbInfo.path}
        .wordCount=${this.dbInfo.word_count}
        @open-downloader=${this.handleOpenDBSettings}
        @open-ai-settings=${this.handleOpenAISettings}
        @modal-closed=${() => (this.welcomeOpen = false)}
      ></eldamo-welcome-modal>
    `;
  }
}
