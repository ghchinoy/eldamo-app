import { LitElement, html, css } from "lit";
import { customElement, property } from "lit/decorators.js";
import "@ghchinoy/lustrous-lit/components/lustrous-badge";
import "@ghchinoy/lustrous-lit/components/lustrous-button";
import "@ghchinoy/lustrous-lit/components/lustrous-flex";
import "@ghchinoy/lustrous-lit/components/lustrous-search-bar";
import "@ghchinoy/lustrous-lit/components/lustrous-segmented-control";
import "@ghchinoy/lustrous-lit/components/lustrous-select";
import "@ghchinoy/lustrous-lit/components/lustrous-text";

@customElement("eldamo-search-bar")
export class EldamoSearchBar extends LitElement {
  @property({ type: String }) query = "";
  @property({ type: String }) selectedLanguage = "";
  @property({ type: String }) searchMode: "fts" | "vector" = "fts";
  @property({ type: Number }) minSimilarity = 0.45;
  @property({ type: Number }) limit = 30;
  @property({ type: Array }) languages: Array<{ id: string; name: string }> = [];
  @property({ type: Boolean }) aiEnabled = true;
  @property({ type: Boolean }) hasApiKey = false;
  @property({ type: Boolean }) hasVectors = false;

  private debounceTimer: number | null = null;

  disconnectedCallback() {
    super.disconnectedCallback();
    this.clearDebounce();
  }

  private clearDebounce() {
    if (this.debounceTimer !== null) {
      window.clearTimeout(this.debounceTimer);
      this.debounceTimer = null;
    }
  }

  static styles = css`
    :host {
      display: block;
    }

    .search-card {
      display: flex;
      flex-direction: column;
      gap: var(--lustrous-space-l);
      background-color: var(--lustrous-color-surface);
      border: 1px solid var(--lustrous-color-outline-variant);
      border-radius: var(--lustrous-radius-m);
      padding: var(--lustrous-space-xl);
    }

    .lang-select {
      min-width: 200px;
    }

    .sim-select {
      min-width: 170px;
    }

    .ai-hint-bar {
      display: flex;
      align-items: center;
      justify-content: space-between;
      gap: var(--lustrous-space-m);
      flex-wrap: wrap;
      padding-block: var(--lustrous-space-s);
      padding-inline: var(--lustrous-space-m);
      border-radius: var(--lustrous-radius-s);
      background-color: var(--lustrous-color-surface-container-low);
      border: 1px solid var(--lustrous-color-outline-variant);
    }
  `;

  private handleInput(e: Event) {
    const target = e.target as HTMLInputElement;
    this.query = target.value;
    this.clearDebounce();
    if (this.searchMode === "vector" && this.aiEnabled && this.hasApiKey && this.hasVectors) {
      this.debounceTimer = window.setTimeout(() => {
        this.debounceTimer = null;
        this.emitSearchChange();
      }, 350);
    } else {
      this.emitSearchChange();
    }
  }

  private handleKeyDown(e: KeyboardEvent) {
    if (e.key === "Enter") {
      this.clearDebounce();
      this.emitSearchChange();
    }
  }

  private handleClear() {
    this.clearDebounce();
    this.query = "";
    this.emitSearchChange();
  }

  private handleLanguageChange(e: CustomEvent<{ value: string }>) {
    this.clearDebounce();
    this.selectedLanguage = e.detail.value;
    this.emitSearchChange();
  }

  private handleModeChange(e: CustomEvent<{ value: string }>) {
    this.clearDebounce();
    const mode = e.detail.value as "fts" | "vector";
    this.searchMode = mode;
    this.emitSearchChange();
  }

  private handleSimilarityChange(e: CustomEvent<{ value: string }>) {
    this.clearDebounce();
    this.minSimilarity = parseFloat(e.detail.value);
    this.emitSearchChange();
  }

