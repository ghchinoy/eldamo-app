import { LitElement, html, css } from "lit";
import { customElement, property } from "lit/decorators.js";
import "@ghchinoy/lustrous-lit/components/lustrous-segmented-control";
import "@ghchinoy/lustrous-lit/components/lustrous-select";
import "@ghchinoy/lustrous-lit/components/lustrous-text-input";
import { SourceMeta } from "../api";

@customElement("eldamo-concordance-bar")
export class EldamoConcordanceBar extends LitElement {
  @property({ type: Array }) sources: SourceMeta[] = [];
  @property({ type: String }) mode: "root" | "source" = "root";
  @property({ type: String }) rootQuery = "KAL";
  @property({ type: String }) selectedSource = "PE17";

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
  `;

  private handleModeChange(e: CustomEvent<{ value: string }>) {
    this.mode = e.detail.value as "root" | "source";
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

  private emitConcordanceChange() {
    this.dispatchEvent(
      new CustomEvent("concordance-change", {
        detail: {
          mode: this.mode,
          query: this.mode === "root" ? this.rootQuery : this.selectedSource,
        },
        bubbles: true,
        composed: true,
      })
    );
  }

  render() {
    const modeOptions = [
      { value: "root", label: "Root Stem Concordance" },
      { value: "source", label: "Bibliographic Source Citations" },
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
          : html`
              <lustrous-select
                label="Primary Source Citation (e.g. PE17, Let, WJ)"
                placeholder="Select source..."
                .options=${sourceOptions}
                .value=${this.selectedSource}
                @lustrous-change=${this.handleSourceSelect}
              ></lustrous-select>
            `}
      </div>
    `;
  }
}
