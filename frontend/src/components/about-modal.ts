import { LitElement, html, css } from "lit";
import { customElement, property, state } from "lit/decorators.js";
import "@ghchinoy/lustrous-lit/components/lustrous-badge";
import "@ghchinoy/lustrous-lit/components/lustrous-dialog";
import "@ghchinoy/lustrous-lit/components/lustrous-flex";
import "@ghchinoy/lustrous-lit/components/lustrous-grid";
import "@ghchinoy/lustrous-lit/components/lustrous-link";
import "@ghchinoy/lustrous-lit/components/lustrous-text";
import { invokeApi, DBInfo, openExternalUrl } from "../api";

@customElement("eldamo-about-modal")
export class AboutModal extends LitElement {
  @property({ type: Boolean }) open = false;
  @state() private version = "";
  @state() private dbInfo?: DBInfo;

  async connectedCallback() {
    super.connectedCallback();
    try {
      this.version = await invokeApi<string>("get_app_version");
      this.dbInfo = await invokeApi<DBInfo>("get_db_info");
    } catch {
      this.version = "0.3.1";
    }
  }

  static styles = css`
    :host {
      display: block;
    }

    .logo-container {
      width: 52px;
      height: 52px;
      border-radius: var(--lustrous-radius-m);
      background-color: var(--lustrous-color-primary);
      color: var(--lustrous-color-on-primary);
      display: flex;
      align-items: center;
      justify-content: center;
      font-weight: 700;
      font-size: 1.6rem;
      flex-shrink: 0;
    }

    .app-title {
      color: var(--eldamo-gold-bright);
    }

    .pillar-card {
      background-color: var(--lustrous-color-surface-container-low);
      padding-block: var(--lustrous-space-m);
      padding-inline: var(--lustrous-space-l);
      border-radius: var(--lustrous-radius-s);
      border: 1px solid var(--lustrous-color-outline-variant);
      display: flex;
      flex-direction: column;
      gap: var(--lustrous-space-xs);
    }

    .pillar-title {
      color: var(--eldamo-gold-bright);
    }
  `;

  private handleCloseRequest(e: Event) {
    if (e.target !== e.currentTarget) return;
    this.handleHide();
  }

  private handleDialogAction(e: CustomEvent<{ action: "primary" | "secondary" }>) {
    this.handleHide();
    if (e.detail?.action === "secondary") {
      this.dispatchEvent(new CustomEvent("open-welcome", { bubbles: true, composed: true }));
    }
  }

  private handleHide() {
    this.dispatchEvent(new CustomEvent("modal-closed", { bubbles: true, composed: true }));
  }

  render() {
    return html`
      <lustrous-dialog
        modal
        dismissible
        size="m"
        heading="About Eldamo"
        .open=${this.open}
        primary-action="Close"
        secondary-action="Welcome Guide"
        @lustrous-action=${this.handleDialogAction}
        @lustrous-close-request=${this.handleCloseRequest}
      >
        <lustrous-flex direction="column" gap="l">
          <lustrous-flex align="center" gap="l">
            <div class="logo-container" aria-hidden="true">E</div>
            <lustrous-flex direction="column" gap="xs">
              <lustrous-text class="app-title" variant="headline-small">Eldamo Lexicon Viewer</lustrous-text>
              <lustrous-badge>Version ${this.version || "0.3.1"}</lustrous-badge>
            </lustrous-flex>
          </lustrous-flex>

          <lustrous-text variant="body-small" muted block>
            A calm, fast desktop companion for exploring J.R.R. Tolkien's invented languages — Quenya, Sindarin, Primitive Elvish, Adûnaic, and over 40 related dialects.
          </lustrous-text>

          <lustrous-grid columns="2" mobile-columns="1" gap="m">
            <div class="pillar-card">
              <lustrous-text class="pillar-title" variant="body-small-emphasized">Offline-First Lexicon</lustrous-text>
              <lustrous-text variant="caption" muted block>
                Full-text search, A–Z browsing, semantic domains, source concordance, etymology links, and Tengwar transcription all run locally with no internet or account required.
              </lustrous-text>
            </div>
            <div class="pillar-card">
              <lustrous-text class="pillar-title" variant="body-small-emphasized">AI Optional, Your Choice</lustrous-text>
              <lustrous-text variant="caption" muted block>
                Bring your own Gemini API key in Settings to unlock conceptual search and the Lexicon Grounded AI assistant — or keep AI turned off for a completely private offline dictionary.
              </lustrous-text>
            </div>
          </lustrous-grid>

          <lustrous-flex direction="column" gap="xs">
            <lustrous-text variant="body-small-emphasized">Credits</lustrous-text>
            <lustrous-text variant="body-small" muted block>
              Eldamo dataset (v${this.dbInfo?.dataset_version || "0.8.14"}) compiled and maintained by
              <strong>Paul Strack</strong> at
              <lustrous-link
                href="https://eldamo.org"
                variant="primary"
                underline="always"
                @click=${(e: Event) => {
                  e.preventDefault();
                  openExternalUrl("https://eldamo.org");
                }}
              >
                Eldamo.org
              </lustrous-link>.
              Tengwar script rendering powered by <strong>Glaemscribe</strong> (Benjamin Babut, AGPLv3).
            </lustrous-text>
            <lustrous-text variant="caption" muted block>
              Have feedback or spotted a bug?
              <lustrous-link
                href="https://github.com/ghchinoy/eldamo-app/issues/new/choose"
                variant="primary"
                underline="always"
                @click=${(e: Event) => {
                  e.preventDefault();
                  openExternalUrl("https://github.com/ghchinoy/eldamo-app/issues/new/choose");
                }}
              >
                Send Feedback / Report Issue ↗
              </lustrous-link>
            </lustrous-text>
          </lustrous-flex>
        </lustrous-flex>
      </lustrous-dialog>
    `;
  }
}
