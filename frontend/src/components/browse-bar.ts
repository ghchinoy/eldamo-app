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
      min-width: 220px;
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
          <lustrous-select
            class="lang-select"
            size="s"
            aria-label="Filter browse results by language"
            placeholder="All Languages"
            .options=${langOptions}
            .value=${this.selectedLanguage}
            @lustrous-change=${this.handleLanguageChange}
          ></lustrous-select>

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
