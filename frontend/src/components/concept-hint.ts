import { LitElement, html, css } from "lit";
import { customElement, property, state } from "lit/decorators.js";
import "@ghchinoy/lustrous-lit/components/lustrous-flex";
import "@ghchinoy/lustrous-lit/components/lustrous-icon-button";
import "@ghchinoy/lustrous-lit/components/lustrous-link";
import "@ghchinoy/lustrous-lit/components/lustrous-text";
import { openExternalUrl } from "../api";
import {
  getLearningMode,
  LEARNING_MODE_EVENT,
  LINGUISTIC_CONCEPTS,
  LinguisticTopicId,
} from "../services/linguistics-guide";

/**
 * Reusable progressive-disclosure educational explainer for linguistic sections.
 * Renders a subtle "?" info trigger beside any section header; expands into a
 * plain-English What / How / Example card on click or when Learning Mode is on.
 */
@customElement("eldamo-concept-hint")
export class EldamoConceptHint extends LitElement {
  @property({ type: String }) topic: LinguisticTopicId = "compound-elements";
  @property({ type: String }) heading = "";

  @state() private expanded = false;
  private manualOverride: boolean | null = null;

  static styles = css`
    :host {
      display: block;
    }

    .header-row {
      display: flex;
      align-items: center;
      justify-content: space-between;
      gap: var(--lustrous-space-xs);
      border-bottom: 1px solid var(--lustrous-color-outline-variant);
      padding-bottom: var(--lustrous-space-xs);
    }

    .section-title {
      color: var(--eldamo-gold);
    }

    .hint-card {
      margin-top: var(--lustrous-space-xs);
      padding-block: var(--lustrous-space-s);
      padding-inline: var(--lustrous-space-m);
      border-radius: var(--lustrous-radius-s);
      background-color: var(--lustrous-color-surface-container-low);
      border: 1px solid var(--lustrous-color-outline-variant);
      border-inline-start: 3px solid var(--eldamo-gold);
      display: flex;
      flex-direction: column;
      gap: var(--lustrous-space-xs);
    }

    .hint-example {
      color: var(--lustrous-color-on-surface-variant);
      font-style: italic;
    }

    .hint-link {
      font-size: 0.75rem;
      line-height: 1.4;
      align-self: flex-start;
    }
  `;

  private onLearningModeChanged = (e: Event) => {
    const enabled = Boolean((e as CustomEvent<{ enabled: boolean }>).detail?.enabled);
    if (this.manualOverride === null) {
      this.expanded = enabled;
    }
  };

  connectedCallback() {
    super.connectedCallback();
    this.expanded = getLearningMode();
    window.addEventListener(LEARNING_MODE_EVENT, this.onLearningModeChanged);
  }

  disconnectedCallback() {
    super.disconnectedCallback();
    window.removeEventListener(LEARNING_MODE_EVENT, this.onLearningModeChanged);
  }

  private toggle() {
    this.expanded = !this.expanded;
    this.manualOverride = this.expanded;
  }

  render() {
    const guide = LINGUISTIC_CONCEPTS[this.topic];
    const label = this.heading || guide?.title || "Linguistic Note";

    return html`
      <div class="header-row">
        <lustrous-text class="section-title" variant="overline" block>${label}</lustrous-text>
        ${guide
          ? html`
              <lustrous-icon-button
                icon="info"
                size="s"
                aria-label=${`Explain ${guide.title}`}
                aria-expanded=${this.expanded ? "true" : "false"}
                @click=${this.toggle}
              ></lustrous-icon-button>
            `
          : ""}
      </div>

      ${this.expanded && guide
        ? html`
            <div class="hint-card" role="note" aria-label=${guide.title}>
              <lustrous-text variant="body-small" block>
                <strong>What it is:</strong> ${guide.whatItIs}
              </lustrous-text>
              <lustrous-text variant="body-small" block>
                <strong>How to use it:</strong> ${guide.howToUse}
              </lustrous-text>
              <lustrous-text class="hint-example" variant="caption" block>
                Example: ${guide.example}
              </lustrous-text>
              ${guide.guideUrl
                ? html`
                    <lustrous-link
                      class="hint-link"
                      href=${guide.guideUrl}
                      variant="primary"
                      underline="hover"
                      @click=${(e: Event) => {
                        e.preventDefault();
                        openExternalUrl(guide.guideUrl!);
                      }}
                    >
                      Read guide ↗
                    </lustrous-link>
                  `
                : ""}
            </div>
          `
        : ""}
    `;
  }
}
