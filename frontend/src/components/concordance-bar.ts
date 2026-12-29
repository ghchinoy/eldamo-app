import { LitElement, html, css } from "lit";
import { customElement, property } from "lit/decorators.js";
import "@ghchinoy/lustrous-lit/components/lustrous-button";
import "@ghchinoy/lustrous-lit/components/lustrous-flex";
import "@ghchinoy/lustrous-lit/components/lustrous-segmented-control";
import "@ghchinoy/lustrous-lit/components/lustrous-select";
import "@ghchinoy/lustrous-lit/components/lustrous-text";
import "@ghchinoy/lustrous-lit/components/lustrous-text-input";
import { PhoneticRuleSummary, SourceMeta } from "../api";
import "./concept-hint";
import { disableAutocorrectInRoot } from "../utils/disable-autocorrect";

@customElement("eldamo-concordance-bar")
export class EldamoConcordanceBar extends LitElement {
  @property({ type: Array }) sources: SourceMeta[] = [];
  @property({ type: Array }) phoneticRules: PhoneticRuleSummary[] = [];
  @property({ type: Array }) languages: Array<{ id: string; name: string }> = [];
  @property({ type: String }) mode: "root" | "source" | "sound-laws" = "root";
  @property({ type: String }) rootQuery = "KAL";
  @property({ type: String }) selectedSource = "PE17";
  @property({ type: String }) soundLawLang = "q";
  @property({ type: String }) soundLawQuery = "";
  @property({ type: Number }) selectedSoundLawID = 0;

  static styles = css`
    :host {
      display: block;
    }

    .concordance-card {
      display: flex;
      flex-direction: column;
      gap: var(--lustrous-space-l);
      background-color: var(--lustrous-color-surface);
      border: 1px solid var(--lustrous-color-outline-variant);
      border-radius: var(--lustrous-radius-m);
      padding: var(--lustrous-space-xl);
    }

    .mode-switch {
      align-self: flex-start;
    }

    .lang-select {
      min-width: 190px;
    }

    .rule-search {
      flex: 1;
      min-width: 200px;
    }
  `;

  private handleModeChange(e: CustomEvent<{ value: string }>) {
    this.mode = e.detail.value as "root" | "source" | "sound-laws";
    this.emitConcordanceChange();
  }

  private handleRootInput(e: Event) {
    const target = e.target as HTMLInputElement;
    this.rootQuery = target.value;
    this.emitConcordanceChange();
  }

  private handleSourceSelect(e: CustomEvent<{ value: string }>) {
    this.selectedSource = e.detail.value;
    this.emitConcordanceChange();
  }

  private handleSoundLawLangChange(e: CustomEvent<{ value: string }>) {
    this.soundLawLang = e.detail.value;
    this.selectedSoundLawID = 0;
    this.emitSoundLawFilterChange();
  }

  private handleSoundLawQueryInput(e: Event) {
    const target = e.target as HTMLInputElement;
    this.soundLawQuery = target.value;
    this.selectedSoundLawID = 0;
    this.emitSoundLawFilterChange();
  }

  private handleSoundLawSelect(e: CustomEvent<{ value: string }>) {
    this.selectedSoundLawID = Number(e.detail.value) || 0;
    this.emitConcordanceChange();
  }

  private handleInspectRule() {
    if (!this.selectedSoundLawID) return;
    this.dispatchEvent(
      new CustomEvent("select-entry", {
        detail: { page_id: this.selectedSoundLawID },
        bubbles: true,
        composed: true,
      })
    );
  }

  private emitSoundLawFilterChange() {
    this.dispatchEvent(
      new CustomEvent("sound-law-filter-change", {
        detail: {
          lang: this.soundLawLang,
          query: this.soundLawQuery,
        },
        bubbles: true,
        composed: true,
      })
    );
  }

  private emitConcordanceChange() {
    this.dispatchEvent(
      new CustomEvent("concordance-change", {
        detail: {
          mode: this.mode,
          query: this.mode === "root" ? this.rootQuery : this.selectedSource,
          rulePageID: this.selectedSoundLawID,
          soundLawLang: this.soundLawLang,
          soundLawQuery: this.soundLawQuery,
        },
        bubbles: true,
        composed: true,
      })
    );
  }

