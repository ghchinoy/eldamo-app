import { LitElement, html, css } from "lit";
import { customElement, property, state } from "lit/decorators.js";
import "@ghchinoy/lustrous-lit/components/lustrous-badge";
import "@ghchinoy/lustrous-lit/components/lustrous-button";
import "@ghchinoy/lustrous-lit/components/lustrous-checkbox";
import "@ghchinoy/lustrous-lit/components/lustrous-dialog";
import "@ghchinoy/lustrous-lit/components/lustrous-flex";
import "@ghchinoy/lustrous-lit/components/lustrous-grid";
import "@ghchinoy/lustrous-lit/components/lustrous-link";
import "@ghchinoy/lustrous-lit/components/lustrous-text";
import { openExternalUrl } from "../api";

const USER_GUIDE_URL =
  "https://www.mithlond.com/apps/mithlond-reader/docs/?utm_source=eldamo-desktop&utm_medium=welcome-modal";

@customElement("eldamo-welcome-modal")
export class WelcomeModal extends LitElement {
  @property({ type: Boolean }) open = false;
  @property({ type: Boolean }) dbExists = false;
  @property({ type: String }) dbPath = "";
  @property({ type: Number }) wordCount = 0;

  @state() private dontShowAgain = false;

  static styles = css`
    :host {
      display: block;
    }

    .logo-badge {
      width: 52px;
      height: 52px;
      border-radius: var(--lustrous-radius-m);
      background-color: var(--lustrous-color-primary);
      color: var(--lustrous-color-on-primary);
      display: flex;
      align-items: center;
      justify-content: center;
      font-weight: 800;
      font-size: 1.75rem;
      flex-shrink: 0;
    }

    .tier-card {
      background-color: var(--lustrous-color-surface-container-low);
      border: 1px solid var(--lustrous-color-outline-variant);
      border-radius: var(--lustrous-radius-s);
      padding: var(--lustrous-space-m);
      display: flex;
      flex-direction: column;
      gap: var(--lustrous-space-xs);
    }

    .tier-title {
      color: var(--eldamo-gold-bright);
    }

    .status-card {
      background-color: var(--lustrous-color-surface-container-low);
      border: 1px solid var(--lustrous-color-outline-variant);
      border-radius: var(--lustrous-radius-s);
      padding: var(--lustrous-space-l);
      display: flex;
      flex-direction: column;
      gap: var(--lustrous-space-m);
    }

    .code-inline {
      font-family: var(--lustrous-font-code);
      font-size: 0.75rem;
    }
  `;

  connectedCallback() {
    super.connectedCallback();
    try {
      this.dontShowAgain = localStorage.getItem("eldamo_hide_welcome") === "true";
    } catch {
      this.dontShowAgain = false;
    }
  }

  private handleOptOutChange(e: CustomEvent<{ checked: boolean }>) {
    this.dontShowAgain = e.detail.checked;
    try {
      if (this.dontShowAgain) {
        localStorage.setItem("eldamo_hide_welcome", "true");
      } else {
        localStorage.removeItem("eldamo_hide_welcome");
      }
    } catch {
      // ignore storage errors
    }
  }

  private handleOpenDownloader() {
    this.handleClose();
    this.dispatchEvent(new CustomEvent("open-downloader", { bubbles: true, composed: true }));
  }

  private handleOpenAISettings() {
    this.handleClose();
    this.dispatchEvent(new CustomEvent("open-ai-settings", { bubbles: true, composed: true }));
  }

  private handleCloseRequest(e: Event) {
    if (e.target !== e.currentTarget) return;
    this.handleClose();
  }

  private handleClose() {
    this.open = false;
    this.dispatchEvent(new CustomEvent("modal-closed", { bubbles: true, composed: true }));
  }

