import { LitElement, html, css } from "lit";
import { customElement, property, state } from "lit/decorators.js";
import "@ghchinoy/lustrous-lit/components/lustrous-badge";
import "@ghchinoy/lustrous-lit/components/lustrous-button";
import "@ghchinoy/lustrous-lit/components/lustrous-flex";
import "@ghchinoy/lustrous-lit/components/lustrous-scrollable-box";
import "@ghchinoy/lustrous-lit/components/lustrous-spinner";
import "@ghchinoy/lustrous-lit/components/lustrous-text";
import "@ghchinoy/lustrous-lit/components/lustrous-text-area";
import { AssistantStreamEvent, invokeApi, isWails, onAssistantStream } from "../api";
import { renderMarkdown } from "../utils/markdown";
import { disableAutocorrectInRoot } from "../utils/disable-autocorrect";
import { WordEntry } from "./result-card";

export interface ChatMessage {
  id: string;
  turnId?: string;
  sender: "user" | "assistant";
  text: string;
  citations?: WordEntry[];
  toolsUsed?: string[];
  streaming?: boolean;
  cancelled?: boolean;
  timestamp: string;
}

const WELCOME_GREETING =
  "Mae govannen! I am the Lexicon Assistant, grounded in Paul Strack's Eldamo dataset. Ask me anything about Tolkien's Elvish languages, words, roots, or etymologies.";

function makeWelcomeMessage(): ChatMessage {
  return {
    id: `welcome-${Date.now()}`,
    sender: "assistant",
    text: WELCOME_GREETING,
    timestamp: new Date().toLocaleTimeString([], { hour: "2-digit", minute: "2-digit" }),
  };
}

function formatToolLabel(name: string): string {
  const labels: Record<string, string> = {
    local__search_fts: "Lexicon FTS Search",
    local__search_vector: "Semantic Vector Search",
    local__get_entry: "Entry Details",
    local__get_concordance: "Root Concordance",
    local__get_attestations_by_source: "Source Attestations",
    local__find_compounds_by_element: "Compound Element Lookup",
    local__analyze_prosody: "Syllable & Stress Analysis",
    local__compare_cognates: "Cognate Matrix",
    local__list_sound_laws: "Sound-Law Lookup",
  };
  return labels[name] || name;
}

@customElement("eldamo-chat-bar")
export class EldamoChatBar extends LitElement {
  @property({ type: Boolean }) hasApiKey = false;
  @state() private messages: ChatMessage[] = [makeWelcomeMessage()];
  @state() private inputPrompt = "";
  @state() private loading = false;
  @state() private activeTurnId = "";
  @state() private activeToolName = "";

  private unbindStream: (() => void) | null = null;
  private pendingEvents: AssistantStreamEvent[] = [];