  private handleOpenAISettings() {
    this.dispatchEvent(new CustomEvent("open-ai-settings", { bubbles: true, composed: true }));
  }

  private handleOpenDBSettings() {
    this.dispatchEvent(new CustomEvent("open-db-settings", { bubbles: true, composed: true }));
  }

  private emitSearchChange() {
    this.dispatchEvent(
      new CustomEvent("search-change", {
        detail: {
          query: this.query,
          lang: this.selectedLanguage,
          mode: this.searchMode,
          minSimilarity: this.minSimilarity,
          limit: this.limit,
        },
        bubbles: true,
        composed: true,
      })
    );
  }

  render() {
    const langOptions = [
      { value: "", label: "All Languages" },
      ...this.languages.map((l) => ({ value: l.id, label: `${l.name} (${l.id})` })),
    ];

    const similarityOptions = [
      { value: "0", label: "All Matches (Top 50)" },
      { value: "0.45", label: "Min 45% Match" },
      { value: "0.55", label: "Min 55% Match" },
      { value: "0.65", label: "Min 65% Match" },
      { value: "0.75", label: "Min 75% Match" },
    ];

    const modeOptions = [
      { value: "fts", label: "Offline Keyword (FTS)" },
      { value: "vector", label: "AI Semantic Search" },
    ];

    return html`
      <div class="search-card">
        <lustrous-search-bar
          variant="outlined"
          placeholder="Search Elvish words, meanings, or concepts (e.g. 'star', 'elen', 'calë')..."
          .value=${this.query}
          @input=${this.handleInput}
          @keydown=${this.handleKeyDown}
          @lustrous-clear=${this.handleClear}
        ></lustrous-search-bar>

        <lustrous-flex align="center" justify="space-between" gap="l" wrap="wrap">
          <lustrous-flex align="center" gap="m" wrap="wrap">
            <lustrous-select
              class="lang-select"
              size="s"
              aria-label="Filter by language"
              placeholder="All Languages"
              .options=${langOptions}
              .value=${this.selectedLanguage}
              @lustrous-change=${this.handleLanguageChange}
            ></lustrous-select>

            ${this.aiEnabled && this.searchMode === "vector"
              ? html`
                  <lustrous-select
                    class="sim-select"
                    size="s"
                    aria-label="Minimum semantic match threshold"
                    .options=${similarityOptions}
                    .value=${this.minSimilarity.toString()}
                    @lustrous-change=${this.handleSimilarityChange}
                  ></lustrous-select>
                `
              : ""}
          </lustrous-flex>

          ${this.aiEnabled
            ? html`
                <lustrous-segmented-control
                  size="s"
                  label="Search mode"
                  .options=${modeOptions}
                  .value=${this.searchMode}
                  @lustrous-change=${this.handleModeChange}
                ></lustrous-segmented-control>
              `
            : html`<lustrous-badge>Offline Keyword Search (FTS5)</lustrous-badge>`}
        </lustrous-flex>

        ${this.aiEnabled && this.searchMode === "vector" && (!this.hasApiKey || !this.hasVectors)
          ? html`
              <div class="ai-hint-bar">
                <lustrous-text variant="body-small" muted>
                  ${!this.hasVectors
                    ? "Active database is the compact Offline FTS edition (no vector index). Falling back to exact keyword search."
                    : "Semantic vector search is optional and requires your Gemini API key. Showing offline FTS matches until configured."}
                </lustrous-text>
                ${!this.hasVectors
                  ? html`
                      <lustrous-button size="xs" variant="outline" icon="database" @click=${this.handleOpenDBSettings}>
                        Switch to Vector DB
                      </lustrous-button>
                    `
                  : html`
                      <lustrous-button size="xs" variant="outline" icon="lock" @click=${this.handleOpenAISettings}>
                        Add Gemini API Key
                      </lustrous-button>
                    `}
              </div>
            `
          : ""}
      </div>
    `;
  }
}
