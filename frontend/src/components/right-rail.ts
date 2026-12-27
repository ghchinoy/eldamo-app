import { LitElement, html, css } from "lit";
import { customElement, property, state } from "lit/decorators.js";
import "@ghchinoy/lustrous-lit/components/lustrous-badge";
import "@ghchinoy/lustrous-lit/components/lustrous-button";
import "@ghchinoy/lustrous-lit/components/lustrous-flex";
import "@ghchinoy/lustrous-lit/components/lustrous-icon-button";
import "@ghchinoy/lustrous-lit/components/lustrous-link";
import "@ghchinoy/lustrous-lit/components/lustrous-side-panel";
import "@ghchinoy/lustrous-lit/components/lustrous-spinner";
import "@ghchinoy/lustrous-lit/components/lustrous-text";
import "@ghchinoy/lustrous-lit/components/lustrous-tooltip";
import { BrowseResult, CitationBundle, FullEntryDetail, invokeApi, openExternalUrl, ProsodyWordAnalysis } from "../api";
import { transcribe, mapLanguageToMode } from "../services/glaemscribe";
import { describeLanguage, describeMark, describeSpeech } from "../services/lexicon-glossary";
import { tengwarStyles } from "../styles/tengwar-styles";
import { WordEntry } from "./result-card";
import "./concept-hint";

interface AttestationRef {
  source: string;
  v: string;
  gloss: string;
}

interface AttestationGroup {
  work: string;
  items: AttestationRef[];
}

const PRIMARY_SOURCE_PRIORITY = [
  "LotR", "S", "UT", "Let", "RGEO",
  "PE17", "PE18", "PE19", "PE21", "PE22",
  "VT47", "VT48", "VT49", "WJ", "PM", "MR",
  "Ety", "SD", "LR",
];

function extractSourceWork(source: string): string {
  const trimmed = (source || "").trim();
  if (!trimmed) return "Other";
  const slashIdx = trimmed.indexOf("/");
  if (slashIdx > 0) return trimmed.slice(0, slashIdx).trim();
  const spaceIdx = trimmed.indexOf(" ");
  if (spaceIdx > 0) return trimmed.slice(0, spaceIdx).trim();
  return trimmed;
}

function groupAttestations(refs: AttestationRef[]): AttestationGroup[] {
  const map = new Map<string, AttestationRef[]>();
  for (const r of refs) {
    const work = extractSourceWork(r.source);
    const list = map.get(work);
    if (list) {
      list.push(r);
    } else {
      map.set(work, [r]);
    }
  }
  const priorityIndex = (work: string) => {
    const idx = PRIMARY_SOURCE_PRIORITY.indexOf(work);
    return idx === -1 ? PRIMARY_SOURCE_PRIORITY.length : idx;
  };
  return Array.from(map.entries())
    .map(([work, items]) => ({ work, items }))
    .sort((a, b) => {
      const pa = priorityIndex(a.work);
      const pb = priorityIndex(b.work);
      if (pa !== pb) return pa - pb;
      if (b.items.length !== a.items.length) return b.items.length - a.items.length;
      return a.work.localeCompare(b.work);
    });
}

const NON_LEXICAL_SPEECH = new Set(["grammar", "phonetic-rule", "phonetics", "phoneme", "text"]);

@customElement("eldamo-right-rail")
export class EldamoRightRail extends LitElement {
  @property({ type: Object }) detail: FullEntryDetail | null = null;
  @property({ type: Boolean }) loading = false;
  @property({ type: Boolean, reflect: true }) open = false;

  @state() private tengwarText = "";
  @state() private prosodyWords: ProsodyWordAnalysis[] = [];
  @state() private showAllAttestations = false;
  @state() private showAllInflections = false;
  @state() private showAllUsedIn = false;
  @state() private extraUsedIn: WordEntry[] | null = null;
  @state() private loadingUsedIn = false;
  @state() private copiedCitation: "" | "markdown" | "plain" | "bibtex" = "";
  private currentRequestId = 0;

