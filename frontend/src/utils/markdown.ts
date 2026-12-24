import { html, TemplateResult } from "lit";

type InlineNode = string | TemplateResult;

/**
 * Renders inline Markdown (**bold**, *italic*, `code`) into safe Lit TemplateResults
 * without innerHTML or unsafeHTML (strict CSP & XSS safe).
 */
function renderInline(text: string): InlineNode[] {
  const nodes: InlineNode[] = [];
  const pattern = /(`[^`\n]+`|\*\*[^*\n]+?\*\*|\*[^*\n]+?\*)/g;
  let lastIndex = 0;
  let match: RegExpExecArray | null;

  while ((match = pattern.exec(text)) !== null) {
    if (match.index > lastIndex) {
      nodes.push(text.slice(lastIndex, match.index));
    }
    const token = match[0];
    if (token.startsWith("`") && token.endsWith("`")) {
      nodes.push(html`<code class="md-code">${token.slice(1, -1)}</code>`);
    } else if (token.startsWith("**") && token.endsWith("**")) {
      nodes.push(html`<strong class="md-strong">${renderInline(token.slice(2, -2))}</strong>`);
    } else if (token.startsWith("*") && token.endsWith("*")) {
      nodes.push(html`<em class="md-em">${renderInline(token.slice(1, -1))}</em>`);
    } else {
      nodes.push(token);
    }
    lastIndex = pattern.lastIndex;
  }

  if (lastIndex < text.length) {
    nodes.push(text.slice(lastIndex));
  }
  return nodes;
}

/**
 * Renders block Markdown (headings, paragraphs, bullet/numbered lists, fenced code blocks)
 * into safe Lit TemplateResults.
 */
export function renderMarkdown(source: string): TemplateResult {
  const normalized = (source || "").replace(/\r\n/g, "\n");
  const lines = normalized.split("\n");
  const blocks: TemplateResult[] = [];

  let i = 0;
  while (i < lines.length) {
    const raw = lines[i];
    const trimmed = raw.trim();

    if (!trimmed) {
      i++;
      continue;
    }

    // Fenced code block
    if (trimmed.startsWith("```")) {
      const codeLines: string[] = [];
      i++;
      while (i < lines.length && !lines[i].trim().startsWith("```")) {
        codeLines.push(lines[i]);
        i++;
      }
      if (i < lines.length) i++;
      blocks.push(html`<pre class="md-pre"><code>${codeLines.join("\n")}</code></pre>`);
      continue;
    }

    // Heading (#, ##, ###)
    const headingMatch = /^(#{1,3})\s+(.*)$/.exec(trimmed);
    if (headingMatch) {
      const level = headingMatch[1].length;
      const content = renderInline(headingMatch[2]);
      if (level === 1) {
        blocks.push(html`<h3 class="md-h1">${content}</h3>`);
      } else if (level === 2) {
        blocks.push(html`<h4 class="md-h2">${content}</h4>`);
      } else {
        blocks.push(html`<h5 class="md-h3">${content}</h5>`);
      }
      i++;
      continue;
    }

    // Unordered list (- , * , • )
    if (/^(?:[-*•])\s+/.test(trimmed)) {
      const items: TemplateResult[] = [];
      while (i < lines.length) {
        const lineTrim = lines[i].trim();
        const bullet = /^(?:[-*•])\s+(.*)$/.exec(lineTrim);
        if (!bullet) break;
        const itemLines = [bullet[1]];
        i++;
        // Gather indented continuation lines belonging to this bullet
        while (
          i < lines.length &&
          lines[i].trim() !== "" &&
          /^\s{2,}/.test(lines[i]) &&
          !/^(?:[-*•]|\d+\.)\s+/.test(lines[i].trim())
        ) {
          itemLines.push(lines[i].trim());
          i++;
        }
        items.push(
          html`<li class="md-li">
            ${itemLines.map((l, idx) =>
              idx === 0 ? renderInline(l) : html`<div class="md-li-sub">${renderInline(l)}</div>`
            )}
          </li>`
        );
      }
      blocks.push(html`<ul class="md-ul">${items}</ul>`);
      continue;
    }

    // Ordered list (1. )
    if (/^\d+\.\s+/.test(trimmed)) {
      const items: TemplateResult[] = [];
      while (i < lines.length) {
        const numbered = /^\d+\.\s+(.*)$/.exec(lines[i].trim());
        if (!numbered) break;
        items.push(html`<li class="md-li">${renderInline(numbered[1])}</li>`);
        i++;
      }
      blocks.push(html`<ol class="md-ol">${items}</ol>`);
      continue;
    }

    // Paragraph (coalesce contiguous non-special lines)
    const paraLines: string[] = [];
    while (
      i < lines.length &&
      lines[i].trim() !== "" &&
      !lines[i].trim().startsWith("```") &&
      !/^#{1,3}\s+/.test(lines[i].trim()) &&
      !/^(?:[-*•]|\d+\.)\s+/.test(lines[i].trim())
    ) {
      paraLines.push(lines[i].trim());
      i++;
    }
    blocks.push(
      html`<p class="md-p">
        ${paraLines.map((l, idx) => (idx === 0 ? renderInline(l) : html`<br />${renderInline(l)}`))}
      </p>`
    );
  }

  return html`<div class="md-root">${blocks}</div>`;
}
