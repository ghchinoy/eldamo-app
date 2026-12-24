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
import { FullEntryDetail } from "../api";
import { transcribe, mapLanguageToMode } from "../services/glaemscribe";
import { describeLanguage, describeMark, describeSpeech } from "../services/lexicon-glossary";
import { tengwarStyles } from "../styles/tengwar-styles";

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

@customElement("eldamo-right-rail")
export class EldamoRightRail extends LitElement {
  @property({ type: Object }) detail: FullEntryDetail | null = null;
  @property({ type: Boolean }) loading = false;
  @property({ type: Boolean, reflect: true }) open = false;

  @state() private tengwarText = "";
  @state() private showAllAttestations = false;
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

  render() {
    const entry = this.detail?.entry;
    const refs = this.detail?.refs || [];
    const derivations = this.detail?.derivations || [];
    const cognates = this.detail?.cognates || [];
    const children = this.detail?.children || [];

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

                ${entry.notes_clean
                  ? html`
                      <lustrous-flex direction="column" gap="xs">
                        <lustrous-text class="section-title" variant="overline" block>Etymology &amp; Notes</lustrous-text>
                        <lustrous-text class="notes-text" variant="body-small" block>${entry.notes_clean.trim()}</lustrous-text>
                      </lustrous-flex>
                    `
                  : ""}

                ${derivations.length > 0
                  ? html`
                      <lustrous-flex direction="column" gap="xs">
                        <lustrous-text class="section-title" variant="overline" block>Etymological Derivations</lustrous-text>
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

                ${cognates.length > 0
                  ? html`
                      <lustrous-flex direction="column" gap="xs">
                        <lustrous-text class="section-title" variant="overline" block>Cross-Language Cognates</lustrous-text>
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
                          <lustrous-text class="section-title" variant="overline" block>
                            Source Attestations (${refs.length} across ${groups.length} ${groups.length === 1 ? "work" : "works"})
                          </lustrous-text>
                          ${visibleGroups.map(
                            (group) => html`
                              <div class="attestation-group">
                                <lustrous-flex align="center" justify="space-between" gap="xs">
                                  <lustrous-button
                                    size="xs"
                                    variant="tonal"
                                    shape="pill"
                                    icon="menuBook"
                                    @click=${() => this.handleOpenConcordanceSource(group.work)}
                                  >
                                    ${group.work}
                                  </lustrous-button>
                                  <lustrous-text variant="caption" muted>
                                    ${group.items.length} ${group.items.length === 1 ? "ref" : "refs"}
                                  </lustrous-text>
                                </lustrous-flex>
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
                            `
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