  static styles = [
    tengwarStyles,
    css`
      :host {
        display: block;
        height: 100%;
        flex: 0 0 auto;
        min-width: 0;
      }

      :host(:not([open])) {
        display: none;
      }

      :host([open]) {
        width: clamp(320px, 30vw, 390px);
        max-width: 390px;
      }

      lustrous-side-panel {
        height: 100%;
        width: 100%;
      }

      lustrous-tooltip {
        --lustrous-tooltip-max-width: 260px;
      }

      .rail-header {
        padding-block: var(--lustrous-space-s);
        padding-inline: var(--lustrous-space-l);
        border-bottom: 1px solid var(--lustrous-color-outline-variant);
      }

      .rail-body {
        padding: var(--lustrous-space-l);
      }

      .rail-title {
        color: var(--eldamo-gold-bright);
      }

      .headword {
        color: var(--eldamo-gold-bright);
        overflow-wrap: break-word;
      }

      .tengwar-sub {
        font-size: 1.35rem;
        overflow-wrap: break-word;
      }

      .section-title {
        color: var(--eldamo-gold);
        border-bottom: 1px solid var(--lustrous-color-outline-variant);
        padding-bottom: var(--lustrous-space-xs);
      }

      .notes-text {
        white-space: pre-wrap;
        overflow-wrap: break-word;
      }

      .relation-item {
        padding-block: var(--lustrous-space-s);
        padding-inline: var(--lustrous-space-m);
        border-radius: var(--lustrous-radius-s);
        background-color: var(--lustrous-color-surface-container-high);
        display: flex;
        align-items: center;
        justify-content: space-between;
        flex-wrap: wrap;
        gap: var(--lustrous-space-xs);
        overflow-wrap: break-word;
      }

      .source-cite {
        font-family: var(--lustrous-font-code);
        font-size: 0.75rem;
        color: var(--lustrous-color-primary);
      }

      .element-formula {
        display: flex;
        flex-wrap: wrap;
        align-items: center;
        gap: var(--lustrous-space-xs);
      }

      .element-chip {
        display: inline-flex;
        align-items: center;
        gap: var(--lustrous-space-xs);
        padding-block: var(--lustrous-space-xs);
        padding-inline: var(--lustrous-space-s);
        border-radius: var(--lustrous-radius-s);
        background-color: var(--lustrous-color-surface-container-high);
        border: 1px solid var(--lustrous-color-outline-variant);
      }

      .element-plus {
        color: var(--lustrous-color-on-surface-variant);
        font-weight: 600;
      }

      .inflection-table {
        display: flex;
        flex-direction: column;
        border: 1px solid var(--lustrous-color-outline-variant);
        border-radius: var(--lustrous-radius-s);
        overflow: hidden;
        background-color: var(--lustrous-color-surface-container-low);
      }

      .inflection-row {
        display: flex;
        flex-direction: column;
        gap: 2px;
        padding-block: var(--lustrous-space-xs);
        padding-inline: var(--lustrous-space-m);
        border-top: 1px solid var(--lustrous-color-outline-variant);
        overflow-wrap: break-word;
      }

      .inflection-row:first-child {
        border-top: none;
      }

      .inflection-head {
        display: flex;
        align-items: baseline;
        justify-content: space-between;
        gap: var(--lustrous-space-s);
        flex-wrap: wrap;
      }

      .inflection-surface {
        font-weight: 600;
        color: var(--eldamo-gold-bright);
      }

      .prosody-card {
        display: flex;
        flex-direction: column;
        gap: var(--lustrous-space-s);
        padding-block: var(--lustrous-space-s);
        padding-inline: var(--lustrous-space-m);
        border-radius: var(--lustrous-radius-s);
        background-color: var(--lustrous-color-surface-container-low);
        border: 1px solid var(--lustrous-color-outline-variant);
      }

      .prosody-headline {
        display: flex;
        align-items: baseline;
        justify-content: space-between;
        gap: var(--lustrous-space-s);
        flex-wrap: wrap;
      }

      .prosody-formatted {
        font-weight: 600;
        font-size: 0.95rem;
        letter-spacing: 0.02em;
        color: var(--eldamo-gold-bright);
      }

      .prosody-ipa {
        font-family: var(--lustrous-font-code);
        font-size: 0.78rem;
        color: var(--lustrous-color-on-surface-variant);
      }

      .syllable-strip {
        display: flex;
        flex-wrap: wrap;
        align-items: center;
        gap: var(--lustrous-space-xs);
      }

      .syllable-chip {
        display: inline-flex;
        flex-direction: column;
        align-items: center;
        padding-block: 3px;
        padding-inline: var(--lustrous-space-s);
        border-radius: var(--lustrous-radius-xs);
        background-color: var(--lustrous-color-surface-container-high);
        border: 1px solid var(--lustrous-color-outline-variant);
      }

      .syllable-chip.stressed {
        border-color: var(--eldamo-gold);
        background-color: var(--lustrous-color-primary-container);
      }

      .syllable-text {
        font-size: 0.85rem;
        font-weight: 600;
        color: var(--lustrous-color-on-surface);
      }

      .syllable-chip.stressed .syllable-text {
        color: var(--lustrous-color-on-primary-container);
      }

      .syllable-weight {
        font-size: 0.68rem;
        color: var(--lustrous-color-on-surface-variant);
      }

      .cite-card {
        display: flex;
        flex-direction: column;
        gap: var(--lustrous-space-s);
        padding-block: var(--lustrous-space-s);
        padding-inline: var(--lustrous-space-m);
        border-radius: var(--lustrous-radius-s);
        background-color: var(--lustrous-color-surface-container-low);
        border: 1px solid var(--lustrous-color-outline-variant);
      }

      .cite-links {
        display: flex;
        flex-wrap: wrap;
        gap: var(--lustrous-space-m);
        font-size: 0.78rem;
      }

      .source-meta-line {
        display: flex;
        align-items: baseline;
        justify-content: space-between;
        gap: var(--lustrous-space-s);
        flex-wrap: wrap;
        font-size: 0.75rem;
        color: var(--lustrous-color-on-surface-variant);
      }

      .attestation-group {
        display: flex;
        flex-direction: column;
        gap: var(--lustrous-space-xs);
        padding-block: var(--lustrous-space-s);
        padding-inline: var(--lustrous-space-m);
        border-radius: var(--lustrous-radius-s);
        background-color: var(--lustrous-color-surface-container-low);
        border: 1px solid var(--lustrous-color-outline-variant);
      }

      .attestation-row {
        display: flex;
        flex-direction: column;
        gap: 2px;
        padding-block: var(--lustrous-space-xs);
        border-top: 1px solid var(--lustrous-color-outline-variant);
        overflow-wrap: break-word;
      }

      .attestation-row:first-of-type {
        border-top: none;
        padding-top: 0;
      }

      .loader-wrap {
        display: flex;
        justify-content: center;
        padding-block: var(--lustrous-space-3xl);
      }

      .empty-state {
        text-align: center;
        padding-block: var(--lustrous-space-3xl);
        padding-inline: var(--lustrous-space-l);
      }
    `,
  ];