  render() {
    return html`
      <lustrous-dialog
        modal
        dismissible
        size="l"
        heading="Welcome to Mithlond Reader"
        .open=${this.open}
        primary-action="Get Started"
        @lustrous-action=${this.handleClose}
        @lustrous-close-request=${this.handleCloseRequest}
      >
        <lustrous-flex direction="column" gap="l">
          <lustrous-flex align="center" gap="l">
            <div class="logo-badge" aria-hidden="true">M</div>
            <lustrous-flex direction="column" gap="xs">
              <lustrous-text class="tier-title" variant="headline-small">Mithlond Reader for Eldamo</lustrous-text>
              <lustrous-text variant="body-small" muted>
                Offline Tolkien Elvish Dictionary &amp; Optional AI Tools
              </lustrous-text>
            </lustrous-flex>
          </lustrous-flex>

          <lustrous-text variant="body-small" block>
            Mithlond Reader for Eldamo is an independent desktop lexicon reader for J.R.R. Tolkien's constructed languages (Quenya, Sindarin, Primitive Elvish, Adûnaic, and 44 other varieties), built on Paul Strack's Eldamo dataset. Core dictionary tools run 100% offline with zero AI or accounts required.
          </lustrous-text>

          <lustrous-grid columns="2" mobile-columns="1" gap="m">
            <div class="tier-card">
              <lustrous-text class="tier-title" variant="body-small-emphasized">
                100% Offline Core (Non-AI)
              </lustrous-text>
              <lustrous-text variant="caption" muted>
                Keyword search (FTS5), A–Z browse, domains, source concordance, Tengwar script, and etymology rail. Compact ~15 MB database.
              </lustrous-text>
            </div>
            <div class="tier-card">
              <lustrous-text class="tier-title" variant="body-small-emphasized">
                Optional Online AI
              </lustrous-text>
              <lustrous-text variant="caption" muted>
                Semantic concept search &amp; Lexicon Grounded AI Assistant. Opt-in via the ~114 MB vector DB and your own Gemini API key.
              </lustrous-text>
            </div>
          </lustrous-grid>

          <div class="status-card">
            <lustrous-flex align="center" justify="space-between" gap="m" wrap="wrap">
              <lustrous-text variant="body-small-emphasized">Database Status:</lustrous-text>
              ${this.dbExists
                ? html`
                    <lustrous-badge tone="positive" icon="checkCircle">
                      Ready (${this.wordCount.toLocaleString()} entries)
                    </lustrous-badge>
                  `
                : html`
                    <lustrous-badge tone="error" icon="warning">
                      Database Not Installed
                    </lustrous-badge>
                  `}
            </lustrous-flex>

            ${!this.dbExists
              ? html`
                  <lustrous-text variant="caption" muted block>
                    Choose the compact Offline/Non-AI database (~15 MB) or the Full AI-Ready Vector database (~114 MB) in Settings, or build locally from XML.
                  </lustrous-text>
                  <lustrous-flex gap="s" wrap="wrap">
                    <lustrous-button variant="accent" size="s" icon="download" @click=${this.handleOpenDownloader}>
                      Choose &amp; Install Database
                    </lustrous-button>
                    <lustrous-button variant="outline" size="s" icon="lock" @click=${this.handleOpenAISettings}>
                      Configure Optional AI / API Key
                    </lustrous-button>
                  </lustrous-flex>
                `
              : html`
                  <lustrous-flex align="center" justify="space-between" gap="m" wrap="wrap">
                    <lustrous-text variant="caption" muted>
                      Database active at <code class="code-inline">${this.dbPath || "dist/eldamo.db"}</code>.
                    </lustrous-text>
                    <lustrous-button variant="outline" size="xs" icon="lock" @click=${this.handleOpenAISettings}>
                      AI &amp; API Key Settings
                    </lustrous-button>
                  </lustrous-flex>
                `}
          </div>

          <lustrous-flex align="center" justify="space-between" gap="m" wrap="wrap">
            <lustrous-checkbox .checked=${this.dontShowAgain} @lustrous-change=${this.handleOptOutChange}>
              Don't show this welcome screen on startup
            </lustrous-checkbox>
            <lustrous-link
              href=${USER_GUIDE_URL}
              variant="primary"
              underline="always"
              @click=${(e: Event) => {
                e.preventDefault();
                openExternalUrl(USER_GUIDE_URL);
              }}
            >
              Read User Guide ↗
            </lustrous-link>
          </lustrous-flex>
        </lustrous-flex>
      </lustrous-dialog>
    `;
  }
}
