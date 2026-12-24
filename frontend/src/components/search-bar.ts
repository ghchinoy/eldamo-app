import { LitElement, html, css } from "lit";
import { customElement, property } from "lit/decorators.js";

@customElement("eldamo-search-bar")
export class EldamoSearchBar extends LitElement {
  @property({ type: String }) query = "";
  @property({ type: String }) selectedLanguage = "";
  @property({ type: String }) searchMode: "fts" | "vector" = "fts";
  @property({ type: Number }) minSimilarity = 0.65;
  @property({ type: Number }) limit = 30;
  @property({ type: Array }) languages: Array<{ id: string; name: string }> = [];
  @property({ type: Boolean }) aiEnabled = true;
  @property({ type: Boolean }) hasApiKey = false;
  @property({ type: Boolean }) hasVectors = false;

  static styles = css`
    :host {
      display: block;
      margin-bottom: 1.5rem;
    }

    .search-container {
      display: flex;
      flex-direction: column;
      gap: 1rem;
      background-color: var(--eldamo-surface);
      border: 1px solid var(--eldamo-surface-border);
      border-radius: 8px;
      padding: 1.25rem;
    }

    .main-row {
      display: flex;
      gap: 0.75rem;
      align-items: center;
    }

    sl-input {
      flex: 1;
    }

    .filters-row {
      display: flex;
      gap: 1rem;
      align-items: center;
      justify-content: space-between;
      flex-wrap: wrap;
    }

    .filter-group {
      display: flex;
      gap: 0.75rem;
      align-items: center;
      flex-wrap: wrap;
    }

    .ai-hint-bar {
      display: flex;
      align-items: center;
      justify-content: space-between;
      gap: 0.75rem;
      flex-wrap: wrap;
      padding: 0.55rem 0.85rem;
      border-radius: 6px;
      background-color: var(--eldamo-bg);
      border: 1px solid var(--eldamo-surface-border);
      font-size: 0.82rem;
      color: var(--eldamo-text-secondary);
    }
  `;

  private handleInput(e: CustomEvent) {
    const target = e.target as HTMLInputElement;
    this.query = target.value;
    this.emitSearchChange();
  }

  private handleLanguageChange(e: CustomEvent) {
    const target = e.target as HTMLSelectElement;
    this.selectedLanguage = target.value;
    this.emitSearchChange();
  }

  private handleModeChange(mode: "fts" | "vector") {
    this.searchMode = mode;
    this.emitSearchChange();
  }

  private handleSimilarityChange(e: CustomEvent) {
    const target = e.target as HTMLSelectElement;
    this.minSimilarity = parseFloat(target.value);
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
    return html`
      <div class="search-container">
        <div class="main-row">
          <sl-input
            aria-label="Search Elvish words, meanings, or concepts"
            placeholder="Search Elvish words, meanings, or concepts (e.g. 'star', 'elen', 'calë')..."
            value=${this.query}
            clearable
            @sl-input=${this.handleInput}
          >
            <sl-icon name="search" slot="prefix"></sl-icon>
          </sl-input>
        </div>

        <div class="filters-row">
          <div class="filter-group">
            <sl-select
              aria-label="Filter by language"
              placeholder="All Languages"
              clearable
              value=${this.selectedLanguage}
              @sl-change=${this.handleLanguageChange}
              style="min-width: 180px;"
            >
              <sl-option value="">All Languages</sl-option>
              ${this.languages.map(
                (l) => html`<sl-option value=${l.id}>${l.name} (${l.id})</sl-option>`
              )}
            </sl-select>

            ${this.searchMode === "vector"
              ? html`
                  <sl-select
                    aria-label="Minimum semantic match threshold"
                    placeholder="Min Match Threshold"
                    value=${this.minSimilarity.toString()}
                    @sl-change=${this.handleSimilarityChange}
                    style="min-width: 170px;"
                  >
                    <sl-option value="0.5">Min 50% Match</sl-option>
                    <sl-option value="0.65">Min 65% Match</sl-option>
                    <sl-option value="0.75">Min 75% Match</sl-option>
                    <sl-option value="0.85">Min 85% Match</sl-option>
                  </sl-select>
                `
              : ""}
          </div>

          <div class="filter-group">
            ${this.aiEnabled
              ? html`
                  <sl-button-group label="Search mode">
                    <sl-button
                      variant=${this.searchMode === "fts" ? "primary" : "default"}
                      size="small"
                      @click=${() => this.handleModeChange("fts")}
                    >
                      Offline Keyword (FTS)
                    </sl-button>
                    <sl-button
                      variant=${this.searchMode === "vector" ? "primary" : "default"}
                      size="small"
                      @click=${() => this.handleModeChange("vector")}
                    >
                      AI Semantic Search
                    </sl-button>
                  </sl-button-group>
                `
              : html`<sl-badge variant="neutral">Offline Keyword Search (FTS5)</sl-badge>`}
          </div>
        </div>

        ${this.aiEnabled && this.searchMode === "vector" && (!this.hasApiKey || !this.hasVectors)
          ? html`
              <div class="ai-hint-bar">
                <span>
                  ${!this.hasVectors
                    ? "Active database is the compact Offline FTS edition (no vector index). Falling back to exact keyword search."
                    : "Semantic vector search is optional and requires your Gemini API key. Showing offline FTS matches until configured."}
                </span>
                ${!this.hasVectors
                  ? html`
                      <sl-button size="small" variant="default" @click=${this.handleOpenDBSettings}>
                        <sl-icon name="database" slot="prefix"></sl-icon> Switch to Vector DB
                      </sl-button>
                    `
                  : html`
                      <sl-button size="small" variant="default" @click=${this.handleOpenAISettings}>
                        <sl-icon name="key" slot="prefix"></sl-icon> Add Gemini API Key
                      </sl-button>
                    `}
              </div>
            `
          : ""}
      </div>
    `;
  }
}