  updated(changedProperties: Map<string, unknown>) {
    if (changedProperties.has("detail") && this.detail?.entry) {
      this.showAllAttestations = false;
      this.showAllInflections = false;
      this.showAllUsedIn = false;
      this.extraUsedIn = null;
      this.loadingUsedIn = false;
      this.copiedCitation = "";
      this.prosodyWords = [];
      const mode = mapLanguageToMode(this.detail.entry.l);
      const reqId = ++this.currentRequestId;
      transcribe(this.detail.entry.v, mode)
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

      const speechKey = (this.detail.entry.speech || "").trim().toLowerCase();
      if (!NON_LEXICAL_SPEECH.has(speechKey)) {
        invokeApi<ProsodyWordAnalysis[]>("analyze_prosody", {
          text: this.detail.entry.v,
          lang: this.detail.entry.l,
        })
          .then((res) => {
            if (this.currentRequestId === reqId && Array.isArray(res)) {
              this.prosodyWords = res.filter((w) => w.supported && w.components?.length > 0);
            }
          })
          .catch(() => {
            if (this.currentRequestId === reqId) {
              this.prosodyWords = [];
            }
          });
      }
    }
  }

  private handleClose() {
    this.dispatchEvent(new CustomEvent("close-rail", { bubbles: true, composed: true }));
  }

  private handleCloseRequest(e: Event) {
    if (e.target !== e.currentTarget) return;
    this.handleClose();
  }

  private handleNavigateRef(pageID: number) {
    this.dispatchEvent(
      new CustomEvent("select-entry", {
        detail: { page_id: pageID },
        bubbles: true,
        composed: true,
      })
    );
  }

  private handleOpenConcordanceSource(source: string) {
    this.dispatchEvent(
      new CustomEvent("open-concordance-source", {
        detail: { source },
        bubbles: true,
        composed: true,
      })
    );
  }

  private handleOpenCognateMatrix(pageID: number) {
    this.dispatchEvent(
      new CustomEvent("open-cognate-matrix", {
        detail: { page_id: pageID },
        bubbles: true,
        composed: true,
      })
    );
  }