  protected updated() {
    disableAutocorrectInRoot(this.shadowRoot);
  }

  render() {
    const modeOptions = [
      { value: "root", label: "Root Stem Concordance" },
      { value: "source", label: "Bibliographic Sources" },
      { value: "sound-laws", label: "Sound-Law Explorer" },
    ];

    const hasSelected = this.sources.some((s) => s.source === this.selectedSource);
    const sourceOptions = [
      ...(this.selectedSource && !hasSelected
        ? [{ value: this.selectedSource, label: `[${this.selectedSource}]` }]
        : []),
      ...this.sources.map((s) => ({
        value: s.source,
        label: `[${s.source}] — ${s.word_count.toLocaleString()} citations`,
      })),
    ];

    const langOptions = [
      { value: "", label: "All Languages" },
      ...this.languages.map((l) => ({ value: l.id, label: `${l.name} (${l.id})` })),
    ];

    const ruleOptions = this.phoneticRules.map((r) => ({
      value: String(r.rule_page_id),
      label: `[${r.lang}] ${r.title} (${r.example_count} ${r.example_count === 1 ? "word" : "words"})`,
    }));

    return html`
      <div class="concordance-card">
        <lustrous-segmented-control
          class="mode-switch"
          size="s"
          label="Concordance mode"
          .options=${modeOptions}
          .value=${this.mode}
          @lustrous-change=${this.handleModeChange}
        ></lustrous-segmented-control>

        ${this.mode === "root"
          ? html`
              <lustrous-text-input
                label="Etymological Root Stem (e.g. 'KAL', 'EL', 'GAL')"
                placeholder="Enter root stem..."
                leading-icon="search"
                .value=${this.rootQuery}
                @input=${this.handleRootInput}
              ></lustrous-text-input>
            `
          : this.mode === "source"
          ? html`
              <lustrous-select
                label="Primary Source Citation (e.g. PE17, Let, WJ)"
                placeholder="Select source..."
                .options=${sourceOptions}
                .value=${this.selectedSource}
                @lustrous-change=${this.handleSourceSelect}
              ></lustrous-select>
            `
          : html`
              <lustrous-flex align="end" gap="m" wrap="wrap">
                <lustrous-select
                  class="lang-select"
                  size="s"
                  label="Language"
                  .options=${langOptions}
                  .value=${this.soundLawLang}
                  @lustrous-change=${this.handleSoundLawLangChange}
                ></lustrous-select>
                <lustrous-text-input
                  class="rule-search"
                  size="s"
                  label="Filter Sound Laws (e.g. 'ae', 'lenition', 'vowel', 'nd')"
                  placeholder="Search rules or phoneme shifts..."
                  leading-icon="search"
                  .value=${this.soundLawQuery}
                  @input=${this.handleSoundLawQueryInput}
                ></lustrous-text-input>
              </lustrous-flex>

              <lustrous-flex align="end" gap="m" wrap="wrap">
                <lustrous-select
                  class="rule-search"
                  label=${`Select Sound Law (${this.phoneticRules.length} matching)`}
                  placeholder=${this.phoneticRules.length > 0 ? "Choose a sound law..." : "No matching sound laws"}
                  .options=${ruleOptions}
                  .value=${this.selectedSoundLawID ? String(this.selectedSoundLawID) : ""}
                  @lustrous-change=${this.handleSoundLawSelect}
                ></lustrous-select>
                ${this.selectedSoundLawID
                  ? html`
                      <lustrous-button
                        size="s"
                        variant="tonal"
                        icon="book"
                        @click=${this.handleInspectRule}
                      >
                        Read Rule Notes
                      </lustrous-button>
                    `
                  : ""}
              </lustrous-flex>

              <eldamo-concept-hint
                topic="sound-laws"
                heading="About Diachronic Sound Laws"
              ></eldamo-concept-hint>
            `}
      </div>
    `;
  }
}
