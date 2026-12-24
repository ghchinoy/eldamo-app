import { LitElement, html, css } from "lit";
import { customElement, property } from "lit/decorators.js";
import "@ghchinoy/lustrous-lit/components/lustrous-grid";
import "@ghchinoy/lustrous-lit/components/lustrous-select";
import { CategoryGroup, Category } from "../api";

@customElement("eldamo-domain-bar")
export class EldamoDomainBar extends LitElement {
  @property({ type: Array }) categoryGroups: CategoryGroup[] = [];
  @property({ type: String }) selectedGroupID = "";
  @property({ type: String }) selectedCategoryID = "";

  static styles = css`
    :host {
      display: block;
    }

    .domain-card {
      background-color: var(--lustrous-color-surface);
      border: 1px solid var(--lustrous-color-outline-variant);
      border-radius: var(--lustrous-radius-m);
      padding: var(--lustrous-space-xl);
    }
  `;

  private handleGroupChange(e: CustomEvent<{ value: string }>) {
    this.selectedGroupID = e.detail.value;
    const group = this.categoryGroups.find((g) => g.group_id === this.selectedGroupID);
    if (group && group.categories.length > 0) {
      this.selectedCategoryID = group.categories[0].id;
    } else {
      this.selectedCategoryID = "";
    }
    this.emitDomainChange();
  }

  private handleCategoryChange(e: CustomEvent<{ value: string }>) {
    this.selectedCategoryID = e.detail.value;
    this.emitDomainChange();
  }

  private emitDomainChange() {
    this.dispatchEvent(
      new CustomEvent("domain-change", {
        detail: {
          category_id: this.selectedCategoryID,
          group_id: this.selectedGroupID,
        },
        bubbles: true,
        composed: true,
      })
    );
  }

  render() {
    const currentGroup = this.categoryGroups.find((g) => g.group_id === this.selectedGroupID);
    const categories: Category[] = currentGroup ? currentGroup.categories : [];

    const groupOptions = this.categoryGroups.map((g) => ({
      value: g.group_id,
      label: `${g.group_label} (${g.group_id})`,
    }));

    const catOptions = categories.map((c) => ({
      value: c.id,
      label: `${c.label} (${c.id}) — ${c.word_count} words`,
    }));

    return html`
      <div class="domain-card">
        <lustrous-grid columns="2" mobile-columns="1" gap="l">
          <lustrous-select
            label="Semantic Domain Group"
            placeholder="Select Category Group..."
            .options=${groupOptions}
            .value=${this.selectedGroupID}
            @lustrous-change=${this.handleGroupChange}
          ></lustrous-select>

          <lustrous-select
            label="Sub-Category"
            placeholder="Select Sub-Category..."
            .options=${catOptions}
            .value=${this.selectedCategoryID}
            ?disabled=${categories.length === 0}
            @lustrous-change=${this.handleCategoryChange}
          ></lustrous-select>
        </lustrous-grid>
      </div>
    `;
  }
}