  static styles = css`
    :host {
      display: flex;
      flex-direction: column;
      height: 100%;
      min-height: 0;
    }

    .chat-container {
      display: flex;
      flex-direction: column;
      flex: 1;
      min-height: 0;
      background-color: var(--lustrous-color-surface);
      border: 1px solid var(--lustrous-color-outline-variant);
      border-radius: var(--lustrous-radius-m);
      overflow: hidden;
    }

    .chat-header {
      padding-block: var(--lustrous-space-m);
      padding-inline: var(--lustrous-space-xl);
      border-bottom: 1px solid var(--lustrous-color-outline-variant);
      background-color: var(--lustrous-color-surface-container-low);
    }

    .chat-title {
      color: var(--eldamo-gold-bright);
    }

    .key-banner {
      padding-block: var(--lustrous-space-s);
      padding-inline: var(--lustrous-space-xl);
      background-color: var(--lustrous-color-surface-container);
      border-bottom: 1px solid var(--lustrous-color-outline-variant);
    }

    .messages-scroll {
      flex: 1;
      min-height: 0;
    }

    .message-list {
      padding: var(--lustrous-space-xl);
      display: flex;
      flex-direction: column;
      gap: var(--lustrous-space-xl);
    }

    .bubble-user {
      align-self: flex-end;
      max-width: 80%;
      background-color: var(--lustrous-color-user-bubble);
      color: var(--lustrous-color-on-primary-container);
      padding-block: var(--lustrous-space-m);
      padding-inline: var(--lustrous-space-l);
      border-radius: var(--lustrous-radius-l) var(--lustrous-radius-l) var(--lustrous-radius-xs) var(--lustrous-radius-l);
    }

    .user-text {
      white-space: pre-wrap;
    }

    .user-time {
      text-align: end;
      opacity: 0.75;
      margin-top: var(--lustrous-space-xs);
    }

    .bubble-assistant {
      align-self: flex-start;
      max-width: 90%;
      display: flex;
      flex-direction: column;
      gap: var(--lustrous-space-xs);
    }

    .assistant-markdown {
      font-family: var(--lustrous-font-body);
      font-size: 0.9375rem;
      line-height: 1.6;
      color: var(--lustrous-color-on-surface);
      overflow-wrap: break-word;
    }

    .md-root {
      display: flex;
      flex-direction: column;
      gap: var(--lustrous-space-s);
    }

    .md-p {
      margin: 0;
    }

    .md-h1,
    .md-h2,
    .md-h3 {
      margin: var(--lustrous-space-xs) 0 0;
      font-weight: 600;
      color: var(--eldamo-gold-bright);
    }

    .md-h1 { font-size: 1.05rem; }
    .md-h2 { font-size: 0.98rem; }
    .md-h3 { font-size: 0.94rem; }

    .md-ul,
    .md-ol {
      margin: 0;
      padding-inline-start: 1.25rem;
      display: flex;
      flex-direction: column;
      gap: var(--lustrous-space-xs);
    }

    .md-li {
      margin: 0;
    }

    .md-li-sub {
      margin-top: 2px;
      color: var(--lustrous-color-on-surface-variant);
      font-size: 0.875rem;
    }

    .md-strong {
      font-weight: 600;
      color: var(--lustrous-color-on-surface);
    }

    .md-em {
      font-style: italic;
    }

    .md-code {
      font-family: var(--lustrous-font-code);
      font-size: 0.84em;
      padding: 1px 5px;
      border-radius: var(--lustrous-radius-xs);
      background-color: var(--lustrous-color-surface-container-high);
    }

    .md-pre {
      margin: 0;
      padding: var(--lustrous-space-m);
      border-radius: var(--lustrous-radius-s);
      background-color: var(--lustrous-color-surface-container-high);
      font-family: var(--lustrous-font-code);
      font-size: 0.82rem;
      overflow-x: auto;
    }

    .tool-activity {
      display: inline-flex;
      align-items: center;
      gap: var(--lustrous-space-s);
      padding-block: var(--lustrous-space-xs);
      padding-inline: var(--lustrous-space-m);
      border-radius: var(--lustrous-radius-full);
      background-color: var(--lustrous-color-surface-container-high);
      align-self: flex-start;
    }

    .composer-area {
      padding-block: var(--lustrous-space-m);
      padding-inline: var(--lustrous-space-l);
      border-top: 1px solid var(--lustrous-color-outline-variant);
      background-color: var(--lustrous-color-surface-container-low);
      display: flex;
      gap: var(--lustrous-space-m);
      align-items: flex-end;
    }

    .composer-input {
      flex: 1;
    }
  `;

  connectedCallback() {
    super.connectedCallback();
    this.unbindStream = onAssistantStream((ev) => this.handleStreamEvent(ev));
  }

  disconnectedCallback() {
    super.disconnectedCallback();
    if (this.unbindStream) {
      this.unbindStream();
      this.unbindStream = null;
    }
  }

  private handleStreamEvent(ev: AssistantStreamEvent) {
    if (!ev.turn_id) return;
    if (!this.activeTurnId) {
      if (this.loading) {
        this.pendingEvents.push(ev);
      }
      return;
    }
    if (ev.turn_id !== this.activeTurnId) return;

    if (ev.type === "tool_start") {
      this.activeToolName = ev.tool_name || "";
      this.scrollToBottom();
      return;
    }

    if (ev.type === "tool_done") {
      this.activeToolName = "";
      return;
    }

    if (ev.type === "delta" && ev.delta) {
      this.messages = this.messages.map((m) =>
        m.turnId === ev.turn_id ? { ...m, text: m.text + ev.delta } : m
      );
      this.scrollToBottom();
      return;
    }

    if (ev.type === "done" || ev.type === "cancelled" || ev.type === "error") {
      this.activeToolName = "";
      this.loading = false;
      this.activeTurnId = "";
      this.messages = this.messages.map((m) => {
        if (m.turnId !== ev.turn_id) return m;
        const finalText =
          ev.text ||
          m.text ||
          (ev.type === "cancelled"
            ? "(Generation stopped)"
            : ev.error || "No response received.");
        return {
          ...m,
          text: finalText,
          citations: Array.isArray(ev.citations) ? ev.citations : m.citations,
          toolsUsed: Array.isArray(ev.tools_used) ? ev.tools_used : m.toolsUsed,
          streaming: false,
          cancelled: ev.type === "cancelled",
        };
      });
      this.scrollToBottom();
    }
  }

