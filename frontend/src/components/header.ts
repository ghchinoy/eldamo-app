import { LitElement, html, css } from "lit";
import { customElement, property } from "lit/decorators.js";
import "@ghchinoy/lustrous-lit/components/lustrous-flex";
import "@ghchinoy/lustrous-lit/components/lustrous-icon-button";
import "@ghchinoy/lustrous-lit/components/lustrous-text";

@customElement("eldamo-header")
export class EldamoHeader extends LitElement {
  @property({ type: String }) viewTitle = "Lexicon Search";
  @property({ type: Boolean }) sidebarCollapsed = false;
  @property({ type: Boolean }) hasUnreadNotifications = false;

  static styles = css`
    :host {
      display: block;
      background-color: var(--lustrous-color-background);
      border-bottom: 1px solid var(--lustrous-color-outline-variant);
      padding-block: var(--lustrous-space-s);
      padding-inline: var(--lustrous-space-xl);
    }

    .view-title {
      color: var(--eldamo-gold-bright);
    }
  `;

  private handleToggleSidebar() {
    this.dispatchEvent(new CustomEvent("toggle-sidebar", { bubbles: true, composed: true }));
  }

  private handleOpenNotifications() {
    this.dispatchEvent(new CustomEvent("open-notifications", { bubbles: true, composed: true }));
  }

  render() {
    return html`
      <lustrous-flex align="center" justify="space-between" gap="l" data-tauri-drag-region>
        <lustrous-flex align="center" gap="s">
          ${this.sidebarCollapsed
            ? html`
                <lustrous-icon-button
                  icon="sideNav"
                  size="s"
                  aria-label="Expand Sidebar"
                  @click=${this.handleToggleSidebar}
                ></lustrous-icon-button>
              `
            : ""}
          <lustrous-text class="view-title" variant="headline-small" heading="1">
            ${this.viewTitle}
          </lustrous-text>
        </lustrous-flex>

        <lustrous-icon-button
          icon="bell"
          size="s"
          ?badge=${this.hasUnreadNotifications}
          aria-label="Activity and error log"
          @click=${this.handleOpenNotifications}
        ></lustrous-icon-button>
      </lustrous-flex>
    `;
  }
}
