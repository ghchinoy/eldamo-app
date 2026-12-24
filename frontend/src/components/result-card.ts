import { LitElement, html, css } from "lit";
import { customElement, property, state } from "lit/decorators.js";
import "@ghchinoy/lustrous-lit/components/lustrous-badge";
import "@ghchinoy/lustrous-lit/components/lustrous-flex";
import "@ghchinoy/lustrous-lit/components/lustrous-pressable";
import "@ghchinoy/lustrous-lit/components/lustrous-text";
import "@ghchinoy/lustrous-lit/components/lustrous-tooltip";
import { transcribe, mapLanguageToMode } from "../services/glaemscribe";
import { describeLanguage, describeMark, describeSpeech } from "../services/lexicon-glossary";
import { tengwarStyles } from "../styles/tengwar-styles";

export interface WordEntry {
  page_id: number;
  v: string;
  l: string;
  speech: string;
  gloss: string;
  cat: string;
  mark: string;
  stem: string;
  from_v: string;
  tengwar: string;
  orthography: string;
  notes_clean: string;
  notes_raw: string;
}

export interface SearchResult {
  entry: WordEntry;
  score: number;
}

@customElement("eldamo-result-card")
export class EldamoResultCard extends LitElement {
  @property({ type: Object }) result!: SearchResult;
  @property({ type: Boolean }) showScore = false;
  @state() private tengwarText = "";

  private currentRequestId = 0;

  updated(changedProperties: Map<string, unknown>) {
    if (changedProperties.has("result") && this.result?.entry) {
      const mode = mapLanguageToMode(this.result.entry.l);
      const reqId = ++this.currentRequestId;
      transcribe(this.result.entry.v, mode)
        .then((t) => {
          if (this.currentRequestId === reqId) {
            this.tengwarText = t;
          }
        })
        .catch(() => {
          if (this.currentRequestId === reqId) {
            this.tengwarText = "";
          }
        });
    }
  }

  static styles = [
    tengwarStyles,
    css`
      :host {
        display: block;
      }

      lustrous-pressable {
        width: 100%;
      }

      lustrous-tooltip {
        --lustrous-tooltip-max-width: 260px;
      }

      .word-form {
        color: var(--eldamo-gold-bright);
      }

      .tengwar-inline {
        margin-inline-start: var(--lustrous-space-s);
        opacity: 0.9;
      }

      .gloss-row {
        margin-top: var(--lustrous-space-xs);
      }

      .notes-row {
        margin-top: var(--lustrous-space-xs);
      }

      @media (forced-colors: active) {
        lustrous-pressable {
          border: 1px solid ButtonBorder;
        }
      }
    `,
  ];

  private handleClick(e: Event) {
    e.stopPropagation();
    this.dispatchEvent(
      new CustomEvent("select-entry", {
        detail: { page_id: this.result.entry.page_id },
        bubbles: true,
        composed: true,
      })
    );
  }

  private renderScoreBadge(score: number) {
    const clampedScore = Math.min(Math.max(score, 0), 1.0);
    const percent = Math.round(clampedScore * 100);
    const tone = percent >= 85 ? "positive" : percent >= 70 ? "accent" : "default";
    return html`
      <lustrous-tooltip content="Cosine similarity to your semantic search query" delay="150">
        <lustrous-badge tone=${tone}>${percent}% match</lustrous-badge>
      </lustrous-tooltip>
    `;
  }

  render() {
    const { entry, score } = this.result;
    return html`
      <lustrous-pressable
        background="surface"
        border
        border-radius="m"
        padding="l"
        shadow="1"
        @click=${this.handleClick}
      >
        <lustrous-flex direction="column" gap="xs" width="full">
          <lustrous-flex align="baseline" justify="space-between" gap="m" wrap="wrap">
            <lustrous-flex align="baseline" gap="s" wrap="wrap">
              <lustrous-text class="word-form" variant="headline-small">${entry.v}</lustrous-text>
              ${this.tengwarText ? html`<span class="tengwar-text tengwar-inline">${this.tengwarText}</span>` : ""}
              ${entry.mark
                ? html`
                    <lustrous-tooltip content=${describeMark(entry.mark)} delay="150">
                      <lustrous-badge size="compact" tone="warning">${entry.mark}</lustrous-badge>
                    </lustrous-tooltip>
                  `
                : ""}
            </lustrous-flex>

            <lustrous-flex align="center" gap="xs" wrap="wrap">
              ${this.showScore && score > 0 ? this.renderScoreBadge(score) : ""}
              <lustrous-tooltip content=${describeLanguage(entry.l)} delay="150">
                <lustrous-badge tone="accent">${entry.l}</lustrous-badge>
              </lustrous-tooltip>
              ${entry.speech
                ? html`
                    <lustrous-tooltip content=${describeSpeech(entry.speech)} delay="150">
                      <lustrous-badge>${entry.speech}</lustrous-badge>
                    </lustrous-tooltip>
                  `
                : ""}
            </lustrous-flex>
          </lustrous-flex>

          <div class="gloss-row">
            <lustrous-text variant="body-medium-emphasized" block>
              ${entry.gloss ? entry.gloss : html`<em>(No English gloss)</em>`}
            </lustrous-text>
          </div>

          ${entry.notes_clean
            ? html`
                <div class="notes-row">
                  <lustrous-text variant="body-small" muted max-lines="2" block>
                    ${entry.notes_clean}
                  </lustrous-text>
                </div>
              `
            : ""}
        </lustrous-flex>
      </lustrous-pressable>
    `;
  }
}
