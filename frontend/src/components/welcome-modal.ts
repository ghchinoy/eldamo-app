import { LitElement, html, css } from "lit";
import { customElement, property, state } from "lit/decorators.js";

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

    sl-dialog::part(panel) {
      background-color: var(--eldamo-surface);
      border: 1px solid var(--eldamo-surface-border);
      border-radius: 14px;
      box-shadow: 0 16px 48px rgba(0, 0, 0, 0.6);
      color: var(--eldamo-text-primary);
    }

    sl-dialog::part(header) {
      border-bottom: 1px solid var(--eldamo-surface-border);
    }

    sl-dialog::part(title) {
      color: var(--eldamo-gold-bright);
      font-family: var(--eldamo-font-serif);
      font-weight: 700;
      font-size: 1.3rem;
    }

    sl-dialog::part(footer) {
      border-top: 1px solid var(--eldamo-surface-border);
    }

    .welcome-container {
      display: flex;
      flex-direction: column;
      gap: 1.25rem;
    }

    .header-banner {
      display: flex;
      align-items: center;
      gap: 1.25rem;
      padding-bottom: 0.75rem;
      border-bottom: 1px solid var(--eldamo-surface-border);
    }

    .logo-badge {
      width: 60px;
      height: 60px;
      border-radius: 14px;
      background: linear-gradient(135deg, var(--eldamo-primary), var(--eldamo-accent));
      display: flex;
      align-items: center;
      justify-content: center;
      color: white;
      font-weight: 800;
      font-size: 2rem;
      box-shadow: 0 4px 14px rgba(0, 0, 0, 0.35);
    }

    .title {
      font-family: var(--eldamo-font-serif);
      font-size: 1.6rem;
      color: var(--eldamo-gold-bright);
      margin: 0;
    }

    .subtitle {
      font-size: 0.9rem;
      color: var(--eldamo-text-secondary);
      margin-top: 0.2rem;
    }

    .description {
      font-size: 0.95rem;
      color: var(--eldamo-text-primary);
      line-height: 1.55;
    }

    .status-card {
      background-color: var(--eldamo-bg);
      border: 1px solid var(--eldamo-surface-border);
      border-radius: 10px;
      padding: 1.1rem;
      display: flex;
      flex-direction: column;
      gap: 0.85rem;
    }

    .status-row {
      display: flex;
      align-items: center;
      justify-content: space-between;
      color: var(--eldamo-text-primary);
      font-weight: 500;
    }

    .status-badge {
      display: inline-flex;
      align-items: center;
      gap: 0.5rem;
      padding: 0.35rem 0.85rem;
      border-radius: 20px;
      font-size: 0.85rem;
      font-weight: 600;
    }

    .status-badge.ready {
      background-color: rgba(34, 197, 94, 0.15);
      color: #4ade80;
      border: 1px solid rgba(34, 197, 94, 0.35);
    }

    .status-badge.missing {
      background-color: rgba(239, 68, 68, 0.15);
      color: #f87171;
      border: 1px solid rgba(239, 68, 68, 0.35);
    }

    .action-banner {
      display: flex;
      flex-direction: column;
      gap: 0.65rem;
      background-color: var(--md-sys-color-surface-container-high, rgba(255, 255, 255, 0.05));
      border-radius: 8px;
      padding: 0.85rem 1.1rem;
      border-left: 4px solid var(--eldamo-primary);
      color: var(--eldamo-text-primary);
    }

    .action-banner span {
      color: var(--eldamo-text-primary) !important;
    }

    .tier-grid {
      display: grid;
      grid-template-columns: 1fr 1fr;
      gap: 0.75rem;
    }

    .tier-card {
      background-color: var(--eldamo-bg);
      border: 1px solid var(--eldamo-surface-border);
      border-radius: 8px;
      padding: 0.8rem 0.9rem;
      font-size: 0.84rem;
      line-height: 1.45;
      color: var(--eldamo-text-secondary);
    }

    .tier-card strong {
      display: block;
      color: var(--eldamo-gold-bright);
      margin-bottom: 0.25rem;
      font-size: 0.88rem;
    }

    .action-row {
      display: flex;
      gap: 0.5rem;
      flex-wrap: wrap;
    }

    .opt-out {
      margin-top: 0.5rem;
      font-size: 0.85rem;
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

  private handleOptOutChange(e: Event) {
    const target = e.target as HTMLInputElement;
    this.dontShowAgain = target.checked;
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

  private handleClose() {
    this.open = false;
    this.dispatchEvent(new CustomEvent("modal-closed", { bubbles: true, composed: true }));
  }

  render() {
    return html`
      <sl-dialog label="Welcome to Eldamo" .open=${this.open} @sl-after-hide=${this.handleClose}>
        <div class="welcome-container">
          <div class="header-banner">
            <div class="logo-badge">E</div>
            <div>
              <h2 class="title">Eldamo Lexicon</h2>
              <div class="subtitle">Offline Tolkien Elvish Dictionary &amp; Optional AI Tools</div>
            </div>
          </div>

          <div class="description">
            Eldamo is a desktop lexicon for J.R.R. Tolkien's constructed languages (Quenya, Sindarin, Primitive Elvish, Adûnaic, and 44 other varieties). Core dictionary tools run 100% offline with zero AI or accounts required.
          </div>

          <div class="tier-grid">
            <div class="tier-card">
              <strong>100% Offline Core (Non-AI)</strong>
              Keyword search (FTS5), A–Z browse, domains, source concordance, Tengwar script, and etymology rail. Compact ~15 MB database.
            </div>
            <div class="tier-card">
              <strong>Optional Online AI</strong>
              Semantic concept search &amp; Lexicon Grounded AI Assistant. Opt-in via the ~114 MB vector DB and your own Gemini API key.
            </div>
          </div>

          <div class="status-card">
            <div class="status-row">
              <span style="font-size: 0.9rem; font-weight: 600;">Database Status:</span>
              ${this.dbExists
                ? html`
                    <span class="status-badge ready">
                      <sl-icon name="check-circle-fill"></sl-icon>
                      Ready (${this.wordCount.toLocaleString()} entries)
                    </span>
                  `
                : html`
                    <span class="status-badge missing">
                      <sl-icon name="exclamation-triangle-fill"></sl-icon>
                      Database Not Installed
                    </span>
                  `}
            </div>

            ${!this.dbExists
              ? html`
                  <div class="action-banner">
                    <span style="font-size: 0.85rem; color: var(--eldamo-text-secondary);">
                      Choose the compact Offline/Non-AI database (~15 MB) or the Full AI-Ready Vector database (~114 MB) in Settings, or build locally from XML.
                    </span>
                    <div class="action-row">
                      <sl-button variant="primary" size="small" @click=${this.handleOpenDownloader}>
                        <sl-icon name="cloud-download" slot="prefix"></sl-icon>
                        Choose &amp; Install Database
                      </sl-button>
                      <sl-button variant="default" size="small" @click=${this.handleOpenAISettings}>
                        <sl-icon name="key" slot="prefix"></sl-icon>
                        Configure Optional AI / API Key
                      </sl-button>
                    </div>
                  </div>
                `
              : html`
                  <div style="display: flex; align-items: center; justify-content: space-between; gap: 0.5rem; flex-wrap: wrap;">
                    <span style="font-size: 0.85rem; color: var(--eldamo-text-secondary);">
                      Database active at <code>${this.dbPath || "dist/eldamo.db"}</code>.
                    </span>
                    <sl-button variant="default" size="small" @click=${this.handleOpenAISettings}>
                      <sl-icon name="key" slot="prefix"></sl-icon>
                      AI &amp; API Key Settings
                    </sl-button>
                  </div>
                `}
          </div>

          <div class="opt-out">
            <sl-checkbox .checked=${this.dontShowAgain} @sl-change=${this.handleOptOutChange}>
              Don't show this welcome screen on startup
            </sl-checkbox>
          </div>
        </div>

        <sl-button slot="footer" variant="primary" @click=${this.handleClose}>
          Get Started
        </sl-button>
      </sl-dialog>
    `;
  }
}
