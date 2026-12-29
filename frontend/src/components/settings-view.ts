import { LitElement, html, css } from "lit";
import { customElement, property, state } from "lit/decorators.js";
import "@ghchinoy/lustrous-lit/components/lustrous-badge";
import "@ghchinoy/lustrous-lit/components/lustrous-button";
import "@ghchinoy/lustrous-lit/components/lustrous-flex";
import "@ghchinoy/lustrous-lit/components/lustrous-grid";
import "@ghchinoy/lustrous-lit/components/lustrous-icon-button";
import "@ghchinoy/lustrous-lit/components/lustrous-link";
import "@ghchinoy/lustrous-lit/components/lustrous-progress-bar";
import "@ghchinoy/lustrous-lit/components/lustrous-radio-group";
import "@ghchinoy/lustrous-lit/components/lustrous-select";
import "@ghchinoy/lustrous-lit/components/lustrous-switch";
import "@ghchinoy/lustrous-lit/components/lustrous-tabs";
import "@ghchinoy/lustrous-lit/components/lustrous-text";
import "@ghchinoy/lustrous-lit/components/lustrous-text-input";
import { disableAutocorrectInRoot } from "../utils/disable-autocorrect";
import {
  invokeApi,
  loadApiKey,
  saveApiKey,
  loadGeminiModel,
  saveGeminiModel,
  loadAIEnabled,
  saveAIEnabled,
  hasVectorEmbeddings,
  DB_DOWNLOAD_URLS,
  DBVariant,
  DBInfo,
  openExternalUrl,
} from "../api";
import { getThemePreference, setThemePreference, ThemePreference } from "../services/theme";
import { getLearningMode, setLearningMode } from "../services/linguistics-guide";

@customElement("eldamo-settings-view")
export class EldamoSettingsView extends LitElement {
  @property({ type: String }) dbStatus = "Checking database status...";
  @property({ type: Object }) dbInfo?: DBInfo;
  @property({ type: Boolean }) inProgress = false;
  @property({ type: Number }) progressPercent = 0;
  @property({ type: String }) statusText = "";

  @property({ type: String }) activeTab: "appearance" | "database" | "apikey" = "appearance";
  @state() private themePref: ThemePreference = "auto";
  @state() private learningMode = false;
  @state() private aiEnabled = true;
  @state() private apiKey = "";
  @state() private showApiKey = false;
  @state() private savedHasKey = false;
  @state() private geminiModel = "gemini-helium";
  @state() private customModelText = "";
  @state() private downloadVariant: DBVariant = "fts";
  @state() private dbOption: "fts" | "vectors" = "fts";
  @state() private customDbUrl = "";
  @state() private savedNotice = "";

  static styles = css`
    :host {
      display: block;
    }

    .settings-shell {
      display: flex;
      flex-direction: column;
      gap: var(--lustrous-space-xl);
    }

    .card {
      background-color: var(--lustrous-color-surface);
      border: 1px solid var(--lustrous-color-outline-variant);
      border-radius: var(--lustrous-radius-m);
      padding: var(--lustrous-space-2xl);
      display: flex;
      flex-direction: column;
      gap: var(--lustrous-space-l);
    }

    .card-title {
      color: var(--eldamo-gold-bright);
    }

    .meta-block {
      display: flex;
      flex-direction: column;
      gap: var(--lustrous-space-xs);
      padding-top: var(--lustrous-space-m);
      border-top: 1px solid var(--lustrous-color-outline-variant);
    }

    .boundary-box {
      background-color: var(--lustrous-color-surface-container-low);
      border: 1px solid var(--lustrous-color-outline-variant);
      border-radius: var(--lustrous-radius-s);
      padding: var(--lustrous-space-l);
      display: flex;
      flex-direction: column;
      gap: var(--lustrous-space-xs);
    }

    .progress-label {
      color: var(--eldamo-gold-bright);
    }

    .code-inline {
      font-family: var(--lustrous-font-code);
      font-size: 0.75rem;
    }
  `;

