import { LitElement, html, css } from "lit";
import { customElement, property, state } from "lit/decorators.js";
import "@ghchinoy/lustrous-lit/components/lustrous-badge";
import "@ghchinoy/lustrous-lit/components/lustrous-button";
import "@ghchinoy/lustrous-lit/components/lustrous-flex";
import "@ghchinoy/lustrous-lit/components/lustrous-icon-button";
import "@ghchinoy/lustrous-lit/components/lustrous-link";
import "@ghchinoy/lustrous-lit/components/lustrous-side-panel";
import "@ghchinoy/lustrous-lit/components/lustrous-text";
import { showSnack } from "@ghchinoy/lustrous-lit/components/lustrous-snackbar";
import { DiagnosticsBundle, invokeApi, NotificationEvent, openExternalUrl } from "../api";

const BUG_REPORT_URL = "https://github.com/ghchinoy/eldamo-app/issues/new?template=bug_report.yml";

@customElement("eldamo-notification-drawer")
export class EldamoNotificationDrawer extends LitElement {
  @property({ type: Boolean, reflect: true }) open = false;
  @property({ type: Array }) events: NotificationEvent[] = [];
  @state() private logPath = "";
  @state() private exporting = false;

  static styles = css`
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
      width: clamp(320px, 30vw, 400px);
      max-width: 400px;
    }

    lustrous-side-panel {
      height: 100%;
      width: 100%;
    }

    .drawer-header {
      padding-block: var(--lustrous-space-s);
      padding-inline: var(--lustrous-space-l);
      border-bottom: 1px solid var(--lustrous-color-outline-variant);
    }

    .drawer-title {
      color: var(--eldamo-gold-bright);
    }

    .drawer-body {
      padding: var(--lustrous-space-l);
      display: flex;
      flex-direction: column;
      gap: var(--lustrous-space-m);
    }

    .drawer-footer {
      padding-block: var(--lustrous-space-s);
      padding-inline: var(--lustrous-space-l);
      border-top: 1px solid var(--lustrous-color-outline-variant);
      background-color: var(--lustrous-color-surface-container-low);
    }

    .event-card {
      padding-block: var(--lustrous-space-s);
      padding-inline: var(--lustrous-space-m);
      border-radius: var(--lustrous-radius-s);
      background-color: var(--lustrous-color-surface-container-high);
      border-inline-start: 3px solid var(--lustrous-color-outline-variant);
      display: flex;
      flex-direction: column;
      gap: var(--lustrous-space-xs);
      overflow-wrap: break-word;
    }

    .event-card.warning {
      border-inline-start-color: var(--lustrous-color-warning);
    }

    .event-card.error {
      border-inline-start-color: var(--lustrous-color-error);
    }

    .event-card.info {
      border-inline-start-color: var(--lustrous-color-primary);
    }

    .log-path {
      font-family: var(--lustrous-font-code);
      font-size: 0.75rem;
      overflow-wrap: anywhere;
    }

    .empty-state {
      text-align: center;
      padding-block: var(--lustrous-space-3xl);
      padding-inline: var(--lustrous-space-l);
    }
  `;

  private handleClose() {
    this.dispatchEvent(new CustomEvent("close-drawer", { bubbles: true, composed: true }));
  }

  private handleCloseRequest(e: Event) {
    if (e.target !== e.currentTarget) return;
    this.handleClose();
  }

  private async handleClear() {
    try {
      await invokeApi("clear_notification_history");
      this.dispatchEvent(new CustomEvent("history-cleared", { bubbles: true, composed: true }));
    } catch (err) {
      console.error("Failed to clear notification history:", err);
    }
  }

  private async handleCopyDiagnostics() {
    this.exporting = true;
    try {
      const bundle = await invokeApi<DiagnosticsBundle>("export_diagnostics");
      this.logPath = bundle.log_path || "";
      await navigator.clipboard.writeText(bundle.report || "");
      showSnack("Redacted diagnostics copied to clipboard", { variant: "positive", duration: 3500 });
    } catch (err) {
      console.error("Failed to copy diagnostics:", err);
      showSnack("Unable to copy diagnostics report", { variant: "error", duration: 3500 });
    } finally {
      this.exporting = false;
    }
  }

  private badgeTone(level: string): "default" | "warning" | "error" | "accent" {
    if (level === "error") return "error";
    if (level === "warning") return "warning";
    return "accent";
  }

  render() {
    return html`
      <lustrous-side-panel
        ?open=${this.open}
        label="Activity and Error Log"
        presentation="split"
        side="inline-end"
        margin="none"
        border-radius="none"
        @lustrous-close-request=${this.handleCloseRequest}
      >
        <div slot="header" class="drawer-header">
          <lustrous-flex align="center" justify="space-between" width="full">
            <lustrous-text class="drawer-title" variant="body-medium-emphasized" heading="2">
              Activity &amp; Error Log
            </lustrous-text>
            <lustrous-icon-button
              icon="close"
              size="s"
              aria-label="Close Activity Log"
              @click=${this.handleClose}
            ></lustrous-icon-button>
          </lustrous-flex>
        </div>

        <div class="drawer-body">
          <lustrous-text variant="caption" muted block>
            Local audit trail of database loads, offline fallbacks, optional AI requests, and errors. API keys and prompt bodies are never stored.
          </lustrous-text>

          ${this.logPath
            ? html`
                <lustrous-text class="log-path" variant="caption" muted block>
                  Log file: ${this.logPath}
                </lustrous-text>
              `
            : ""}

          ${this.events.length === 0
            ? html`
                <div class="empty-state">
                  <lustrous-text variant="body-small" muted>
                    No activity or errors recorded yet in this session.
                  </lustrous-text>
                </div>
              `
            : this.events.map(
                (ev) => html`
                  <div class="event-card ${ev.level}">
                    <lustrous-flex align="center" justify="space-between" gap="xs">
                      <lustrous-flex align="center" gap="xs">
                        <lustrous-badge size="compact" tone=${this.badgeTone(ev.level)}>
                          ${ev.level}
                        </lustrous-badge>
                        ${ev.category
                          ? html`<lustrous-badge size="compact">${ev.category}</lustrous-badge>`
                          : ""}
                      </lustrous-flex>
                      <lustrous-text variant="caption" muted>${ev.timestamp}</lustrous-text>
                    </lustrous-flex>
                    <lustrous-text variant="body-small" block>${ev.message}</lustrous-text>
                  </div>
                `
              )}
        </div>

        <div slot="footer" class="drawer-footer">
          <lustrous-flex align="center" justify="space-between" gap="s" wrap="wrap" width="full">
            <lustrous-flex align="center" gap="s">
              <lustrous-button
                variant="tonal"
                size="xs"
                icon="copy"
                ?disabled=${this.exporting}
                @click=${this.handleCopyDiagnostics}
              >
                ${this.exporting ? "Exporting..." : "Copy Diagnostics"}
              </lustrous-button>
              <lustrous-link
                href=${BUG_REPORT_URL}
                variant="muted"
                underline="hover"
                @click=${(e: Event) => {
                  e.preventDefault();
                  openExternalUrl(BUG_REPORT_URL);
                }}
              >
                Report Issue ↗
              </lustrous-link>
            </lustrous-flex>
            <lustrous-button
              variant="outline"
              size="xs"
              ?disabled=${this.events.length === 0}
              @click=${this.handleClear}
            >
              Clear
            </lustrous-button>
          </lustrous-flex>
        </div>
      </lustrous-side-panel>
    `;
  }
}