  private handleKeyDown(e: KeyboardEvent) {
    if (e.key === "Enter" && !e.shiftKey) {
      e.preventDefault();
      this.handleSend();
    }
  }

  private async handleSend() {
    const prompt = this.inputPrompt.trim();
    if (!prompt || this.loading) return;

    const now = new Date().toLocaleTimeString([], { hour: "2-digit", minute: "2-digit" });
    const userMsg: ChatMessage = {
      id: `user-${Date.now()}`,
      sender: "user",
      text: prompt,
      timestamp: now,
    };

    this.messages = [...this.messages, userMsg];
    this.inputPrompt = "";
    this.loading = true;
    this.activeToolName = "";
    this.scrollToBottom();

    // Use streaming Wails events when running inside the desktop app;
    // fall back to single-shot invokeApi in standalone Vite web dev mode.
    if (isWails()) {
      const assistantId = `assistant-${Date.now()}`;
      this.pendingEvents = [];
      try {
        const turnId = await invokeApi<string>("start_assistant_turn", { prompt });
        this.activeTurnId = turnId;
        this.messages = [
          ...this.messages,
          {
            id: assistantId,
            turnId,
            sender: "assistant",
            text: "",
            streaming: true,
            timestamp: now,
          },
        ];
        const buffered = this.pendingEvents;
        this.pendingEvents = [];
        for (const ev of buffered) {
          this.handleStreamEvent(ev);
        }
        this.scrollToBottom();
      } catch (e) {
        console.error("Failed to start streaming assistant turn:", e);
        this.loading = false;
        this.activeTurnId = "";
        this.messages = [
          ...this.messages,
          {
            id: assistantId,
            sender: "assistant",
            text: "Sorry, I encountered an error starting your query.",
            timestamp: now,
          },
        ];
      }
      return;
    }

    try {
      const res: { answer: string; citations?: WordEntry[] } = await invokeApi("ask_assistant", { prompt });
      this.messages = [
        ...this.messages,
        {
          id: `assistant-${Date.now()}`,
          sender: "assistant",
          text: res.answer || "No response received.",
          citations: Array.isArray(res.citations) ? res.citations : [],
          timestamp: now,
        },
      ];
    } catch (e) {
      console.error("Assistant query error:", e);
      this.messages = [
        ...this.messages,
        {
          id: `assistant-${Date.now()}`,
          sender: "assistant",
          text: "Sorry, I encountered an error answering your query.",
          timestamp: now,
        },
      ];
    } finally {
      this.loading = false;
      this.scrollToBottom();
    }
  }

  private async handleStop() {
    if (!this.loading) return;
    try {
      await invokeApi("cancel_assistant_turn");
    } catch (e) {
      console.error("Failed to cancel assistant turn:", e);
    }
  }

  private async handleNewChat() {
    try {
      await invokeApi("reset_assistant_session");
    } catch (e) {
      console.warn("Failed to reset assistant session:", e);
    }
    this.loading = false;
    this.activeTurnId = "";
    this.activeToolName = "";
    this.messages = [makeWelcomeMessage()];
  }

  private scrollToBottom() {
    setTimeout(() => {
      const scroller = this.shadowRoot?.querySelector("lustrous-scrollable-box");
      if (scroller) {
        scroller.scrollTop = scroller.scrollHeight;
      }
    }, 30);
  }

  private handleSelectCitation(pageID: number) {
    this.dispatchEvent(
      new CustomEvent("select-entry", {
        detail: { page_id: pageID },
        bubbles: true,
        composed: true,
      })
    );
  }

  protected updated() {
    disableAutocorrectInRoot(this.shadowRoot);
  }

