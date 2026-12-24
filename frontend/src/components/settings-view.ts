import { LitElement, html, css } from "lit";
import { customElement, property, state } from "lit/decorators.js";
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
} from "../api";
import { getThemePreference, setThemePreference, ThemePreference } from "../services/theme";

@customElement("eldamo-settings-view")
export class EldamoSettingsView extends LitElement {
  @property({ type: String }) dbStatus = "Checking database status...";
  @property({ type: Object }) dbInfo?: DBInfo;
  @property({ type: Boolean }) inProgress = false;
  @property({ type: Number }) progressPercent = 0;
  @property({ type: String }) statusText = "";

  @property({ type: String }) activeTab: "appearance" | "database" | "apikey" = "appearance";
  @state() private themePref: ThemePreference = "auto";
  @state() private aiEnabled = true;
  @state() private apiKey = "";
  @state() private savedHasKey = false;
  @state() private geminiModel = "gemini-3.5-flash-lite";
  @state() private customModelText = "";
  @state() private downloadVariant: DBVariant = "fts";
  @state() private dbOption: "fts" | "vectors" = "fts";
  @state() private customDbUrl = "";
  @state() private savedNotice = "";

  static styles = css`
    :host {
      display: block;
      margin-top: 1rem;
    }

    .settings-shell {
      display: flex;
      min-height: 520px;
      background-color: var(--eldamo-surface);
      border: 1px solid var(--eldamo-surface-border);
      border-radius: 12px;
      overflow: hidden;
    }

    .sub-nav {
      width: 200px;
      background-color: var(--md-sys-color-surface-container-low, rgba(0, 0, 0, 0.2));
      border-right: 1px solid var(--eldamo-surface-border);
      padding: 1.25rem 0.75rem;
      display: flex;
      flex-direction: column;
      gap: 0.35rem;
      flex-shrink: 0;
    }

    .sub-nav-item {
      display: flex;
      align-items: center;
      gap: 0.75rem;
      padding: 0.6rem 0.85rem;
      border-radius: 8px;
      font-size: 0.88rem;
      font-weight: 500;
      font-family: inherit;
      text-align: left;
      width: 100%;
      background: transparent;
      border: none;
      color: var(--eldamo-text-secondary);
      cursor: pointer;
      transition: background-color 0.15s ease, color 0.15s ease;
    }

    .sub-nav-item:focus-visible {
      outline: 2px solid var(--eldamo-gold-bright);
      outline-offset: 2px;
    }

    .sub-nav-item:hover {
      background-color: var(--md-sys-color-surface-container-high, rgba(255, 255, 255, 0.05));
      color: var(--eldamo-text-primary);
    }

    .sub-nav-item.active {
      background-color: var(--md-sys-color-primary-container, rgba(176, 198, 255, 0.15));
      color: var(--eldamo-gold-bright);
      font-weight: 600;
    }

    .content-area {
      flex: 1;
      padding: 2rem;
      overflow-y: auto;
    }

    .card {
      background-color: var(--eldamo-bg);
      border: 1px solid var(--eldamo-surface-border);
      border-radius: 10px;
      padding: 1.5rem;
      margin-bottom: 1.5rem;
    }

    .card-title {
      font-family: var(--eldamo-font-serif);
      font-size: 1.15rem;
      font-weight: 700;
      color: var(--eldamo-gold-bright);
      margin: 0 0 0.5rem 0;
    }

    .card-desc {
      font-size: 0.88rem;
      color: var(--eldamo-text-secondary);
      line-height: 1.5;
      margin-bottom: 1.25rem;
    }

    .form-row {
      display: flex;
      flex-direction: column;
      gap: 0.75rem;
      margin-bottom: 1rem;
    }

    .btn-group {
      display: flex;
      gap: 0.75rem;
      align-items: center;
      flex-wrap: wrap;
    }

    .boundary-grid {
      display: grid;
      grid-template-columns: repeat(auto-fit, minmax(220px, 1fr));
      gap: 0.75rem;
      margin-bottom: 1.25rem;
    }

    .boundary-box {
      background-color: var(--eldamo-surface);
      border: 1px solid var(--eldamo-surface-border);
      border-radius: 8px;
      padding: 0.85rem 1rem;
      font-size: 0.84rem;
      color: var(--eldamo-text-secondary);
      line-height: 1.45;
    }

    .boundary-box strong {
      display: block;
      color: var(--eldamo-text-primary);
      margin-bottom: 0.25rem;
    }

    .card-header-row {
      display: flex;
      align-items: center;
      justify-content: space-between;
      gap: 0.75rem;
      flex-wrap: wrap;
      margin-bottom: 0.5rem;
    }

    .helper-link {
      font-size: 0.82rem;
      color: var(--eldamo-text-secondary);
    }

    .helper-link a {
      color: var(--eldamo-gold-bright);
      text-decoration: underline;
    }
  `;