  async connectedCallback() {
    super.connectedCallback();
    this.themePref = getThemePreference();
    this.learningMode = getLearningMode();
    this.aiEnabled = loadAIEnabled();
    this.apiKey = await loadApiKey();
    this.savedHasKey = Boolean(this.apiKey.trim());
    this.downloadVariant = this.aiEnabled ? "vectors" : "fts";
    this.dbOption = this.savedHasKey && this.aiEnabled ? "vectors" : "fts";
    const savedModel = await loadGeminiModel();
    if (savedModel === "gemini-helium" || savedModel === "gemini-3.5-flash-lite") {
      this.geminiModel = savedModel;
    } else if (savedModel) {
      this.geminiModel = "custom";
      this.customModelText = savedModel;
    } else {
      this.geminiModel = "gemini-helium";
    }
  }

  private emitAIConfigChanged() {
    this.dispatchEvent(
      new CustomEvent("ai-config-changed", {
        detail: {
          aiEnabled: this.aiEnabled,
          hasApiKey: this.savedHasKey,
        },
        bubbles: true,
        composed: true,
      })
    );
  }

  private handleTabChange(e: CustomEvent<{ value: string }>) {
    this.activeTab = e.detail.value as "appearance" | "database" | "apikey";
  }

  private handleThemeChange(pref: ThemePreference) {
    this.themePref = pref;
    setThemePreference(pref);
  }

  private handleLearningModeToggle(e: CustomEvent<{ checked: boolean }>) {
    this.learningMode = Boolean(e.detail?.checked);
    setLearningMode(this.learningMode);
  }

  private handleAIEnabledChange(e: CustomEvent<{ checked: boolean }>) {
    this.aiEnabled = e.detail.checked;
    saveAIEnabled(this.aiEnabled);
    this.emitAIConfigChanged();
  }

  private handleSaveAIConfig() {
    const trimmedKey = this.apiKey.trim();
    saveApiKey(trimmedKey);
    this.apiKey = trimmedKey;
    this.savedHasKey = Boolean(trimmedKey);
    const targetModel = this.geminiModel === "custom" ? this.customModelText.trim() : this.geminiModel;
    saveGeminiModel(targetModel || "gemini-helium");
    this.emitAIConfigChanged();
    this.showSavedNotice(trimmedKey ? "API key & model saved!" : "Settings saved (no API key set).");
  }

  private handleClearApiKey() {
    this.apiKey = "";
    saveApiKey("");
    this.savedHasKey = false;
    this.emitAIConfigChanged();
    this.showSavedNotice("Gemini API key cleared.");
  }

  private showSavedNotice(msg: string) {
    this.savedNotice = msg;
    setTimeout(() => {
      if (this.savedNotice === msg) {
        this.savedNotice = "";
      }
    }, 2800);
  }

  private handleDownloadDb() {
    const url = this.customDbUrl.trim() || DB_DOWNLOAD_URLS[this.downloadVariant];
    invokeApi("start_download_db", { url }).catch((err) => console.error("Download DB error:", err));
  }

  private handleBuildDb() {
    const generate_vectors = this.dbOption === "vectors";
    invokeApi("start_build_local_db", { generate_vectors }).catch((err) => console.error("Build DB error:", err));
  }

  protected updated() {
    disableAutocorrectInRoot(this.shadowRoot);
  }

