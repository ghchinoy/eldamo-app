import { LitElement, html, css } from "lit";
import { customElement, state } from "lit/decorators.js";
import "@ghchinoy/lustrous-lit/components/lustrous-badge";
import "@ghchinoy/lustrous-lit/components/lustrous-button";
import "@ghchinoy/lustrous-lit/components/lustrous-flex";
import "@ghchinoy/lustrous-lit/components/lustrous-grid";
import "@ghchinoy/lustrous-lit/components/lustrous-select";
import "@ghchinoy/lustrous-lit/components/lustrous-text";
import "@ghchinoy/lustrous-lit/components/lustrous-text-area";
import { transcribe, MODES, CHARSETS } from "../services/glaemscribe";
import { tengwarStyles } from "../styles/tengwar-styles";

@customElement("eldamo-transliterator-bar")
export class EldamoTransliteratorBar extends LitElement {
  @state() private inputText = "Elen síla lúmenn' omentielvo";
  @state() private selectedMode = "quenya-tengwar-classical";
  @state() private selectedCharset = "tengwar_guni_annatar";
  @state() private outputText = "";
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
            @click=${() => this.setPreset("The Lord of the Rings", "english-tengwar-espeak")}
          >
            English: Lord of the Rings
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
      </div>
    `;
  }
}
