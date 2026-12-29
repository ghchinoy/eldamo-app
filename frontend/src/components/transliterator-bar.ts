import { LitElement, html, css } from "lit";
import { customElement, state } from "lit/decorators.js";
import "@ghchinoy/lustrous-lit/components/lustrous-badge";
import "@ghchinoy/lustrous-lit/components/lustrous-button";
import "@ghchinoy/lustrous-lit/components/lustrous-flex";
import "@ghchinoy/lustrous-lit/components/lustrous-grid";
import "@ghchinoy/lustrous-lit/components/lustrous-select";
import "@ghchinoy/lustrous-lit/components/lustrous-text";
import "@ghchinoy/lustrous-lit/components/lustrous-text-area";
import { invokeApi, ProsodyWordAnalysis } from "../api";
import { transcribe, MODES, CHARSETS } from "../services/glaemscribe";
import { tengwarStyles } from "../styles/tengwar-styles";
import "./concept-hint";
import { disableAutocorrectInRoot } from "../utils/disable-autocorrect";

function modeToProsodyLang(modeId: string): string {
  const lower = (modeId || "").toLowerCase();
  if (lower.startsWith("quenya")) return "q";
  if (lower.startsWith("sindarin") || lower.startsWith("beleriand")) return "s";
  return "";
}

@customElement("eldamo-transliterator-bar")
export class EldamoTransliteratorBar extends LitElement {
  @state() private inputText = "Elen síla lúmenn' omentielvo";
  @state() private selectedMode = "quenya-tengwar-classical";
  @state() private selectedCharset = "tengwar_guni_annatar";
  @state() private outputText = "";
  @state() private prosodyWords: ProsodyWordAnalysis[] = [];
  @state() private copied = false;
  private currentRequestId = 0;

  static styles = [
    tengwarStyles,
    css`
      :host {
        display: block;
      }

      .container {
        display: flex;
        flex-direction: column;
        gap: var(--lustrous-space-xl);
        background-color: var(--lustrous-color-surface);
        border: 1px solid var(--lustrous-color-outline-variant);
        border-radius: var(--lustrous-radius-m);
        padding: var(--lustrous-space-2xl);
      }

      .title {
        color: var(--eldamo-gold-bright);
      }

      .output-box {
        background-color: var(--lustrous-color-surface-container-low);
        border: 1px solid var(--lustrous-color-outline-variant);
        border-radius: var(--lustrous-radius-m);
        padding: var(--lustrous-space-2xl);
        min-height: 110px;
        display: flex;
        flex-direction: column;
        justify-content: center;
        align-items: center;
        text-align: center;
        position: relative;
        gap: var(--lustrous-space-m);
      }

      .tengwar-rendered {
        font-size: 2.4rem;
        line-height: 1.4;
        color: var(--eldamo-gold-bright);
        word-break: break-all;
      }

      .raw-code {
        font-family: var(--lustrous-font-code);
        font-size: 0.75rem;
        color: var(--lustrous-color-on-surface-variant);
      }

      .copy-btn {
        position: absolute;
        top: var(--lustrous-space-m);
        inset-inline-end: var(--lustrous-space-m);
      }

      .prosody-panel {
        background-color: var(--lustrous-color-surface-container-low);
        border: 1px solid var(--lustrous-color-outline-variant);
        border-radius: var(--lustrous-radius-m);
        padding: var(--lustrous-space-l);
        display: flex;
        flex-direction: column;
        gap: var(--lustrous-space-m);
      }

      .prosody-phrase {
        font-size: 1.15rem;
        font-weight: 600;
        letter-spacing: 0.02em;
        color: var(--eldamo-gold-bright);
      }

      .prosody-ipa {
        font-family: var(--lustrous-font-code);
        font-size: 0.82rem;
        color: var(--lustrous-color-on-surface-variant);
      }

      .word-chips {
        display: flex;
        flex-wrap: wrap;
        gap: var(--lustrous-space-m);
      }

      .word-group {
        display: inline-flex;
        align-items: center;
        gap: var(--lustrous-space-xs);
        padding-block: var(--lustrous-space-xs);
        padding-inline: var(--lustrous-space-s);
        border-radius: var(--lustrous-radius-s);
        background-color: var(--lustrous-color-surface);
        border: 1px solid var(--lustrous-color-outline-variant);
      }

      .syl-pill {
        display: inline-flex;
        flex-direction: column;
        align-items: center;
        padding-block: 2px;
        padding-inline: var(--lustrous-space-xs);
        border-radius: var(--lustrous-radius-xs);
      }

      .syl-pill.stressed {
        background-color: var(--lustrous-color-primary-container);
        color: var(--lustrous-color-on-primary-container);
      }

      .syl-txt {
        font-size: 0.85rem;
        font-weight: 600;
      }

      .syl-wt {
        font-size: 0.65rem;
        color: var(--lustrous-color-on-surface-variant);
      }

      .syl-pill.stressed .syl-wt {
        color: var(--lustrous-color-on-primary-container);
      }
    `,
  ];

  connectedCallback() {
    super.connectedCallback();
    this.updateTranscription();
  }

  private async updateTranscription() {
    const reqId = ++this.currentRequestId;
    try {
      const res = await transcribe(this.inputText, this.selectedMode, this.selectedCharset);
      if (this.currentRequestId === reqId) {
        this.outputText = res;
      }
    } catch (err) {
      console.error("Transcription error:", err);
      if (this.currentRequestId === reqId) {
        this.outputText = "";
      }
    }

    const prosodyLang = modeToProsodyLang(this.selectedMode);
    if (!prosodyLang || !this.inputText.trim()) {
      if (this.currentRequestId === reqId) {
        this.prosodyWords = [];
      }
      return;
    }
    try {
      const analyses = await invokeApi<ProsodyWordAnalysis[]>("analyze_prosody", {
        text: this.inputText,
        lang: prosodyLang,
      });
      if (this.currentRequestId === reqId && Array.isArray(analyses)) {
        this.prosodyWords = analyses.filter((w) => w.supported && w.components?.length > 0);
      }
    } catch {
      if (this.currentRequestId === reqId) {
        this.prosodyWords = [];
      }
    }
  }