  private async handleCopyCitation(format: "markdown" | "plain" | "bibtex") {
    const entry = this.detail?.entry;
    if (!entry) return;
    let text = "";
    try {
      const bundle = await invokeApi<CitationBundle | null>("get_entry_citations", { page_id: entry.page_id });
      if (bundle) {
        text = format === "markdown" ? bundle.markdown : format === "plain" ? bundle.plain : bundle.bibtex;
      }
    } catch (e) {
      console.warn("Failed to fetch citation bundle:", e);
    }
    if (!text) {
      const url = this.detail?.eldamo_url || `https://eldamo.org/content/words/word-${entry.page_id}.html`;
      text = `Strack, Paul. Eldamo, "${entry.v}" (${entry.l}), ${url} (CC BY 4.0).`;
    }
    try {
      await navigator.clipboard.writeText(text);
      this.copiedCitation = format;
      window.setTimeout(() => {
        if (this.copiedCitation === format) {
          this.copiedCitation = "";
        }
      }, 2000);
    } catch (e) {
      console.warn("Clipboard write failed:", e);
    }
  }

  private async handleExpandUsedIn() {
    const entry = this.detail?.entry;
    if (!entry) return;
    this.showAllUsedIn = true;
    const total = this.detail?.used_in_count || 0;
    const initial = this.detail?.used_in_compounds || [];
    if (total <= initial.length || this.extraUsedIn !== null || this.loadingUsedIn) {
      return;
    }
    this.loadingUsedIn = true;
    const reqId = this.currentRequestId;
    try {
      const res = await invokeApi<BrowseResult>("get_compounds_by_element", {
        element_v: entry.v,
        lang: entry.l,
        page: 1,
        page_size: 100,
      });
      if (this.currentRequestId === reqId && Array.isArray(res?.entries)) {
        this.extraUsedIn = res.entries.filter((c) => c.page_id !== entry.page_id);
      }
    } catch (e) {
      console.warn("Failed to load full reverse compounds:", e);
    } finally {
      if (this.currentRequestId === reqId) {
        this.loadingUsedIn = false;
      }
    }
  }

