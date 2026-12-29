import { LitElement, html, css } from "lit";
import { customElement, property, state } from "lit/decorators.js";
import "@ghchinoy/lustrous-lit/components/lustrous-button";
import "@ghchinoy/lustrous-lit/components/lustrous-flex";
import "@ghchinoy/lustrous-lit/components/lustrous-link";
import "@ghchinoy/lustrous-lit/components/lustrous-progress-bar";
import "@ghchinoy/lustrous-lit/components/lustrous-text";
import { invokeApi } from "../api";

@customElement("eldamo-status-footer")
export class StatusFooter extends LitElement {
  @property({ type: Boolean }) dbExists = false;
  @property({ type: String }) dbPath = "";
  @property({ type: Number }) wordCount = 0;
  @property({ type: String }) embeddingModel = "";
  @property({ type: Boolean }) inProgress = false;
  @property({ type: Number }) progressPercent = 0;
  @property({ type: String }) statusText = "";
  @property({ type: Boolean }) aiEnabled = true;
  @property({ type: Boolean }) hasApiKey = false;
  @state() private version = "";

  async connectedCallback() {
    super.connectedCallback();
    try {
      this.version = await invokeApi<string>("get_app_version");
    } catch {
      this.version = "0.3.3";
    }
  }

  static styles = css`
    :host {
      display: block;
      margin-top: auto;
      background-color: var(--lustrous-color-surface);
      border-top: 1px solid var(--lustrous-color-outline-variant);
      padding-block: var(--lustrous-space-s);
      padding-inline: var(--lustrous-space-xl);
      color: var(--lustrous-color-on-surface-variant);
    }

    .footer-inner {
      max-width: 1000px;
      margin-inline: auto;
    }

    .dot {
      width: 8px;
      height: 8px;
      border-radius: var(--lustrous-radius-full);
      display: inline-block;
      flex-shrink: 0;
    }

    .dot-ready {
      background-color: var(--lustrous-color-positive);
    }

    .dot-missing {
      background-color: var(--lustrous-color-error);
    }

    .dot-busy {
      background-color: var(--lustrous-color-warning);
      animation: pulse 1.2s infinite;
    }

    @keyframes pulse {
      0% { opacity: 0.4; }
      50% { opacity: 1; }
      100% { opacity: 0.4; }
    }

    @media (prefers-reduced-motion: reduce) {
      .dot-busy {
        animation: none;
      }
    }

    .progress-bar-inline {
      flex: 1;
      max-width: 300px;
    }

    .status-label {
      color: var(--eldamo-gold-bright);
    }

    @media (forced-colors: active) {
      .dot {
        border: 1px solid CanvasText;
      }
    }
  `;

  private handleOpenSettings() {
    this.dispatchEvent(new CustomEvent("open-settings", { bubbles: true, composed: true }));
  }

  private handleOpenAISettings() {
    this.dispatchEvent(new CustomEvent("open-ai-settings", { bubbles: true, composed: true }));
  }

  render() {
    const modeLabel = !this.aiEnabled
      ? "Offline / Non-AI"
      : this.hasApiKey
      ? "AI Ready"
      : "Offline · AI Opt-In";

    return html`
      <div class="footer-inner">
        ${this.inProgress
          ? html`
              <lustrous-flex align="center" gap="m" width="full">
                <span class="dot dot-busy" aria-hidden="true"></span>
                <lustrous-text class="status-label" variant="body-small-emphasized">
                  ${this.statusText || "Processing database..."}
                </lustrous-text>
                <lustrous-progress-bar
                  class="progress-bar-inline"
                  value=${this.progressPercent}
                  label="Database operation progress"
                ></lustrous-progress-bar>
              </lustrous-flex>
            `
          : html`
              <lustrous-flex align="center" justify="space-between" gap="l" wrap="wrap">
                <lustrous-flex align="center" gap="s">
                  ${this.dbExists
                    ? html`
                        <span class="dot dot-ready" aria-hidden="true"></span>
                        <lustrous-text variant="body-small" muted>
                          <strong>Eldamo DB Active:</strong> ${this.wordCount.toLocaleString()} words
                        </lustrous-text>
                      `
                    : html`
                        <span class="dot dot-missing" aria-hidden="true"></span>
                        <lustrous-text variant="body-small" muted>
                          <strong>No Database Loaded:</strong> Search is currently inactive.
                        </lustrous-text>
                        <lustrous-link variant="primary" underline="always" @click=${this.handleOpenSettings}>
                          Install Database
                        </lustrous-link>
                      `}
                </lustrous-flex>

                <lustrous-flex align="center" gap="m">
                  <lustrous-button variant="outline" size="xs" shape="pill" @click=${this.handleOpenAISettings}>
                    ${modeLabel}
                  </lustrous-button>
                  <lustrous-text variant="caption" muted>
                    Mithlond Reader v${this.version || "0.3.3"}
                  </lustrous-text>
                </lustrous-flex>
              </lustrous-flex>
            `}
      </div>
    `;
  }
}
