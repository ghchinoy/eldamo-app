import { LitElement, html, css } from "lit";
import { customElement, property, state } from "lit/decorators.js";
import "@ghchinoy/lustrous-lit/components/lustrous-badge";
import "@ghchinoy/lustrous-lit/components/lustrous-button";
import "@ghchinoy/lustrous-lit/components/lustrous-dialog";
import "@ghchinoy/lustrous-lit/components/lustrous-flex";
import "@ghchinoy/lustrous-lit/components/lustrous-link";
import "@ghchinoy/lustrous-lit/components/lustrous-spinner";
import "@ghchinoy/lustrous-lit/components/lustrous-text";
import { CognateMatrix } from "../api";
import "./concept-hint";

const ERA_LABELS: Record<string, string> = {
  late: "Late (1950–73)",
  middle: "Middle (1930–50)",
  early: "Early (1910–30)",
  neo: "Neo-Elvish",
};

const RELATION_LABELS: Record<string, string> = {
  focus: "Selected",
  cognate: "Cognate",
  "shared-root": "Shared Root",
  combine: "Combined Period",
  deprecated: "Earlier Form",
  related: "Related",
};

@customElement("eldamo-cognate-matrix-modal")
export class EldamoCognateMatrixModal extends LitElement {
  @property({ type: Boolean }) open = false;
  @property({ type: Boolean }) loading = false;
  @property({ type: Object }) matrix: CognateMatrix | null = null;
  @state() private eraFilter = "all";

  static styles = css`
    :host {
      display: block;
    }

    lustrous-dialog::part(card) {
      width: min(780px, calc(100vw - 32px));
    }

    .matrix-shell {
      display: flex;
      flex-direction: column;
      gap: var(--lustrous-space-l);
    }

    .table-wrap {
      max-height: 52vh;
      overflow-y: auto;
      border: 1px solid var(--lustrous-color-outline-variant);
      border-radius: var(--lustrous-radius-s);
      background-color: var(--lustrous-color-surface-container-low);
    }

    table {
      width: 100%;
      border-collapse: collapse;
      font-size: 0.875rem;
    }

    th {
      position: sticky;
      top: 0;
      text-align: start;
      padding-block: var(--lustrous-space-s);
      padding-inline: var(--lustrous-space-m);
      background-color: var(--lustrous-color-surface-container);
      color: var(--lustrous-color-on-surface-variant);
      font-weight: 600;
      font-size: 0.75rem;
      text-transform: uppercase;
      letter-spacing: 0.04em;
      border-bottom: 1px solid var(--lustrous-color-outline-variant);
    }

    td {
      padding-block: var(--lustrous-space-s);
      padding-inline: var(--lustrous-space-m);
      border-top: 1px solid var(--lustrous-color-outline-variant);
      vertical-align: top;
      color: var(--lustrous-color-on-surface);
    }

    tr.focus-row td {
      background-color: var(--lustrous-color-primary-container);
      color: var(--lustrous-color-on-primary-container);
    }

    .loader-wrap {
      display: flex;
      justify-content: center;
      padding-block: var(--lustrous-space-2xl);
    }
  `;

  updated(changed: Map<string, unknown>) {
    if (changed.has("matrix")) {
      this.eraFilter = "all";
    }
  }

  private handleClose() {
    this.dispatchEvent(new CustomEvent("close-cognate-matrix", { bubbles: true, composed: true }));
  }

  private handleCloseRequest(e: Event) {
    if (e.target !== e.currentTarget) return;
    this.handleClose();
  }

  private handleDialogToggle(e: CustomEvent<{ open: boolean }>) {
    if (e.target !== e.currentTarget) return;
    if (!e.detail?.open && this.open) {
      this.handleClose();
    }
  }

  private handleSelectRow(pageID: number) {
    this.dispatchEvent(
      new CustomEvent("select-entry", {
        detail: { page_id: pageID },
        bubbles: true,
        composed: true,
      })
    );
    this.handleClose();
  }