  render() {
    const entry = this.detail?.entry;
    const refs = this.detail?.refs || [];
    const derivations = this.detail?.derivations || [];
    const cognates = this.detail?.cognates || [];
    const children = this.detail?.children || [];
    const elements = this.detail?.elements || [];
    const inflections = this.detail?.inflections || [];
    const relations = this.detail?.relations || [];
    const soundChanges = this.detail?.sound_changes || [];
    const usedInAll = this.extraUsedIn ?? this.detail?.used_in_compounds ?? [];
    const usedInCount = this.detail?.used_in_count || usedInAll.length;
    const canCompareMatrix = Boolean(
      entry && (cognates.length > 0 || derivations.length > 0 || entry.from_v || entry.speech === "root" || relations.length > 0)
    );

    return html`
      <lustrous-side-panel
        ?open=${this.open}
        label="Entry Details"
        presentation="split"
        side="inline-end"
        margin="none"
        border-radius="none"
        @lustrous-close-request=${this.handleCloseRequest}
      >
        <div slot="header" class="rail-header">
          <lustrous-flex align="center" justify="space-between" width="full">
            <lustrous-text class="rail-title" variant="body-medium-emphasized" heading="2">Entry Details</lustrous-text>
            <lustrous-icon-button
              icon="close"
              size="s"
              aria-label="Close Entry Details"
              @click=${this.handleClose}
            ></lustrous-icon-button>
          </lustrous-flex>
        </div>

        <div class="rail-body">
          ${this.loading
            ? html`
                <div class="loader-wrap">
                  <lustrous-spinner label="Loading entry details"></lustrous-spinner>
                </div>
              `
            : entry
            ? html`
                <lustrous-flex direction="column" gap="l">
                  <lustrous-flex direction="column" gap="xs">
                    <lustrous-text class="headword" variant="headline-small" block>${entry.v}</lustrous-text>
                  ${this.tengwarText
                    ? html`<div class="tengwar-text tengwar-sub">${this.tengwarText}</div>`
                    : ""}
                  <lustrous-flex align="center" gap="xs" wrap="wrap" margin-top="xs">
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
                    ${entry.mark
                      ? html`
                          <lustrous-tooltip content=${describeMark(entry.mark)} delay="150">
                            <lustrous-badge tone="warning">${entry.mark}</lustrous-badge>
                          </lustrous-tooltip>
                        `
                      : ""}
                  </lustrous-flex>
                </lustrous-flex>

                <lustrous-flex direction="column" gap="xs">
                  <lustrous-text class="section-title" variant="overline" block>Gloss / Translation</lustrous-text>
                  <lustrous-text class="notes-text" variant="body-medium" block>${(entry.gloss || "").trim() || "(No direct gloss)"}</lustrous-text>
                </lustrous-flex>

                ${this.prosodyWords.length > 0
                  ? html`
                      <lustrous-flex direction="column" gap="xs">
                        <eldamo-concept-hint
                          topic="prosody"
                          heading="Syllables & Stress"
                        ></eldamo-concept-hint>
                        <div class="prosody-card">
                          <div class="prosody-headline">
                            <span class="prosody-formatted">
                              ${this.prosodyWords.map((w) => w.formatted).join(" ")}
                            </span>
                            <span class="prosody-ipa">
                              /${this.prosodyWords.map((w) => w.ipa).join(" ")}/
                            </span>
                          </div>
                          ${this.prosodyWords.length === 1
                            ? html`
                                <div class="syllable-strip">
                                  ${this.prosodyWords[0].components.map((comp, cIdx) => html`
                                    ${cIdx > 0 ? html`<span class="element-plus" aria-hidden="true">-</span>` : ""}
                                    ${comp.syllables.map(
                                      (syl) => html`
                                        <div class="syllable-chip ${syl.is_stressed ? "stressed" : ""}">
                                          <span class="syllable-text">
                                            ${syl.is_stressed ? syl.text.toUpperCase() : syl.text}
                                          </span>
                                          <span class="syllable-weight">${syl.weight}</span>
                                        </div>
                                      `
                                    )}
                                  `)}
                                </div>
                              `
                            : ""}
                        </div>
                      </lustrous-flex>
                    `
                  : ""}

                ${entry.notes_clean
                  ? html`
                      <lustrous-flex direction="column" gap="xs">
                        <lustrous-text class="section-title" variant="overline" block>Etymology &amp; Notes</lustrous-text>
                        <lustrous-text class="notes-text" variant="body-small" block>${entry.notes_clean.trim()}</lustrous-text>
                      </lustrous-flex>
                    `
                  : ""}

                ${elements.length > 0
                  ? html`
                      <lustrous-flex direction="column" gap="xs">
                        <eldamo-concept-hint
                          topic="compound-elements"
                          heading=${`Compound Elements (${elements.length})`}
                        ></eldamo-concept-hint>
                        <div class="element-formula">
                          ${elements.map(
                            (el, idx) => html`
                              ${idx > 0 ? html`<span class="element-plus" aria-hidden="true">+</span>` : ""}
                              <div class="element-chip">
                                <lustrous-text variant="body-small">
                                  ${el.resolved_page_id
                                    ? html`
                                        <lustrous-link
                                          variant="primary"
                                          underline="always"
                                          @click=${() => this.handleNavigateRef(el.resolved_page_id!)}
                                        >
                                          ${el.element_v}
                                        </lustrous-link>
                                      `
                                    : html`<strong>${el.element_v}</strong>`}
                                </lustrous-text>
                                ${el.resolved_gloss
                                  ? html`<lustrous-text variant="caption" muted>“${el.resolved_gloss}”</lustrous-text>`
                                  : ""}
                                ${el.form
                                  ? html`<lustrous-badge size="compact">${el.form}</lustrous-badge>`
                                  : ""}
                              </div>
                            `
                          )}
                        </div>
                      </lustrous-flex>
                    `
                  : ""}

                ${usedInAll.length > 0
                  ? (() => {
                      const visible = this.showAllUsedIn ? usedInAll : usedInAll.slice(0, 6);
                      const remaining = Math.max(0, usedInCount - visible.length);
                      return html`
                        <lustrous-flex direction="column" gap="xs">
                          <eldamo-concept-hint
                            topic="used-in-compounds"
                            heading=${`Used in Compounds (${usedInCount})`}
                          ></eldamo-concept-hint>
                          ${visible.map(
                            (comp) => html`
                              <div class="relation-item">
                                <lustrous-link
                                  variant="primary"
                                  underline="always"
                                  @click=${() => this.handleNavigateRef(comp.page_id)}
                                >
                                  ${comp.v} (${comp.l})
                                </lustrous-link>
                                <lustrous-text variant="caption" muted>${comp.gloss || ""}</lustrous-text>
                              </div>
                            `
                          )}
                          ${remaining > 0 && !this.showAllUsedIn
                            ? html`
                                <lustrous-button
                                  size="xs"
                                  variant="outline"
                                  @click=${this.handleExpandUsedIn}
                                >
                                  Show all ${usedInCount} compounds
                                </lustrous-button>
                              `
                            : this.loadingUsedIn
                            ? html`<lustrous-spinner size="s" label="Loading compounds"></lustrous-spinner>`
                            : this.showAllUsedIn && usedInAll.length > 6
                            ? html`
                                <lustrous-button
                                  size="xs"
                                  variant="outline"
                                  @click=${() => (this.showAllUsedIn = false)}
                                >
                                  Collapse compounds
                                </lustrous-button>
                              `
                            : ""}
                        </lustrous-flex>
                      `;
                    })()
                  : ""}

                ${inflections.length > 0
                  ? (() => {
                      const maxVisible = 8;
                      const visible = this.showAllInflections ? inflections : inflections.slice(0, maxVisible);
                      const hiddenCount = inflections.length - visible.length;
                      return html`
                        <lustrous-flex direction="column" gap="xs">
                          <eldamo-concept-hint
                            topic="inflections"
                            heading=${`Attested Inflections (${inflections.length})`}
                          ></eldamo-concept-hint>
                          <div class="inflection-table">
                            ${visible.map(
                              (inf) => html`
                                <div class="inflection-row">
                                  <div class="inflection-head">
                                    <lustrous-text variant="body-small">
                                      <span class="inflection-surface">${inf.surface_v}</span>
                                    </lustrous-text>
                                    <lustrous-badge size="compact">${inf.form}</lustrous-badge>
                                  </div>
                                  ${inf.gloss || inf.ref_source
                                    ? html`
                                        <lustrous-text variant="caption" muted>
                                          ${inf.ref_source ? html`<span class="source-cite">[${inf.ref_source}]</span> ` : ""}${inf.gloss || ""}
                                        </lustrous-text>
                                      `
                                    : ""}
                                </div>
                              `
                            )}
                          </div>
                          ${hiddenCount > 0
                            ? html`
                                <lustrous-button
                                  size="xs"
                                  variant="outline"
                                  @click=${() => (this.showAllInflections = true)}
                                >
                                  Show ${hiddenCount} more ${hiddenCount === 1 ? "inflection" : "inflections"}
                                </lustrous-button>
                              `
                            : inflections.length > maxVisible
                            ? html`
                                <lustrous-button
                                  size="xs"
                                  variant="outline"
                                  @click=${() => (this.showAllInflections = false)}
                                >
                                  Collapse inflections
                                </lustrous-button>
                              `
                            : ""}
                        </lustrous-flex>
                      `;
                    })()
                  : ""}

                ${soundChanges.length > 0
                  ? html`
                      <lustrous-flex direction="column" gap="xs">
                        <eldamo-concept-hint
                          topic="sound-laws"
                          heading=${`Diachronic Sound Changes (${soundChanges.length})`}
                        ></eldamo-concept-hint>
                        <div class="inflection-table">
                          ${soundChanges.slice(0, 10).map(
                            (sc) => html`
                              <div class="inflection-row">
                                <div class="inflection-head">
                                  <lustrous-text variant="body-small">
                                    ${sc.start_stage ? html`${sc.start_stage} → ` : ""}
                                    <span class="inflection-surface">${sc.result_stage}</span>
                                  </lustrous-text>
                                  ${sc.rule_page_id
                                    ? html`
                                        <lustrous-link
                                          variant="primary"
                                          underline="always"
                                          @click=${() => this.handleNavigateRef(sc.rule_page_id!)}
                                        >
                                          ${sc.rule_from ? `${sc.rule_from} → ${sc.rule_to}` : sc.rule_to}
                                        </lustrous-link>
                                      `
                                    : html`
                                        <lustrous-badge size="compact">
                                          ${sc.rule_from ? `${sc.rule_from} → ${sc.rule_to}` : sc.rule_to}
                                        </lustrous-badge>
                                      `}
                                </div>
                                ${sc.rule_title
                                  ? html`<lustrous-text variant="caption" muted>${sc.rule_title}</lustrous-text>`
                                  : ""}
                              </div>
                            `
                          )}
                        </div>
                      </lustrous-flex>
                    `
                  : ""}

                ${derivations.length > 0
                  ? html`
                      <lustrous-flex direction="column" gap="xs">
                        <eldamo-concept-hint
                          topic="derivations"
                          heading="Etymological Derivations"
                        ></eldamo-concept-hint>
                        ${derivations.map(
                          (d) => html`
                            <div class="relation-item">
                              <lustrous-text variant="body-small">
                                ${d.resolved_page_id
                                  ? html`
                                      <lustrous-link
                                        variant="primary"
                                        underline="always"
                                        @click=${() => this.handleNavigateRef(d.resolved_page_id!)}
                                      >
                                        ${d.source_v}
                                      </lustrous-link>
                                    `
                                  : html`<strong>${d.source_v}</strong>`}
                                ${d.source_lang ? ` (${d.source_lang})` : ""}
                              </lustrous-text>
                            </div>
                          `
                        )}
                      </lustrous-flex>
                    `
                  : ""}

                ${cognates.length > 0 || canCompareMatrix
                  ? html`
                      <lustrous-flex direction="column" gap="xs">
                        <eldamo-concept-hint
                          topic="cognates"
                          heading="Cross-Language Cognates"
                        ></eldamo-concept-hint>
                        ${cognates.map(
                          (c) => html`
                            <div class="relation-item">
                              <lustrous-text variant="body-small">
                                ${c.resolved_page_id
                                  ? html`
                                      <lustrous-link
                                        variant="primary"
                                        underline="always"
                                        @click=${() => this.handleNavigateRef(c.resolved_page_id!)}
                                      >
                                        ${c.cognate_v}
                                      </lustrous-link>
                                    `
                                  : html`<strong>${c.cognate_v}</strong>`}
                                ${c.cognate_lang ? ` (${c.cognate_lang})` : ""}
                              </lustrous-text>
                            </div>
                          `
                        )}
                        ${canCompareMatrix && entry
                          ? html`
                              <lustrous-button
                                size="xs"
                                variant="tonal"
                                icon="domain"
                                @click=${() => this.handleOpenCognateMatrix(entry.page_id)}
                              >
                                Compare Cognate Matrix
                              </lustrous-button>
                            `
                          : ""}
                      </lustrous-flex>
                    `
                  : ""}

                ${relations.length > 0
                  ? html`
                      <lustrous-flex direction="column" gap="xs">
                        <eldamo-concept-hint
                          topic="relations"
                          heading=${`Cross-Period & Editorial Links (${relations.length})`}
                        ></eldamo-concept-hint>
                        ${relations.slice(0, 10).map(
                          (rel) => html`
                            <div class="relation-item">
                              <lustrous-text variant="body-small">
                                ${rel.resolved_page_id
                                  ? html`
                                      <lustrous-link
                                        variant="primary"
                                        underline="always"
                                        @click=${() => this.handleNavigateRef(rel.resolved_page_id!)}
                                      >
                                        ${rel.target_v}
                                      </lustrous-link>
                                    `
                                  : html`<strong>${rel.target_v}</strong>`}
                                ${rel.target_lang ? ` (${rel.target_lang})` : ""}
                              </lustrous-text>
                              <lustrous-badge size="compact">${rel.rel_type}</lustrous-badge>
                            </div>
                          `
                        )}
                      </lustrous-flex>
                    `
                  : ""}

                ${children.length > 0
                  ? html`
                      <lustrous-flex direction="column" gap="xs">
                        <lustrous-text class="section-title" variant="overline" block>
                          Derived Words / Children (${children.length})
                        </lustrous-text>
                        ${children.map(
                          (child) => html`
                            <div class="relation-item">
                              <lustrous-link
                                variant="primary"
                                underline="always"
                                @click=${() => this.handleNavigateRef(child.page_id)}
                              >
                                ${child.v} (${child.l})
                              </lustrous-link>
                              <lustrous-text variant="caption" muted>${child.gloss || ""}</lustrous-text>
                            </div>
                          `
                        )}
                      </lustrous-flex>
                    `
                  : ""}

                ${refs.length > 0
                  ? (() => {
                      const groups = groupAttestations(refs);
                      const maxVisibleGroups = 4;
                      const visibleGroups = this.showAllAttestations ? groups : groups.slice(0, maxVisibleGroups);
                      const hiddenGroupCount = groups.length - visibleGroups.length;
                      return html`
                        <lustrous-flex direction="column" gap="s">
                          <eldamo-concept-hint
                            topic="attestations"
                            heading=${`Source Attestations (${refs.length} across ${groups.length} ${groups.length === 1 ? "work" : "works"})`}
                          ></eldamo-concept-hint>
                          ${visibleGroups.map(
                            (group) => {
                              const sourceDef = this.detail?.source_defs?.[group.work];
                              const sourceTip = sourceDef
                                ? `${sourceDef.name}${sourceDef.cite ? ` — ${sourceDef.cite}` : ""}`
                                : `Browse all Eldamo entries attested in ${group.work}`;
                              return html`
                                <div class="attestation-group">
                                  <lustrous-flex align="center" justify="space-between" gap="xs">
                                    <lustrous-tooltip content=${sourceTip} delay="150">
                                      <lustrous-button
                                        size="xs"
                                        variant="tonal"
                                        shape="pill"
                                        icon="menuBook"
                                        @click=${() => this.handleOpenConcordanceSource(group.work)}
                                      >
                                        ${group.work}
                                      </lustrous-button>
                                    </lustrous-tooltip>
                                    <lustrous-text variant="caption" muted>
                                      ${group.items.length} ${group.items.length === 1 ? "ref" : "refs"}
                                    </lustrous-text>
                                  </lustrous-flex>
                                  ${sourceDef
                                    ? html`
                                        <div class="source-meta-line">
                                          <span>${sourceDef.name}</span>
                                          ${sourceDef.eldamo_url
                                            ? html`
                                                <lustrous-link
                                                  href=${sourceDef.eldamo_url}
                                                  variant="muted"
                                                  underline="hover"
                                                  @click=${(e: Event) => {
                                                    e.preventDefault();
                                                    openExternalUrl(sourceDef.eldamo_url!);
                                                  }}
                                                >
                                                  Eldamo ref ↗
                                                </lustrous-link>
                                              `
                                            : ""}
                                        </div>
                                      `
                                    : ""}
                                  ${group.items.map(
                                    (r) => html`
                                      <div class="attestation-row">
                                        <lustrous-text variant="body-small">
                                          <span class="source-cite">[${r.source}]</span>
                                          <strong>${r.v}</strong>${r.gloss ? ` — ${r.gloss}` : ""}
                                        </lustrous-text>
                                      </div>
                                    `
                                  )}
                                </div>
                              `;
                            }
                          )}
                          ${hiddenGroupCount > 0
                            ? html`
                                <lustrous-button
                                  size="xs"
                                  variant="outline"
                                  @click=${() => (this.showAllAttestations = true)}
                                >
                                  Show ${hiddenGroupCount} more ${hiddenGroupCount === 1 ? "source" : "sources"}
                                </lustrous-button>
                              `
                            : groups.length > maxVisibleGroups
                            ? html`
                                <lustrous-button
                                  size="xs"
                                  variant="outline"
                                  @click=${() => (this.showAllAttestations = false)}
                                >
                                  Collapse sources
                                </lustrous-button>
                              `
                            : ""}
                        </lustrous-flex>
                      `;
                    })()
                  : ""}

                <lustrous-flex direction="column" gap="xs">
                  <eldamo-concept-hint
                    topic="citations"
                    heading="Cite &amp; Reference"
                  ></eldamo-concept-hint>
                  <div class="cite-card">
                    <lustrous-flex align="center" gap="xs" wrap="wrap">
                      <lustrous-button
                        size="xs"
                        variant="outline"
                        icon=${this.copiedCitation === "markdown" ? "check" : "copy"}
                        @click=${() => this.handleCopyCitation("markdown")}
                      >
                        ${this.copiedCitation === "markdown" ? "Copied MD" : "Markdown"}
                      </lustrous-button>
                      <lustrous-button
                        size="xs"
                        variant="outline"
                        icon=${this.copiedCitation === "plain" ? "check" : "copy"}
                        @click=${() => this.handleCopyCitation("plain")}
                      >
                        ${this.copiedCitation === "plain" ? "Copied Text" : "Plain"}
                      </lustrous-button>
                      <lustrous-button
                        size="xs"
                        variant="outline"
                        icon=${this.copiedCitation === "bibtex" ? "check" : "copy"}
                        @click=${() => this.handleCopyCitation("bibtex")}
                      >
                        ${this.copiedCitation === "bibtex" ? "Copied BibTeX" : "BibTeX"}
                      </lustrous-button>
                    </lustrous-flex>
                    <div class="cite-links">
                      <lustrous-link
                        href=${this.detail?.eldamo_url || `https://eldamo.org/content/words/word-${entry.page_id}.html`}
                        variant="primary"
                        underline="hover"
                        @click=${(e: Event) => {
                          e.preventDefault();
                          openExternalUrl(
                            this.detail?.eldamo_url || `https://eldamo.org/content/words/word-${entry.page_id}.html`
                          );
                        }}
                      >
                        Open on Eldamo.org ↗
                      </lustrous-link>
                    </div>
                  </div>
                </lustrous-flex>
              </lustrous-flex>
            `
          : html`
              <div class="empty-state">
                <lustrous-text variant="body-small" muted>
                  Select an entry from search or history to inspect details.
                </lustrous-text>
              </div>
            `}
        </div>
      </lustrous-side-panel>
    `;
  }
}
