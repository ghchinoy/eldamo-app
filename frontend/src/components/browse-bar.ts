import { LitElement, html, css } from "lit";
import { customElement, property } from "lit/decorators.js";
import "@ghchinoy/lustrous-lit/components/lustrous-button";
import "@ghchinoy/lustrous-lit/components/lustrous-flex";
import "@ghchinoy/lustrous-lit/components/lustrous-select";
import "@ghchinoy/lustrous-lit/components/lustrous-text";

const ALPHABET = ["ALL", ..."ABCDEFGHIJKLMNOPQRSTUVWXYZ".split("")];

@customElement("eldamo-browse-bar")
export class EldamoBrowseBar extends LitElement {
  @property({ type: String }) selectedLetter = "ALL";
  @property({ type: String }) selectedLanguage = "";
  @property({ type: String }) selectedEra = "";
  @property({ type: String }) selectedReliability = "";
  @property({ type: Number }) currentPage = 1;
  @property({ type: Number }) totalCount = 0;
  @property({ type: Number }) pageSize = 50;
  @property({ type: Array }) languages: Array<{ id: string; name: string }> = [];

  static styles = css`
    :host {
      display: block;
    }

    .browse-card {
      display: flex;
      flex-direction: column;
      gap: var(--lustrous-space-l);
      background-color: var(--lustrous-color-surface);
      border: 1px solid var(--lustrous-color-outline-variant);
      border-radius: var(--lustrous-radius-m);
      padding: var(--lustrous-space-xl);
    }

    .letter-strip {
      display: flex;
      flex-wrap: wrap;
      gap: var(--lustrous-space-xs);
    }

    .lang-select {
      min-width: 200px;
    }

    .filter-select {
      min-width: 165px;
    }
  `;

  private handleLetterClick(letter: string) {
    this.selectedLetter = letter;
    this.currentPage = 1;
    this.emitBrowseChange();
  }

  private handleLanguageChange(e: CustomEvent<{ value: string }>) {
    this.selectedLanguage = e.detail.value;
    this.currentPage = 1;
    this.emitBrowseChange();
  }

  private handleEraChange(e: CustomEvent<{ value: string }>) {
    this.selectedEra = e.detail.value;
    this.currentPage = 1;
    this.emitBrowseChange();
  }

  private handleReliabilityChange(e: CustomEvent<{ value: string }>) {
    this.selectedReliability = e.detail.value;
    this.currentPage = 1;
    this.emitBrowseChange();
  }

  private handlePrevPage() {
    if (this.currentPage > 1) {
      this.currentPage--;
      this.emitBrowseChange();
    }
  }

  private handleNextPage() {
    const maxPage = Math.ceil(this.totalCount / this.pageSize) || 1;
    if (this.currentPage < maxPage) {
      this.currentPage++;
      this.emitBrowseChange();
    }
  }

  private emitBrowseChange() {
    this.dispatchEvent(
      new CustomEvent("browse-change", {
        detail: {
          letter: this.selectedLetter,
          lang: this.selectedLanguage,
          era: this.selectedEra,
          reliability: this.selectedReliability,
          page: this.currentPage,
        },
        bubbles: true,
        composed: true,
      })
    );
  }

  render() {
    const maxPage = Math.ceil(this.totalCount / this.pageSize) || 1;
    const langOptions = [
      { value: "", label: "All Languages" },
      ...this.languages.map((l) => ({ value: l.id, label: `${l.name} (${l.id})` })),
    ];

    const eraOptions = [
      { value: "", label: "All Periods" },
      { value: "late", label: "Late (1950–73)" },
      { value: "middle", label: "Middle (1930–50)" },
      { value: "early", label: "Early (1910–30)" },
      { value: "neo", label: "Neo-Elvish" },
    ];

    const reliabilityOptions = [
      { value: "", label: "All Forms" },
      { value: "attested", label: "Attested Tolkien Only" },
      { value: "no-neo", label: "Exclude Neo-Elvish (!)" },
      { value: "neo-reconstructed", label: "Neo / Reconstructed" },
    ];

    return html`
      <div class="browse-card">
        <div class="letter-strip">
          ${ALPHABET.map(
            (char) => html`
              <lustrous-button
                size="xs"
                variant=${this.selectedLetter === char ? "accent" : "outline"}
                @click=${() => this.handleLetterClick(char)}
              >
                ${char}
              </lustrous-button>
            `
          )}
        </div>

        <lustrous-flex align="center" justify="space-between" gap="l" wrap="wrap">
          <lustrous-flex align="center" gap="m" wrap="wrap">
            <lustrous-select
              class="lang-select"
              size="s"
              aria-label="Filter browse results by language"
              placeholder="All Languages"
              .options=${langOptions}
              .value=${this.selectedLanguage}
              @lustrous-change=${this.handleLanguageChange}
            ></lustrous-select>

            <lustrous-select
              class="filter-select"
              size="s"
              aria-label="Filter browse results by conceptual period"
              placeholder="All Periods"
              .options=${eraOptions}
              .value=${this.selectedEra}
              @lustrous-change=${this.handleEraChange}
            ></lustrous-select>

            <lustrous-select
              class="filter-select"
              size="s"
              aria-label="Filter browse results by reliability"
              placeholder="All Forms"
              .options=${reliabilityOptions}
              .value=${this.selectedReliability}
              @lustrous-change=${this.handleReliabilityChange}
            ></lustrous-select>
          </lustrous-flex>

          <lustrous-flex align="center" gap="m">
            <lustrous-button
              size="xs"
              variant="outline"
              icon="chevronLeft"
              ?disabled=${this.currentPage <= 1}
              @click=${this.handlePrevPage}
            >
              Prev
            </lustrous-button>
            <lustrous-text variant="body-small" muted>
              Page ${this.currentPage} of ${maxPage} (${this.totalCount.toLocaleString()} entries)
            </lustrous-text>
            <lustrous-button
              size="xs"
              variant="outline"
              trailing-icon="chevronRight"
              ?disabled=${this.currentPage >= maxPage}
              @click=${this.handleNextPage}
            >
              Next
            </lustrous-button>
          </lustrous-flex>
        </lustrous-flex>
      </div>
    `;
  }
}