  render() {
    const tabs = [
      { value: "appearance", label: "Appearance", icon: "palette" as const },
      { value: "database", label: "Database", icon: "database" as const },
      { value: "apikey", label: "AI & API Key", icon: "lock" as const },
    ];

    const modelOptions = [
      { value: "gemini-helium", label: "gemini-helium (High accuracy & grounding — Recommended)" },
      { value: "gemini-3.5-flash-lite", label: "gemini-3.5-flash-lite (Fastest & lowest cost — ~1.5s)" },
      { value: "custom", label: "Custom model ID..." },
    ];

    return html`
      <div class="settings-shell">
        <lustrous-tabs
          label="Settings sections"
          variant="pill"
          .tabs=${tabs}
          .value=${this.activeTab}
          @lustrous-change=${this.handleTabChange}
        ></lustrous-tabs>

        ${this.activeTab === "appearance"
          ? html`
              <div class="card">
                <lustrous-text class="card-title" variant="headline-small" heading="3">
                  Theme Preference
                </lustrous-text>
                <lustrous-text variant="body-small" muted block>
                  Choose the visual theme for Mithlond Reader. Neutral Material 3 palette adapts seamlessly between light and dark modes.
                </lustrous-text>

                <lustrous-flex align="center" gap="m" wrap="wrap">
                  <lustrous-button
                    variant=${this.themePref === "auto" ? "accent" : "outline"}
                    size="s"
                    icon="modeAuto"
                    @click=${() => this.handleThemeChange("auto")}
                  >
                    System Auto
                  </lustrous-button>
                  <lustrous-button
                    variant=${this.themePref === "light" ? "accent" : "outline"}
                    size="s"
                    icon="lightMode"
                    @click=${() => this.handleThemeChange("light")}
                  >
                    Light
                  </lustrous-button>
                  <lustrous-button
                    variant=${this.themePref === "dark" ? "accent" : "outline"}
                    size="s"
                    icon="darkMode"
                    @click=${() => this.handleThemeChange("dark")}
                  >
                    Dark
                  </lustrous-button>
                </lustrous-flex>
              </div>

              <div class="card">
                <lustrous-flex align="center" justify="space-between" gap="m" wrap="wrap">
                  <lustrous-flex direction="column" gap="xs">
                    <lustrous-text class="card-title" variant="headline-small" heading="3">
                      Linguistics Learning Mode
                    </lustrous-text>
                    <lustrous-text variant="body-small" muted block>
                      Automatically show plain-English explanations ("what it is" &amp; "how to use it") for
                      compound elements, inflections, derivations, cognates, and attestations in Entry Details.
                    </lustrous-text>
                  </lustrous-flex>
                  <lustrous-switch
                    aria-label="Enable Linguistics Learning Mode"
                    ?checked=${this.learningMode}
                    @lustrous-change=${this.handleLearningModeToggle}
                  ></lustrous-switch>
                </lustrous-flex>
              </div>
            `
          : ""}

        ${this.activeTab === "database"
          ? html`
              <div class="card">
                <lustrous-text class="card-title" variant="headline-small" heading="3">
                  Active Database Status
                </lustrous-text>
                <lustrous-text variant="body-small" muted block>${this.dbStatus}</lustrous-text>

                ${this.dbInfo?.exists
                  ? html`
                      <div class="meta-block">
                        <lustrous-text variant="body-small" muted block>
                          <strong>Edition:</strong>
                          ${hasVectorEmbeddings(this.dbInfo)
                            ? `FTS5 + AI Vectors (${this.dbInfo.embedding_model}, 768-dim)`
                            : "Offline FTS5 Only (Non-AI)"}
                        </lustrous-text>
                        <lustrous-text variant="body-small" muted block>
                          <strong>Eldamo Dataset Version:</strong> v${this.dbInfo.dataset_version || "0.8.14"}
                        </lustrous-text>
                        ${this.dbInfo.built_at
                          ? html`
                              <lustrous-text variant="body-small" muted block>
                                <strong>Database Built At:</strong> ${this.dbInfo.built_at}
                              </lustrous-text>
                            `
                          : ""}
                        ${this.dbInfo.dataset_sha256
                          ? html`
                              <lustrous-text variant="body-small" muted block>
                                <strong>Dataset SHA256:</strong>
                                <code class="code-inline">${this.dbInfo.dataset_sha256.substring(0, 16)}…</code>
                              </lustrous-text>
                            `
                          : ""}
                      </div>
                    `
                  : ""}

                ${this.inProgress || this.statusText
                  ? html`
                      <lustrous-flex direction="column" gap="s">
                        <lustrous-text class="progress-label" variant="body-small-emphasized">
                          ${this.statusText || "Processing..."}
                        </lustrous-text>
                        ${this.inProgress
                          ? html`
                              <lustrous-progress-bar
                                value=${this.progressPercent}
                                label="Database download or build progress"
                              ></lustrous-progress-bar>
                            `
                          : ""}
                      </lustrous-flex>
                    `
                  : ""}
              </div>

              <div class="card">
                <lustrous-text class="card-title" variant="headline-small" heading="3">
                  Download Prebuilt Database
                </lustrous-text>
                <lustrous-text variant="body-small" muted block>
                  Choose between the compact 100% offline/non-AI dictionary database or the full AI-ready database with precomputed semantic vectors.
                </lustrous-text>

                <lustrous-radio-group
                  label="Database Edition"
                  .value=${this.downloadVariant}
                  @lustrous-change=${(e: CustomEvent<{ value: string }>) =>
                    (this.downloadVariant = e.detail.value as DBVariant)}
                >
                  <lustrous-radio
                    value="fts"
                    supporting-text="Complete 35,900+ word lexicon, FTS5 search, etymology, concordance & Tengwar. Zero AI dependencies."
                  >
                    Offline / Non-AI Edition (~15 MB)
                  </lustrous-radio>
                  <lustrous-radio
                    value="vectors"
                    supporting-text="Everything in the offline edition plus precomputed 768-dim Gemini semantic vectors."
                  >
                    Full AI-Ready Edition (~114 MB)
                  </lustrous-radio>
                </lustrous-radio-group>

                <lustrous-text-input
                  label="Custom Release Download URL (Optional, HTTPS)"
                  placeholder="Leave blank to use selected edition above"
                  .value=${this.customDbUrl}
                  @input=${(e: Event) => (this.customDbUrl = (e.target as HTMLInputElement).value)}
                ></lustrous-text-input>

                <lustrous-flex>
                  <lustrous-button
                    variant="accent"
                    size="s"
                    icon="download"
                    ?disabled=${this.inProgress}
                    @click=${this.handleDownloadDb}
                  >
                    Download ${this.downloadVariant === "fts" ? "Offline FTS Database" : "Full Vector Database"}
                  </lustrous-button>
                </lustrous-flex>
              </div>

              <div class="card">
                <lustrous-text class="card-title" variant="headline-small" heading="3">
                  Rebuild Database From Source XML
                </lustrous-text>
                <lustrous-text variant="body-small" muted block>
                  Build a fresh database locally from upstream <code class="code-inline">eldamo-data.xml</code>
                  (refreshes from upstream when online, or reuses cached XML when offline).
                </lustrous-text>

                <lustrous-radio-group
                  label="Database Build Mode"
                  .value=${this.dbOption}
                  @lustrous-change=${(e: CustomEvent<{ value: string }>) =>
                    (this.dbOption = e.detail.value as "fts" | "vectors")}
                >
                  <lustrous-radio value="fts" supporting-text="100% offline, ~2 seconds, no API key required.">
                    FTS5 Keyword Search Only
                  </lustrous-radio>
                  <lustrous-radio value="vectors" supporting-text="Generates 768-dim embeddings (requires Gemini API key).">
                    FTS5 + Gemini Vector Embeddings
                  </lustrous-radio>
                </lustrous-radio-group>

                <lustrous-flex>
                  <lustrous-button
                    variant="outline"
                    size="s"
                    icon="autorenew"
                    ?disabled=${this.inProgress}
                    @click=${this.handleBuildDb}
                  >
                    Build Local DB
                  </lustrous-button>
                </lustrous-flex>
              </div>
            `
          : ""}

        ${this.activeTab === "apikey"
          ? html`
              <div class="card">
                <lustrous-flex align="center" justify="space-between" gap="m" wrap="wrap">
                  <lustrous-text class="card-title" variant="headline-small" heading="3">
                    Offline Core vs. Optional AI Features
                  </lustrous-text>
                  <lustrous-badge tone=${this.aiEnabled ? "accent" : "default"}>
                    ${this.aiEnabled ? "Optional AI Enabled" : "Strict Offline / Non-AI Mode"}
                  </lustrous-badge>
                </lustrous-flex>

                <lustrous-text variant="body-small" muted block>
                  Mithlond Reader is designed to work 100% offline without AI or accounts. Toggle optional AI features below depending on how you want to use the app.
                </lustrous-text>

                <lustrous-grid columns="2" mobile-columns="1" gap="m">
                  <div class="boundary-box">
                    <lustrous-text variant="body-small-emphasized">Always Offline &amp; Non-AI</lustrous-text>
                    <lustrous-text variant="caption" muted>
                      Exact FTS5 search, A–Z browse, semantic domains, source concordance, Tengwar transliterator, and the etymology inspector run strictly on-disk.
                    </lustrous-text>
                  </div>
                  <div class="boundary-box">
                    <lustrous-text variant="body-small-emphasized">Optional Online AI (Requires Key)</lustrous-text>
                    <lustrous-text variant="caption" muted>
                      Semantic concept vector search and the Lexicon Grounded AI Assistant call the Google Gemini API using your own API key.
                    </lustrous-text>
                  </div>
                </lustrous-grid>

                <lustrous-switch
                  .checked=${this.aiEnabled}
                  supporting-text="Turn off to hide Semantic Vector Search and Lexicon Assistant everywhere."
                  @lustrous-change=${this.handleAIEnabledChange}
                >
                  Show optional AI features
                </lustrous-switch>
              </div>

              <div class="card">
                <lustrous-flex align="center" justify="space-between" gap="m" wrap="wrap">
                  <lustrous-text class="card-title" variant="headline-small" heading="3">
                    Gemini API Key &amp; Model Configuration
                  </lustrous-text>
                  <lustrous-badge tone=${this.savedHasKey ? "positive" : "default"}>
                    ${this.savedHasKey ? "API Key Configured" : "No API Key Set"}
                  </lustrous-badge>
                </lustrous-flex>

                <lustrous-text variant="body-small" muted block>
                  Your Gemini API key is stored locally on your machine (mode <code class="code-inline">0600</code>)
                  and sent via the <code class="code-inline">x-goog-api-key</code> header only to
                  <code class="code-inline">generativelanguage.googleapis.com</code> when you run a semantic search or ask the Lexicon Assistant.
                </lustrous-text>

                <lustrous-text-input
                  label="Gemini API Key"
                  type=${this.showApiKey ? "text" : "password"}
                  placeholder="AIzaSy..."
                  .value=${this.apiKey}
                  @input=${(e: Event) => (this.apiKey = (e.target as HTMLInputElement).value)}
                >
                  <lustrous-icon-button
                    slot="trailing"
                    size="s"
                    icon=${this.showApiKey ? "visibilityOff" : "visibility"}
                    aria-label=${this.showApiKey ? "Hide API key" : "Show API key"}
                    @click=${() => (this.showApiKey = !this.showApiKey)}
                  ></lustrous-icon-button>
                </lustrous-text-input>

                <lustrous-text variant="caption" muted block>
                  Need a key? Create one at
                  <lustrous-link
                    href="https://aistudio.google.com/apikey"
                    variant="primary"
                    underline="always"
                    @click=${(e: Event) => {
                      e.preventDefault();
                      openExternalUrl("https://aistudio.google.com/apikey");
                    }}
                  >
                    Google AI Studio
                  </lustrous-link>.
                  Leaving this blank keeps Mithlond Reader completely offline.
                </lustrous-text>

                <lustrous-select
                  label="Lexicon Assistant Model"
                  .options=${modelOptions}
                  .value=${this.geminiModel}
                  @lustrous-change=${(e: CustomEvent<{ value: string }>) => (this.geminiModel = e.detail.value)}
                ></lustrous-select>

                ${this.geminiModel === "custom"
                  ? html`
                      <lustrous-text-input
                        label="Custom Model ID"
                        placeholder="e.g. gemini-4-neon"
                        .value=${this.customModelText}
                        @input=${(e: Event) => (this.customModelText = (e.target as HTMLInputElement).value)}
                      ></lustrous-text-input>
                    `
                  : ""}

                <lustrous-flex align="center" gap="m" wrap="wrap">
                  <lustrous-button variant="accent" size="s" icon="check" @click=${this.handleSaveAIConfig}>
                    Save AI Settings
                  </lustrous-button>
                  ${this.savedHasKey || this.apiKey
                    ? html`
                        <lustrous-button variant="outline" size="s" icon="delete" @click=${this.handleClearApiKey}>
                          Clear API Key
                        </lustrous-button>
                      `
                    : ""}
                  ${this.savedNotice
                    ? html`<lustrous-badge tone="positive">${this.savedNotice}</lustrous-badge>`
                    : ""}
                </lustrous-flex>
              </div>
            `
          : ""}
      </div>
    `;
  }
}