  async connectedCallback() {
    super.connectedCallback();
    this.themePref = getThemePreference();
    this.aiEnabled = loadAIEnabled();
    this.apiKey = await loadApiKey();
    this.savedHasKey = Boolean(this.apiKey.trim());
    this.downloadVariant = this.aiEnabled ? "vectors" : "fts";
    this.dbOption = this.savedHasKey && this.aiEnabled ? "vectors" : "fts";
    const savedModel = await loadGeminiModel();
    if (savedModel === "gemini-3.5-flash-lite" || savedModel === "gemini-3.6-flash") {
      this.geminiModel = savedModel;
    } else if (savedModel) {
      this.geminiModel = "custom";
      this.customModelText = savedModel;
    } else {
      this.geminiModel = "gemini-3.5-flash-lite";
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

  private handleThemeChange(pref: ThemePreference) {
    this.themePref = pref;
    setThemePreference(pref);
  }

  private handleAIEnabledChange(e: Event) {
    const target = e.target as HTMLInputElement;
    this.aiEnabled = target.checked;
    saveAIEnabled(this.aiEnabled);
    this.emitAIConfigChanged();
  }

  private handleSaveAIConfig() {
    const trimmedKey = this.apiKey.trim();
    saveApiKey(trimmedKey);
    this.apiKey = trimmedKey;
    this.savedHasKey = Boolean(trimmedKey);
    const targetModel = this.geminiModel === "custom" ? this.customModelText.trim() : this.geminiModel;
    saveGeminiModel(targetModel || "gemini-3.5-flash-lite");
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

  render() {
    return html`
      <div class="settings-shell">
        <div class="sub-nav" role="tablist" aria-label="Settings sections">
          <button
            type="button"
            role="tab"
            aria-selected=${this.activeTab === "appearance" ? "true" : "false"}
            class="sub-nav-item ${this.activeTab === "appearance" ? "active" : ""}"
            @click=${() => (this.activeTab = "appearance")}
          >
            <sl-icon name="palette" aria-hidden="true"></sl-icon>
            <span>Appearance</span>
          </button>

          <button
            type="button"
            role="tab"
            aria-selected=${this.activeTab === "database" ? "true" : "false"}
            class="sub-nav-item ${this.activeTab === "database" ? "active" : ""}"
            @click=${() => (this.activeTab = "database")}
          >
            <sl-icon name="database" aria-hidden="true"></sl-icon>
            <span>Database</span>
          </button>

          <button
            type="button"
            role="tab"
            aria-selected=${this.activeTab === "apikey" ? "true" : "false"}
            class="sub-nav-item ${this.activeTab === "apikey" ? "active" : ""}"
            @click=${() => (this.activeTab = "apikey")}
          >
            <sl-icon name="key" aria-hidden="true"></sl-icon>
            <span>AI &amp; API Key</span>
          </button>
        </div>

        <div class="content-area">
          ${this.activeTab === "appearance"
            ? html`
                <div class="card">
                  <h3 class="card-title">Theme Preference</h3>
                  <div class="card-desc">
                    Choose the visual theme for Eldamo. Neutral Material 3 palette adapts seamlessly between light and dark modes.
                  </div>

                  <div class="btn-group">
                    <sl-button
                      variant=${this.themePref === "auto" ? "primary" : "default"}
                      @click=${() => this.handleThemeChange("auto")}
                    >
                      <sl-icon name="display" slot="prefix"></sl-icon> System Auto
                    </sl-button>
                    <sl-button
                      variant=${this.themePref === "light" ? "primary" : "default"}
                      @click=${() => this.handleThemeChange("light")}
                    >
                      <sl-icon name="sun" slot="prefix"></sl-icon> Light
                    </sl-button>
                    <sl-button
                      variant=${this.themePref === "dark" ? "primary" : "default"}
                      @click=${() => this.handleThemeChange("dark")}
                    >
                      <sl-icon name="moon" slot="prefix"></sl-icon> Dark
                    </sl-button>
                  </div>
                </div>
              `
            : ""}

          ${this.activeTab === "database"
            ? html`
                <div class="card">
                  <h3 class="card-title">Active Database Status</h3>
                  <div class="card-desc">${this.dbStatus}</div>

                  ${this.dbInfo?.exists
                    ? html`
                        <div style="font-size: 0.85rem; color: var(--eldamo-text-secondary); display: flex; flex-direction: column; gap: 0.35rem; margin-top: 0.75rem; padding-top: 0.75rem; border-top: 1px solid var(--eldamo-surface-border);">
                          <div>
                            <strong style="color: var(--eldamo-text-primary);">Edition:</strong>
                            ${hasVectorEmbeddings(this.dbInfo)
                              ? html`FTS5 + AI Vectors (${this.dbInfo.embedding_model}, 768-dim)`
                              : html`Offline FTS5 Only (Non-AI)`}
                          </div>
                          <div><strong style="color: var(--eldamo-text-primary);">Eldamo Dataset Version:</strong> v${this.dbInfo.dataset_version || "0.8.14"}</div>
                          ${this.dbInfo.built_at ? html`<div><strong style="color: var(--eldamo-text-primary);">Database Built At:</strong> ${this.dbInfo.built_at}</div>` : ""}
                          ${this.dbInfo.dataset_sha256 ? html`<div><strong style="color: var(--eldamo-text-primary);">Dataset SHA256:</strong> <code style="font-size: 0.78rem;">${this.dbInfo.dataset_sha256.substring(0, 16)}...</code></div>` : ""}
                        </div>
                      `
                    : ""}

                  ${this.inProgress || this.statusText
                    ? html`
                        <div style="margin-top: 1rem;">
                          <div style="font-size: 0.88rem; margin-bottom: 0.5rem; color: var(--eldamo-gold-bright); font-weight: 500;">
                            ${this.statusText || "Processing..."}
                          </div>
                          ${this.inProgress
                            ? html`<sl-progress-bar value=${this.progressPercent}></sl-progress-bar>`
                            : ""}
                        </div>
                      `
                    : ""}
                </div>

                <div class="card">
                  <h3 class="card-title">Download Prebuilt Database</h3>
                  <div class="card-desc">
                    Choose between the compact 100% offline/non-AI dictionary database or the full AI-ready database with precomputed semantic vectors.
                  </div>

                  <div class="form-row">
                    <sl-radio-group
                      label="Database Edition"
                      .value=${this.downloadVariant}
                      @sl-change=${(e: Event) => (this.downloadVariant = (e.target as HTMLInputElement).value as DBVariant)}
                    >
                      <sl-radio value="fts">
                        Offline / Non-AI Edition (~15 MB) — Complete lexicon, FTS5 search, etymology, concordance &amp; Tengwar
                      </sl-radio>
                      <sl-radio value="vectors">
                        Full AI-Ready Edition (~114 MB) — Everything offline plus 768-dim Gemini semantic vectors
                      </sl-radio>
                    </sl-radio-group>

                    <sl-input
                      label="Custom Release Download URL (Optional, HTTPS)"
                      placeholder="Leave blank to use selected edition above"
                      .value=${this.customDbUrl}
                      @sl-input=${(e: Event) => (this.customDbUrl = (e.target as HTMLInputElement).value)}
                    ></sl-input>
                    <sl-button variant="primary" ?disabled=${this.inProgress} @click=${this.handleDownloadDb}>
                      <sl-icon name="download" slot="prefix"></sl-icon>
                      Download ${this.downloadVariant === "fts" ? "Offline FTS Database" : "Full Vector Database"}
                    </sl-button>
                  </div>
                </div>

                <div class="card">
                  <h3 class="card-title">Rebuild Database From Source XML</h3>
                  <div class="card-desc">
                    Build a fresh database locally from upstream <code>eldamo-data.xml</code> (refreshes from upstream when online, or reuses cached XML when offline).
                  </div>

                  <div class="form-row">
                    <sl-radio-group
                      label="Database Build Mode"
                      .value=${this.dbOption}
                      @sl-change=${(e: Event) => (this.dbOption = (e.target as HTMLInputElement).value as "fts" | "vectors")}
                    >
                      <sl-radio value="fts">FTS5 Keyword Search Only (100% offline, ~2 seconds, no API key)</sl-radio>
                      <sl-radio value="vectors">FTS5 + Gemini Vector Embeddings (requires Gemini API key)</sl-radio>
                    </sl-radio-group>

                    <sl-button variant="default" ?disabled=${this.inProgress} @click=${this.handleBuildDb}>
                      <sl-icon name="hammer" slot="prefix"></sl-icon> Build Local DB
                    </sl-button>
                  </div>
                </div>
              `
            : ""}

          ${this.activeTab === "apikey"
            ? html`
                <div class="card">
                  <div class="card-header-row">
                    <h3 class="card-title" style="margin: 0;">Offline Core vs. Optional AI Features</h3>
                    <sl-badge variant=${this.aiEnabled ? "primary" : "neutral"}>
                      ${this.aiEnabled ? "Optional AI Enabled" : "Strict Offline / Non-AI Mode"}
                    </sl-badge>
                  </div>
                  <div class="card-desc">
                    Eldamo is designed to work 100% offline without AI or accounts. Toggle optional AI features below depending on how you want to use the app.
                  </div>

                  <div class="boundary-grid">
                    <div class="boundary-box">
                      <strong>Always Offline &amp; Non-AI</strong>
                      Exact FTS5 search, A–Z browse, semantic domains, source concordance, Tengwar transliterator, and the etymology inspector run strictly on-disk.
                    </div>
                    <div class="boundary-box">
                      <strong>Optional Online AI (Requires Key)</strong>
                      Semantic concept vector search and the Lexicon Grounded AI Assistant call the Google Gemini API using your own API key.
                    </div>
                  </div>

                  <sl-switch
                    .checked=${this.aiEnabled}
                    @sl-change=${this.handleAIEnabledChange}
                  >
                    Show optional AI features (Semantic Vector Search &amp; Lexicon Assistant)
                  </sl-switch>
                </div>

                <div class="card">
                  <div class="card-header-row">
                    <h3 class="card-title" style="margin: 0;">Gemini API Key &amp; Model Configuration</h3>
                    <sl-badge variant=${this.savedHasKey ? "success" : "neutral"}>
                      ${this.savedHasKey ? "API Key Configured" : "No API Key Set"}
                    </sl-badge>
                  </div>
                  <div class="card-desc">
                    Your Gemini API key is stored locally on your machine (mode <code>0600</code>) and sent only to <code>generativelanguage.googleapis.com</code> when you run a semantic search or ask the Lexicon Assistant.
                  </div>

                  <div class="form-row">
                    <sl-input
                      label="Gemini API Key"
                      type="password"
                      placeholder="AIzaSy..."
                      .value=${this.apiKey}
                      @sl-input=${(e: Event) => (this.apiKey = (e.target as HTMLInputElement).value)}
                      password-toggle
                    ></sl-input>
                    <div class="helper-link">
                      Need a key? Create one at
                      <a href="https://aistudio.google.com/apikey" target="_blank" rel="noopener">Google AI Studio</a>.
                      Leaving this blank keeps Eldamo completely offline.
                    </div>

                    <sl-select
                      label="Lexicon Assistant Model"
                      .value=${this.geminiModel}
                      @sl-change=${(e: Event) => (this.geminiModel = (e.target as HTMLInputElement).value)}
                    >
                      <sl-option value="gemini-3.5-flash-lite">gemini-3.5-flash-lite (Fast &amp; low-cost — Recommended)</sl-option>
                      <sl-option value="gemini-3.6-flash">gemini-3.6-flash (Higher quality)</sl-option>
                      <sl-option value="custom">Custom model ID...</sl-option>
                    </sl-select>

                    ${this.geminiModel === "custom"
                      ? html`
                          <sl-input
                            label="Custom Model ID"
                            placeholder="e.g. gemini-3.1-flash-lite-preview"
                            .value=${this.customModelText}
                            @sl-input=${(e: Event) => (this.customModelText = (e.target as HTMLInputElement).value)}
                          ></sl-input>
                        `
                      : ""}

                    <div class="btn-group" style="margin-top: 0.5rem;">
                      <sl-button variant="primary" @click=${this.handleSaveAIConfig}>
                        <sl-icon name="check-lg" slot="prefix"></sl-icon> Save AI Settings
                      </sl-button>
                      ${this.savedHasKey || this.apiKey
                        ? html`
                            <sl-button variant="default" @click=${this.handleClearApiKey}>
                              <sl-icon name="trash" slot="prefix"></sl-icon> Clear API Key
                            </sl-button>
                          `
                        : ""}
                      ${this.savedNotice ? html`<sl-badge variant="success">${this.savedNotice}</sl-badge>` : ""}
                    </div>
                  </div>
                </div>
              `
            : ""}
        </div>
      </div>
    `;
  }
}
