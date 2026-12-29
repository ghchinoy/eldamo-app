import { LitElement, html, css } from "lit";
import { customElement, property, state } from "lit/decorators.js";
import "@ghchinoy/lustrous-lit/components/lustrous-badge";
import "@ghchinoy/lustrous-lit/components/lustrous-button";
import "@ghchinoy/lustrous-lit/components/lustrous-icon-button";
import "@ghchinoy/lustrous-lit/components/lustrous-sidebar";
import { WordEntry } from "./result-card";

export interface HistoryItem {
  page_id: number;
  v: string;
  l: string;
  gloss: string;
}

const RECENT_KEY = "eldamo_recent_entries";
const PINNED_KEY = "eldamo_pinned_entries";

export function getRecentEntries(): HistoryItem[] {
  try {
    const raw = localStorage.getItem(RECENT_KEY);
    if (!raw) return [];
    const parsed = JSON.parse(raw);
    return Array.isArray(parsed) ? parsed : [];
  } catch {
    return [];
  }
}

export function addRecentEntry(entry: WordEntry): HistoryItem[] {
  const list = getRecentEntries().filter((item) => item.page_id !== entry.page_id);
  const newItem: HistoryItem = {
    page_id: entry.page_id,
    v: entry.v,
    l: entry.l,
    gloss: entry.gloss || "",
  };
  const updated = [newItem, ...list].slice(0, 15);
  try {
    localStorage.setItem(RECENT_KEY, JSON.stringify(updated));
  } catch (e) {
    console.error("Failed to save recent entries:", e);
  }
  return updated;
}

export function getPinnedEntries(): HistoryItem[] {
  try {
    const raw = localStorage.getItem(PINNED_KEY);
    if (!raw) return [];
    const parsed = JSON.parse(raw);
    return Array.isArray(parsed) ? parsed : [];
  } catch {
    return [];
  }
}

export function togglePinEntry(item: HistoryItem): HistoryItem[] {
  const current = getPinnedEntries();
  const exists = current.some((p) => p.page_id === item.page_id);
  const updated = exists
    ? current.filter((p) => p.page_id !== item.page_id)
    : [item, ...current];
  try {
    localStorage.setItem(PINNED_KEY, JSON.stringify(updated));
  } catch (e) {
    console.error("Failed to save pinned entries:", e);
  }
  return updated;
}

@customElement("eldamo-sidebar")
export class EldamoSidebar extends LitElement {
  @property({ type: String }) viewMode: "search" | "browse" | "domain" | "concordance" | "transliterator" | "chat" | "settings" = "search";
  @property({ type: Boolean }) collapsed = false;
  @property({ type: Boolean }) aiEnabled = true;
  @property({ type: Boolean }) hasApiKey = false;

  @state() private recentList: HistoryItem[] = [];
  @state() private pinnedList: HistoryItem[] = [];

  static styles = css`
    :host {
      display: block;
      height: 100%;
    }

    lustrous-sidebar {
      height: 100%;
    }

    .brand-wordmark {
      color: var(--eldamo-gold-bright);
    }

    .history-row {
      display: flex;
      align-items: center;
      justify-content: space-between;
      gap: var(--lustrous-space-xs);
      padding-block: 2px;
      padding-inline: var(--lustrous-space-s);
      border-radius: var(--lustrous-radius-s);
    }

    .history-row:hover {
      background-color: var(--lustrous-color-surface-container-high);
    }

    .history-btn {
      flex: 1;
      min-width: 0;
      text-align: start;
      background: transparent;
      border: none;
      padding-block: var(--lustrous-space-xs);
      padding-inline: var(--lustrous-space-xs);
      border-radius: var(--lustrous-radius-xs);
      font-family: var(--lustrous-font-sans);
      font-size: 0.875rem;
      color: var(--lustrous-color-on-surface);
      cursor: pointer;
      white-space: nowrap;
      overflow: hidden;
      text-overflow: ellipsis;
    }

    .history-btn:focus-visible {
      outline: 2px solid var(--lustrous-focus-ring-color);
      outline-offset: 2px;
    }

    .word {
      font-weight: 600;
      color: var(--eldamo-gold-bright);
    }

    .lang {
      color: var(--lustrous-color-on-surface-variant);
      margin-inline-start: var(--lustrous-space-xs);
    }

    .pin-btn {
      opacity: 0;
      transition: opacity 0.15s ease;
    }

    .history-row:hover .pin-btn,
    .history-row:focus-within .pin-btn,
    .history-row.pinned .pin-btn {
      opacity: 1;
    }

    .footer-actions {
      display: flex;
      align-items: center;
      justify-content: space-between;
      width: 100%;
      gap: var(--lustrous-space-xs);
    }
  `;

  connectedCallback() {
    super.connectedCallback();
    this.refreshHistory();
  }

  refreshHistory() {
    this.recentList = getRecentEntries();
    this.pinnedList = getPinnedEntries();
  }

  private handleModeSelect(mode: "search" | "browse" | "domain" | "concordance" | "transliterator" | "chat" | "settings") {
    this.dispatchEvent(
      new CustomEvent("mode-change", {
        detail: { mode },
        bubbles: true,
        composed: true,
      })
    );
  }

  private handleToggleCollapse(e?: Event) {
    if (e instanceof CustomEvent) {
      e.preventDefault();
    }
    this.dispatchEvent(new CustomEvent("toggle-sidebar", { bubbles: true, composed: true }));
  }

