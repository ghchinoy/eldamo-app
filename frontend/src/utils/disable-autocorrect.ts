/**
 * Disables native OS autocorrect, autocapitalize, and spellcheck on inner
 * Shadow DOM <input> / <textarea> controls rendered by Lustrous text components.
 *
 * On macOS WKWebView (Wails v2), WebKit enables system autocorrect by default
 * on native text controls unless `autocorrect="off"` is set directly on the
 * underlying <input> or <textarea>, which otherwise silently rewrites Elvish
 * terms (e.g., "quenya" -> "query"). Tracked upstream in ghchinoy/lustrous-lit#31.
 */
const LUSTROUS_INPUT_SELECTOR =
  "lustrous-text-input, lustrous-text-area, lustrous-search-bar";

export function disableAutocorrectInRoot(
  root: ShadowRoot | Document | null | undefined
): void {
  if (!root) return;
  const hosts = root.querySelectorAll<HTMLElement>(LUSTROUS_INPUT_SELECTOR);
  hosts.forEach((host) => {
    const apply = () => {
      const inner = host.shadowRoot?.querySelector<
        HTMLInputElement | HTMLTextAreaElement
      >("input, textarea");
      if (!inner) return;
      inner.setAttribute("autocorrect", "off");
      inner.setAttribute("autocapitalize", "off");
      inner.setAttribute("spellcheck", "false");
      inner.spellcheck = false;
    };

    apply();
    const updateComplete = (
      host as unknown as { updateComplete?: Promise<unknown> }
    ).updateComplete;
    if (updateComplete && typeof updateComplete.then === "function") {
      void updateComplete.then(apply);
    }
  });
}