  render() {
    return html`
      <div class="chat-container">
        <div class="chat-header">
          <lustrous-flex align="center" justify="space-between" gap="m" wrap="wrap">
            <lustrous-text class="chat-title" variant="headline-small" heading="2">
              Lexicon Assistant
            </lustrous-text>
            <lustrous-flex align="center" gap="s">
              <lustrous-badge tone=${this.hasApiKey ? "positive" : "default"}>
                ${this.hasApiKey ? "Lexicon Grounded AI" : "Offline Lexicon Fallback"}
              </lustrous-badge>
              <lustrous-button
                variant="outline"
                size="xs"
                icon="add"
                @click=${this.handleNewChat}
              >
                New Chat
              </lustrous-button>
            </lustrous-flex>
          </lustrous-flex>
        </div>

        ${!this.hasApiKey
          ? html`
              <div class="key-banner">
                <lustrous-text variant="caption" muted>
                  Optional online AI feature: add your Gemini API key in Settings for conversational answers, or ask questions now for grounded offline lexicon matches.
                </lustrous-text>
              </div>
            `
          : ""}

        <lustrous-scrollable-box class="messages-scroll" label="Assistant conversation">
          <div class="message-list" role="log" aria-live="polite">
            ${this.messages.map((m) =>
              m.sender === "user"
                ? html`
                    <div class="bubble-user">
                      <lustrous-text class="user-text" variant="body-medium" block>${m.text}</lustrous-text>
                      <div class="user-time">
                        <lustrous-text variant="caption">${m.timestamp}</lustrous-text>
                      </div>
                    </div>
                  `
                : html`
                    <div class="bubble-assistant">
                      <lustrous-text variant="overline" muted>Assistant</lustrous-text>

                      ${m.streaming && this.activeToolName
                        ? html`
                            <div class="tool-activity">
                              <lustrous-spinner size="s" label="Consulting local lexicon"></lustrous-spinner>
                              <lustrous-text variant="caption" muted>
                                Consulting ${formatToolLabel(this.activeToolName)}…
                              </lustrous-text>
                            </div>
                          `
                        : ""}

                      ${m.text
                        ? html`<div class="assistant-markdown">${renderMarkdown(m.text)}</div>`
                        : m.streaming && !this.activeToolName
                        ? html`<lustrous-spinner size="s" label="Generating response"></lustrous-spinner>`
                        : ""}

                      ${m.cancelled
                        ? html`<lustrous-text variant="caption" muted>Stopped by user.</lustrous-text>`
                        : ""}

                      ${m.toolsUsed && m.toolsUsed.length > 0
                        ? html`
                            <lustrous-flex align="center" gap="xs" wrap="wrap">
                              <lustrous-text variant="caption" muted>Lexicon Tools:</lustrous-text>
                              ${m.toolsUsed.map(
                                (t) => html`<lustrous-badge size="compact">${formatToolLabel(t)}</lustrous-badge>`
                              )}
                            </lustrous-flex>
                          `
                        : ""}

                      ${m.citations && m.citations.length > 0
                        ? html`
                            <lustrous-flex align="center" gap="xs" wrap="wrap" margin-top="s">
                              <lustrous-text variant="caption" muted>Referenced Lexicon Entries:</lustrous-text>
                              ${m.citations.map(
                                (c) => html`
                                  <lustrous-button
                                    size="xs"
                                    variant="tonal"
                                    shape="pill"
                                    icon="book"
                                    @click=${() => this.handleSelectCitation(c.page_id)}
                                  >
                                    ${c.v} (${c.l})
                                  </lustrous-button>
                                `
                              )}
                            </lustrous-flex>
                          `
                        : ""}
                      <lustrous-text variant="caption" muted>${m.timestamp}</lustrous-text>
                    </div>
                  `
            )}
          </div>
        </lustrous-scrollable-box>

        <div class="composer-area">
          <lustrous-text-area
            class="composer-input"
            aria-label="Ask the Lexicon Assistant"
            placeholder="Ask a question about Elvish words, grammar, roots, or etymologies..."
            rows="1"
            max-rows="5"
            auto-grow
            .value=${this.inputPrompt}
            @input=${(e: Event) => (this.inputPrompt = (e.target as HTMLTextAreaElement).value)}
            @keydown=${this.handleKeyDown}
          ></lustrous-text-area>
          ${this.loading
            ? html`
                <lustrous-button
                  variant="outline"
                  size="s"
                  icon="stop"
                  @click=${this.handleStop}
                >
                  Stop
                </lustrous-button>
              `
            : html`
                <lustrous-button
                  variant="accent"
                  size="s"
                  icon="send"
                  ?disabled=${!this.inputPrompt.trim()}
                  @click=${this.handleSend}
                >
                  Send
                </lustrous-button>
              `}
        </div>
      </div>
    `;
  }
}