  render() {
    const rows = this.matrix?.rows || [];
    const filteredRows =
      this.eraFilter === "all"
        ? rows
        : rows.filter((r) => r.relation_kind === "focus" || r.era === this.eraFilter);

    const eraCounts = {
      late: rows.filter((r) => r.era === "late").length,
      middle: rows.filter((r) => r.era === "middle").length,
      early: rows.filter((r) => r.era === "early").length,
      neo: rows.filter((r) => r.era === "neo").length,
    };

    const heading = this.matrix?.focus_entry
      ? `Cognate Matrix — ${this.matrix.focus_entry.v} (${this.matrix.focus_entry.l})`
      : "Comparative Cognate Matrix";

    return html`
      <lustrous-dialog
        modal
        dismissible
        size="l"
        .open=${this.open}
        heading=${heading}
        primary-action="Close"
        @lustrous-action=${this.handleClose}
        @lustrous-close-request=${this.handleCloseRequest}
        @lustrous-toggle=${this.handleDialogToggle}
      >
        <div class="matrix-shell">
          ${this.loading
            ? html`
                <div class="loader-wrap">
                  <lustrous-spinner label="Building cognate matrix"></lustrous-spinner>
                </div>
              `
            : this.matrix
            ? html`
                <eldamo-concept-hint
                  topic="cognates"
                  heading=${this.matrix.shared_root
                    ? `Shared Ancestral Root: ${this.matrix.shared_root} (${rows.length} comparative forms)`
                    : `Comparative Forms (${rows.length})`}
                ></eldamo-concept-hint>

                <lustrous-flex align="center" gap="xs" wrap="wrap">
                  <lustrous-button
                    size="xs"
                    variant=${this.eraFilter === "all" ? "accent" : "outline"}
                    @click=${() => (this.eraFilter = "all")}
                  >
                    All Periods (${rows.length})
                  </lustrous-button>
                  ${(["late", "middle", "early", "neo"] as const).map((era) =>
                    eraCounts[era] > 0
                      ? html`
                          <lustrous-button
                            size="xs"
                            variant=${this.eraFilter === era ? "accent" : "outline"}
                            @click=${() => (this.eraFilter = era)}
                          >
                            ${ERA_LABELS[era]} (${eraCounts[era]})
                          </lustrous-button>
                        `
                      : ""
                  )}
                </lustrous-flex>

                <div class="table-wrap">
                  <table>
                    <thead>
                      <tr>
                        <th>Dialect</th>
                        <th>Period</th>
                        <th>Word</th>
                        <th>Gloss</th>
                        <th>Link</th>
                      </tr>
                    </thead>
                    <tbody>
                      ${filteredRows.map(
                        (r) => html`
                          <tr class=${r.relation_kind === "focus" ? "focus-row" : ""}>
                            <td>
                              <strong>${r.lang_name || r.l}</strong>
                              <lustrous-badge size="compact">${r.l}</lustrous-badge>
                            </td>
                            <td>${ERA_LABELS[r.era] || r.era || "—"}</td>
                            <td>
                              <lustrous-link
                                variant="primary"
                                underline="always"
                                @click=${() => this.handleSelectRow(r.page_id)}
                              >
                                ${r.v}
                              </lustrous-link>
                              ${r.mark ? html` <lustrous-badge size="compact" tone="warning">${r.mark}</lustrous-badge>` : ""}
                            </td>
                            <td>${r.gloss || "—"}</td>
                            <td>
                              <lustrous-badge size="compact" tone=${r.relation_kind === "focus" ? "accent" : "default"}>
                                ${RELATION_LABELS[r.relation_kind] || r.relation_kind}
                              </lustrous-badge>
                            </td>
                          </tr>
                        `
                      )}
                    </tbody>
                  </table>
                </div>
              `
            : html`
                <lustrous-text variant="body-small" muted>
                  No comparative cognate data available for this entry.
                </lustrous-text>
              `}
        </div>
      </lustrous-dialog>
    `;
  }
}
