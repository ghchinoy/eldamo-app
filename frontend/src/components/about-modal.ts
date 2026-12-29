import { LitElement, html, css } from "lit";
import { customElement, property, state } from "lit/decorators.js";
import "@ghchinoy/lustrous-lit/components/lustrous-badge";
import "@ghchinoy/lustrous-lit/components/lustrous-button";
import "@ghchinoy/lustrous-lit/components/lustrous-dialog";
import "@ghchinoy/lustrous-lit/components/lustrous-flex";
import "@ghchinoy/lustrous-lit/components/lustrous-grid";
import "@ghchinoy/lustrous-lit/components/lustrous-link";
import "@ghchinoy/lustrous-lit/components/lustrous-text";
import { invokeApi, DBInfo, openExternalUrl, UpdateCheckResult } from "../api";

@customElement("eldamo-about-modal")
export class AboutModal extends LitElement {
  @property({ type: Boolean }) open = false;
  @state() private version = "";
  @state() private dbInfo?: DBInfo;
  @state() private checkingUpdates = false;
  @state() private updateResult: UpdateCheckResult | null = null;

  async connectedCallback() {
    super.connectedCallback();
    try {
      this.version = await invokeApi<string>("get_app_version");
      this.dbInfo = await invokeApi<DBInfo>("get_db_info");
    } catch {
      this.version = "0.3.2";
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

    .update-card {
      background-color: var(--lustrous-color-surface-container-low);
      padding-block: var(--lustrous-space-s);
      padding-inline: var(--lustrous-space-m);
      border-radius: var(--lustrous-radius-s);
      border: 1px solid var(--lustrous-color-outline-variant);
      display: flex;
      flex-direction: column;
      gap: var(--lustrous-space-xs);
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

  private async handleCheckUpdates() {
    if (this.checkingUpdates) return;
    this.checkingUpdates = true;
    try {
      this.updateResult = await invokeApi<UpdateCheckResult>("check_for_updates");
    } catch (e) {
      console.warn("Update check failed:", e);
      this.updateResult = {
        checked_at: new Date().toISOString(),
        current_app_version: this.version || "0.3.2",
        app_update_available: false,
        dataset_update_available: false,
        app_check_error: "Could not check for updates right now.",
      };
    } finally {
      this.checkingUpdates = false;
    }
  }

  private handleOpenDBSettings() {
    this.handleHide();
    this.dispatchEvent(new CustomEvent("open-db-settings", { bubbles: true, composed: true }));
  }

  render() {
    return html`
      <lustrous-dialog
        modal
        dismissible
        size="m"
        heading="About Mithlond Reader"
        .open=${this.open}
        primary-action="Close"
        secondary-action="Welcome Guide"
        @lustrous-action=${this.handleDialogAction}
        @lustrous-close-request=${this.handleCloseRequest}
      >
        <lustrous-flex direction="column" gap="l">
          <lustrous-flex align="center" gap="l">
            <div class="logo-container" aria-hidden="true">M</div>
            <lustrous-flex direction="column" gap="xs">
              <lustrous-text class="app-title" variant="headline-small">Mithlond Reader for Eldamo</lustrous-text>
              <lustrous-badge>Version ${this.version || "0.3.2"}</lustrous-badge>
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

          <div class="update-card">
            <lustrous-flex align="center" justify="space-between" gap="s" wrap="wrap">
              <lustrous-text variant="body-small-emphasized">App &amp; Dataset Updates</lustrous-text>
              <lustrous-button
                size="xs"
                variant="outline"
                ?disabled=${this.checkingUpdates}
                @click=${this.handleCheckUpdates}
              >
                ${this.checkingUpdates ? "Checking..." : "Check for Updates"}
              </lustrous-button>
            </lustrous-flex>
            ${this.updateResult
              ? html`
                  <lustrous-flex direction="column" gap="xs">
                    ${this.updateResult.app_check_error
                      ? html`<lustrous-text variant="caption" muted block>${this.updateResult.app_check_error}</lustrous-text>`
                      : this.updateResult.app_update_available
                      ? html`
                          <lustrous-flex align="center" justify="space-between" gap="s" wrap="wrap">
                            <lustrous-badge size="compact" tone="accent">
                              App v${this.updateResult.latest_app_version} available
                            </lustrous-badge>
                            <lustrous-link
                              href=${this.updateResult.app_release_url || "https://github.com/ghchinoy/eldamo-app/releases/latest"}
                              variant="primary"
                              underline="always"
                              @click=${(e: Event) => {
                                e.preventDefault();
                                openExternalUrl(
                                  this.updateResult?.app_release_url || "https://github.com/ghchinoy/eldamo-app/releases/latest"
                                );
                              }}
                            >
                              Download Release ↗
                            </lustrous-link>
                          </lustrous-flex>
                        `
                      : html`
                          <lustrous-text variant="caption" muted block>
                            ✓ App v${this.updateResult.current_app_version} is up to date.
                          </lustrous-text>
                        `}

                    ${this.updateResult.dataset_check_error
                      ? html`<lustrous-text variant="caption" muted block>${this.updateResult.dataset_check_error}</lustrous-text>`
                      : this.updateResult.dataset_update_available
                      ? html`
                          <lustrous-flex align="center" justify="space-between" gap="s" wrap="wrap">
                            <lustrous-badge size="compact" tone="accent">
                              Eldamo dataset v${this.updateResult.latest_dataset_version} available
                            </lustrous-badge>
                            <lustrous-button size="xs" variant="tonal" @click=${this.handleOpenDBSettings}>
                              Update in Settings
                            </lustrous-button>
                          </lustrous-flex>
                        `
                      : this.updateResult.latest_dataset_version
                      ? html`
                          <lustrous-text variant="caption" muted block>
                            ✓ Eldamo dataset v${this.updateResult.current_dataset_version || this.updateResult.latest_dataset_version} is up to date.
                          </lustrous-text>
                        `
                      : ""}
                  </lustrous-flex>
                `
              : html`
                  <lustrous-text variant="caption" muted block>
                    Manual check only — Mithlond Reader never phones home in the background.
                  </lustrous-text>
                `}
          </div>

          <lustrous-flex direction="column" gap="xs">
            <lustrous-text variant="body-small-emphasized">Credits</lustrous-text>
            <lustrous-text variant="body-small" muted block>
              Mithlond Reader for Eldamo is an independent offline reader and is not affiliated with or endorsed by Paul Strack.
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