  private handleInput(e: Event) {
    const target = e.target as HTMLTextAreaElement;
    this.inputText = target.value;
    this.updateTranscription();
  }

  private handleModeChange(e: CustomEvent<{ value: string }>) {
    this.selectedMode = e.detail.value;
    this.updateTranscription();
  }

  private handleCharsetChange(e: CustomEvent<{ value: string }>) {
    this.selectedCharset = e.detail.value;
    this.updateTranscription();
  }

  private setPreset(text: string, mode: string) {
    this.inputText = text;
    this.selectedMode = mode;
    this.updateTranscription();
  }

  private handleCopy() {
    if (!this.outputText) return;
    navigator.clipboard.writeText(this.outputText);
    this.copied = true;
    setTimeout(() => {
      this.copied = false;
    }, 2000);
  }

  protected updated() {
    disableAutocorrectInRoot(this.shadowRoot);
  }

  render() {
    const modeOptions = MODES.map((m) => ({ value: m.id, label: m.name }));
    const charsetOptions = CHARSETS.map((c) => ({ value: c.id, label: c.name }));

    return html`
      <div class="container">
        <lustrous-flex align="center" justify="space-between" gap="m" wrap="wrap">
          <lustrous-text class="title" variant="headline-medium" heading="2">
            Tengwar Transliterator
          </lustrous-text>
          <lustrous-badge>Glaemscribe Engine</lustrous-badge>
        </lustrous-flex>

        <lustrous-grid columns="2" mobile-columns="1" gap="l">
          <lustrous-select
            label="Transcription Mode"
            .options=${modeOptions}
            .value=${this.selectedMode}
            @lustrous-change=${this.handleModeChange}
          ></lustrous-select>

          <lustrous-select
            label="Font / Encoding"
            .options=${charsetOptions}
            .value=${this.selectedCharset}
            @lustrous-change=${this.handleCharsetChange}
          ></lustrous-select>
        </lustrous-grid>

        <lustrous-flex align="center" gap="s" wrap="wrap">
          <lustrous-text variant="body-small" muted>Sample Presets:</lustrous-text>
          <lustrous-button
            size="xs"
            variant="tonal"
            @click=${() => this.setPreset("Elen síla lúmenn' omentielvo", "quenya-tengwar-classical")}
          >
            Quenya: Elen síla…
          </lustrous-button>
          <lustrous-button
            size="xs"
            variant="tonal"
            @click=${() => this.setPreset("A Elbereth Gilthoniel", "sindarin-tengwar-general_use")}
          >
            Sindarin: A Elbereth…
          </lustrous-button>
          <lustrous-button
            size="xs"
            variant="tonal"
            @click=${() => this.setPreset("Ash nazg durbatulûk", "blackspeech-tengwar-general_use")}
          >
            Black Speech: Ash nazg…
          </lustrous-button>
          <lustrous-button
            size="xs"
            variant="tonal"
            @click=${() => this.setPreset("Ennyn Durin Aran Moria", "sindarin-tengwar-beleriand")}
          >
            Beleriand: Doors of Durin
          </lustrous-button>
        </lustrous-flex>

        <lustrous-text-area
          label="Input Text (Latin Transliteration)"
          rows="2"
          auto-grow
          .value=${this.inputText}
          @input=${this.handleInput}
        ></lustrous-text-area>

        <div class="output-box">
          <lustrous-button
            class="copy-btn"
            size="xs"
            variant="outline"
            icon=${this.copied ? "check" : "copy"}
            ?disabled=${!this.outputText}
            @click=${this.handleCopy}
          >
            ${this.copied ? "Copied" : "Copy Output"}
          </lustrous-button>

          <div class="tengwar-rendered tengwar-text">
            ${this.outputText || html`<lustrous-text variant="body-medium" muted>(Enter text to transcribe)</lustrous-text>`}
          </div>

          ${this.outputText ? html`<div class="raw-code">Raw Font Sequence: ${this.outputText}</div>` : ""}
        </div>

        ${this.prosodyWords.length > 0
          ? html`
              <div class="prosody-panel">
                <eldamo-concept-hint
                  topic="prosody"
                  heading="Syllables, Weight & Stress (Appendix E)"
                ></eldamo-concept-hint>
                <lustrous-flex align="baseline" justify="space-between" gap="m" wrap="wrap">
                  <span class="prosody-phrase">
                    ${this.prosodyWords.map((w) => w.formatted).join("  ")}
                  </span>
                  <span class="prosody-ipa">
                    /${this.prosodyWords.map((w) => w.ipa).join(" ")}/
                  </span>
                </lustrous-flex>
                <div class="word-chips">
                  ${this.prosodyWords.map(
                    (w) => html`
                      <div class="word-group">
                        ${w.components.map((comp) =>
                          comp.syllables.map(
                            (syl) => html`
                              <div class="syl-pill ${syl.is_stressed ? "stressed" : ""}">
                                <span class="syl-txt">${syl.is_stressed ? syl.text.toUpperCase() : syl.text}</span>
                                <span class="syl-wt">${syl.weight}</span>
                              </div>
                            `
                          )
                        )}
                      </div>
                    `
                  )}
                </div>
              </div>
            `
          : ""}
      </div>
    `;
  }
}