  private handleSelectHistory(item: HistoryItem) {
    this.dispatchEvent(
      new CustomEvent("select-entry", {
        detail: { page_id: item.page_id },
        bubbles: true,
        composed: true,
      })
    );
  }

  private handleTogglePin(e: Event, item: HistoryItem) {
    e.stopPropagation();
    this.pinnedList = togglePinEntry(item);
  }

  private handleOpenSettings() {
    this.dispatchEvent(new CustomEvent("open-settings", { bubbles: true, composed: true }));
  }

  private handleOpenAbout() {
    this.dispatchEvent(new CustomEvent("open-about", { bubbles: true, composed: true }));
  }

  render() {
    const isPinned = (id: number) => this.pinnedList.some((p) => p.page_id === id);

    return html`
      <lustrous-sidebar surface-tone="surface" @lustrous-change=${this.handleToggleCollapse}>
        <lustrous-sidebar-header
          label="Mithlond Reader"
          hide-logo
          collapse-label="Collapse Sidebar"
          expand-label="Expand Sidebar"
        ></lustrous-sidebar-header>

        <lustrous-sidebar-nav label="Primary navigation">
          <lustrous-sidebar-scroll-area>
            <lustrous-sidebar-section heading="Offline Lexicon">
              <lustrous-sidebar-item
                icon="search"
                label="Search"
                ?active=${this.viewMode === "search"}
                @click=${() => this.handleModeSelect("search")}
              ></lustrous-sidebar-item>
              <lustrous-sidebar-item
                icon="formatListBulleted"
                label="Browse A–Z"
                ?active=${this.viewMode === "browse"}
                @click=${() => this.handleModeSelect("browse")}
              ></lustrous-sidebar-item>
              <lustrous-sidebar-item
                icon="domain"
                label="Domains"
                ?active=${this.viewMode === "domain"}
                @click=${() => this.handleModeSelect("domain")}
              ></lustrous-sidebar-item>
              <lustrous-sidebar-item
                icon="menuBook"
                label="Concordance"
                ?active=${this.viewMode === "concordance"}
                @click=${() => this.handleModeSelect("concordance")}
              ></lustrous-sidebar-item>
              <lustrous-sidebar-item
                icon="draw"
                label="Tengwar"
                ?active=${this.viewMode === "transliterator"}
                @click=${() => this.handleModeSelect("transliterator")}
              ></lustrous-sidebar-item>
            </lustrous-sidebar-section>

            ${this.aiEnabled
              ? html`
                  <lustrous-sidebar-section heading="Optional AI">
                    <lustrous-sidebar-item
                      icon="chatSpark2"
                      label="Lexicon Assistant"
                      ?active=${this.viewMode === "chat"}
                      @click=${() => this.handleModeSelect("chat")}
                    >
                      <lustrous-badge
                        slot="badge"
                        size="compact"
                        tone=${this.hasApiKey ? "positive" : "default"}
                      >
                        ${this.hasApiKey ? "Online" : "Opt-in"}
                      </lustrous-badge>
                    </lustrous-sidebar-item>
                  </lustrous-sidebar-section>
                `
              : ""}

            ${this.pinnedList.length > 0
              ? html`
                  <lustrous-sidebar-section heading="Pinned Entries">
                    ${this.pinnedList.map(
                      (item) => html`
                        <div class="history-row pinned">
                          <button type="button" class="history-btn" @click=${() => this.handleSelectHistory(item)}>
                            <span class="word">${item.v}</span>
                            <span class="lang">(${item.l})</span>
                          </button>
                          <lustrous-icon-button
                            class="pin-btn"
                            icon="unpin"
                            size="xs"
                            aria-label="Unpin ${item.v}"
                            @click=${(e: Event) => this.handleTogglePin(e, item)}
                          ></lustrous-icon-button>
                        </div>
                      `
                    )}
                  </lustrous-sidebar-section>
                `
              : ""}

            ${this.recentList.length > 0
              ? html`
                  <lustrous-sidebar-section heading="Recent Entries">
                    ${this.recentList.map(
                      (item) => html`
                        <div class="history-row">
                          <button type="button" class="history-btn" @click=${() => this.handleSelectHistory(item)}>
                            <span class="word">${item.v}</span>
                            <span class="lang">(${item.l})</span>
                          </button>
                          <lustrous-icon-button
                            class="pin-btn"
                            icon=${isPinned(item.page_id) ? "unpin" : "pin"}
                            size="xs"
                            aria-label=${isPinned(item.page_id) ? `Unpin ${item.v}` : `Pin ${item.v}`}
                            @click=${(e: Event) => this.handleTogglePin(e, item)}
                          ></lustrous-icon-button>
                        </div>
                      `
                    )}
                  </lustrous-sidebar-section>
                `
              : ""}
          </lustrous-sidebar-scroll-area>
        </lustrous-sidebar-nav>

        <lustrous-sidebar-footer>
          <div class="footer-actions">
            <lustrous-button variant="on-surface-variant" size="s" icon="info" @click=${this.handleOpenAbout}>
              About
            </lustrous-button>
            <lustrous-button variant="on-surface-variant" size="s" icon="settings" @click=${this.handleOpenSettings}>
              Settings
            </lustrous-button>
          </div>
        </lustrous-sidebar-footer>
      </lustrous-sidebar>
    `;
  }
}
