import { LitElement, html, css } from "lit";
import { customElement, property, state } from "lit/decorators.js";
import "@ghchinoy/lustrous-lit/components/lustrous-badge";
import "@ghchinoy/lustrous-lit/components/lustrous-button";
import "@ghchinoy/lustrous-lit/components/lustrous-flex";
import "@ghchinoy/lustrous-lit/components/lustrous-scrollable-box";
import "@ghchinoy/lustrous-lit/components/lustrous-spinner";
import "@ghchinoy/lustrous-lit/components/lustrous-text";
import "@ghchinoy/lustrous-lit/components/lustrous-text-area";
import { invokeApi } from "../api";
import { WordEntry } from "./result-card";

export interface ChatMessage {
  id: string;
  sender: "user" | "assistant";
  text: string;
  citations?: WordEntry[];
  timestamp: string;
}

@customElement("eldamo-chat-bar")
export class EldamoChatBar extends LitElement {
  @property({ type: Boolean }) hasApiKey = false;
  @state() private messages: ChatMessage[] = [
    {
      id: "welcome-1",
      sender: "assistant",
      text: "Mae govannen! I am the Eldamo Lexicon Assistant. Ask me anything about Tolkien's Elvish languages, words, roots, or etymologies.",
      timestamp: new Date().toLocaleTimeString([], { hour: "2-digit", minute: "2-digit" }),
    },
  ];
  @state() private inputPrompt = "";
  @state() private loading = false;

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

    .assistant-text {
      white-space: pre-wrap;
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

  private handleKeyDown(e: KeyboardEvent) {
    if (e.key === "Enter" && !e.shiftKey) {
      e.preventDefault();
      this.handleSend();
    }
  }

  private async handleSend() {
    const prompt = this.inputPrompt.trim();
    if (!prompt || this.loading) return;

    const userMsg: ChatMessage = {
      id: `user-${Date.now()}`,
      sender: "user",
      text: prompt,
      timestamp: new Date().toLocaleTimeString([], { hour: "2-digit", minute: "2-digit" }),
    };

    this.messages = [...this.messages, userMsg];
    this.inputPrompt = "";
    this.loading = true;

    try {
      const res: { answer: string; citations?: WordEntry[] } = await invokeApi("ask_assistant", { prompt });
      const assistantMsg: ChatMessage = {
        id: `assistant-${Date.now()}`,
        sender: "assistant",
        text: res.answer || "No response received.",
        citations: Array.isArray(res.citations) ? res.citations : [],
        timestamp: new Date().toLocaleTimeString([], { hour: "2-digit", minute: "2-digit" }),
      };
      this.messages = [...this.messages, assistantMsg];
    } catch (e) {
      console.error("Assistant query error:", e);
      const errorMsg: ChatMessage = {
        id: `assistant-${Date.now()}`,
        sender: "assistant",
        text: "Sorry, I encountered an error answering your query.",
        timestamp: new Date().toLocaleTimeString([], { hour: "2-digit", minute: "2-digit" }),
      };
      this.messages = [...this.messages, errorMsg];
    } finally {
      this.loading = false;
      this.scrollToBottom();
    }
  }

  private scrollToBottom() {
    setTimeout(() => {
      const scroller = this.shadowRoot?.querySelector("lustrous-scrollable-box");
      if (scroller) {
        scroller.scrollTop = scroller.scrollHeight;
      }
    }, 50);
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

  render() {
    return html`
      <div class="chat-container">
        <div class="chat-header">
          <lustrous-flex align="center" justify="space-between" gap="m" wrap="wrap">
            <lustrous-text class="chat-title" variant="headline-small" heading="2">
              Eldamo Lexicon Assistant
            </lustrous-text>
            <lustrous-badge tone=${this.hasApiKey ? "positive" : "default"}>
              ${this.hasApiKey ? "Lexicon Grounded AI" : "Offline Lexicon Fallback"}
            </lustrous-badge>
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
                      <lustrous-text class="assistant-text" variant="body-medium" block>${m.text}</lustrous-text>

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

            ${this.loading
              ? html`
                  <div class="bubble-assistant">
                    <lustrous-text variant="overline" muted>Assistant</lustrous-text>
                    <lustrous-spinner size="s" label="Generating response"></lustrous-spinner>
                  </div>
                `
              : ""}
          </div>
        </lustrous-scrollable-box>

        <div class="composer-area">
          <lustrous-text-area
            class="composer-input"
            aria-label="Ask the Eldamo Lexicon Assistant"
            placeholder="Ask a question about Elvish words, grammar, roots, or etymologies..."
            rows="1"
            max-rows="5"
            auto-grow
            .value=${this.inputPrompt}
            @input=${(e: Event) => (this.inputPrompt = (e.target as HTMLTextAreaElement).value)}
            @keydown=${this.handleKeyDown}
          ></lustrous-text-area>
          <lustrous-button
            variant="accent"
            size="s"
            icon="send"
            ?disabled=${!this.inputPrompt.trim() || this.loading}
            @click=${this.handleSend}
          >
            Send
          </lustrous-button>
        </div>
      </div>
    `;
  }
}
