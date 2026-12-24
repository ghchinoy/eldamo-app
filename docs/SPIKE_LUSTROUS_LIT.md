# Spike Memo: Migrating Eldamo Desktop to Lustrous (`@ghchinoy/lustrous-lit`)

- **Task:** `eldamo-app-5lr`
- **Date:** 2026-12-24
- **Candidate:** `@ghchinoy/lustrous-lit@0.5.0` (`~/projects/lustrous-lit`, Apache-2.0, Lit 3 peer dep `^3.0.0`, `engines.node >=22.23.4`)
- **Current Stack:** `@shoelace-style/shoelace@2.20.1` + custom CSS Grid shell + vendored `frontend/public/shoelace/` assets

---

## Recommendation: **STRONG GO**

Migrating Eldamo Desktop from Shoelace to `@ghchinoy/lustrous-lit@0.5.0` is a **100% component-covered, net-simplification upgrade** that:
1. **Eliminates `8.4 MB` of vendored static Shoelace SVG icons** (`frontend/public/shoelace/`) currently embedded into every macOS, Windows, and Linux desktop binary via `//go:embed all:frontend/dist`.
2. **Cuts the JS bundle dramatically** (from `620 kB` barrel import to ~`120–180 kB` via tree-shakable subpath imports and selective icon registration), eliminating the Vite `>500 kB` chunk warning without complex manual chunking.
3. **Replaces ~500+ lines of hand-rolled shell CSS/JS** (sidebar, right rail inspector, settings tabs, keyboard shortcut listener, theme service, toast DOM helper) with WCAG 2.1 AA, CSP-safe primitives (`<lustrous-sidebar>`, `<lustrous-side-panel>`, `<lustrous-tabs>`, `showSnack()`, `LustrousShortcutController`, `setLustrousTheme`).
4. **Resolves layout & cleanup tasks together:** pairs directly with `eldamo-app-xhx` (single-scroll full-height workspace shell), `eldamo-app-trs` (simplified footer), `eldamo-app-36a` (delete unused legacy modals), and `eldamo-app-tj7` (ESM + bundle size).

---

## 1. Component Mapping Matrix (19 Shoelace Tags → Lustrous)

| Current Shoelace Tag (Count) | Lustrous Replacement | Parity / Notes |
| :--- | :--- | :--- |
| `<sl-icon>` (36) | `<lustrous-icon>` + `registerLustrousIcons(...)` | **Upgrade:** 303 bundled zero-CDN SVGs; register only the ~20 icons used (removes 8.4 MB static folder). |
| `<sl-button>` (35) | `<lustrous-button>` | **1:1:** `variant="accent \| tonal \| outline \| on-surface"`, `size="s \| m"`, `icon`. |
| `<sl-select>` (9) + `<sl-option>` (16) | `<lustrous-select>` + native `<option>` or `.options` | **1:1:** Top-layer `[popover]` listbox; uses explicit `<option value="">All Languages</option>` (no `clearable` needed). |
| `<sl-badge>` (15) + `<sl-tag>` (1) | `<lustrous-badge>` | **1:1:** Supports semantic (`accent`, `positive`, `warning`, `error`) and categorical tones (`amber`, `cobalt`, etc.). |
| `<sl-radio-group>` (3) + `<sl-radio>` (6) | `<lustrous-radio-group>` + `<lustrous-radio>` | **Upgrade:** Supports `supporting-text` on each option (ideal for Offline FTS vs. Full Vector DB picker). |
| `<sl-input>` (6) | `<lustrous-text-input>` & `<lustrous-search-bar>` | **Minor adaptation:** Password visibility toggle uses `slot="trailing"` + `<lustrous-icon-button>` (5 lines of code). |
| `<sl-textarea>` (2) | `<lustrous-text-area>` | **Upgrade:** Built-in `auto-grow` for Lexicon Assistant composer & Tengwar input. |
| `<sl-spinner>` (5) | `<lustrous-spinner>` | **1:1:** Accessible `label` prop. |
| `<sl-icon-button>` (5) | `<lustrous-icon-button>` | **1:1:** Enforces `aria-label`; supports `badge` dot for future Notification History (`eldamo-app-j3v.8`). |
| `<sl-dialog>` (4 → 2 active) | `<lustrous-dialog modal>` | **Upgrade:** Native `<dialog>.showModal()` top layer (only Welcome & About dialogs remain after `eldamo-app-36a`). |
| `<sl-progress-bar>` (3) | `<lustrous-progress-bar>` | **1:1:** Determinate `0–100` with `label`. |
| `<sl-button-group>` (2) | `<lustrous-segmented-control>` | **Upgrade:** Sliding pill segmented control for `Offline Keyword (FTS)` vs. `AI Semantic Search` and Concordance `Root` vs. `Source`. |
| `<sl-switch>` (1) | `<lustrous-switch>` | **1:1:** Supports `supporting-text` for Offline/AI toggle. |
| `<sl-checkbox>` (1) | `<lustrous-checkbox>` | **1:1:** Welcome modal opt-out checkbox. |
| `<sl-card>` (1) | `<lustrous-pressable>` | **Upgrade:** Replaces manual `<button><sl-card>` wrapper in `result-card.ts` with a native accessible pressable card. |
| `<sl-alert>` (1 + `showToast`) | `<lustrous-banner>` + `showSnack()` | **Upgrade:** Replaces `db-alert` and custom DOM `showToast()` completely. |
| *Custom sidebar, rail, tabs, shortcuts* | `<lustrous-sidebar>`, `<lustrous-side-panel>`, `<lustrous-tabs>`, `LustrousShortcutController` | **Major simplification:** Eliminates ~500 lines of custom layout/event code and solves double-scroll (`eldamo-app-xhx`). |

---

## 2. Bundle & Binary Size Impact

| Asset | Current (Shoelace 2.20.1) | Projected (`@ghchinoy/lustrous-lit@0.5.0`) | Delta |
| :--- | ---: | ---: | ---: |
| `frontend/public/shoelace/` (embedded in Go binary!) | **8.4 MB** | **0 B** (removed) | **-8.4 MB** |
| `frontend/dist/assets/*.js` (minified) | **620.3 kB** (139.5 kB gzip) | **~140–180 kB** (~40–55 kB gzip) | **~-72% JS** |
| `frontend/node_modules` design system footprint | **27 MB** | **~2–3 MB** | **~-90%** |

---

## 3. Wails v2 WebView, CSP & Tengwar Compatibility

- **WebView Engines:** macOS `WKWebView` (macOS 14+), Windows `WebView2` (Chromium), and Linux `WebKit2GTK 4.1` all support Lit 3, `ElementInternals`, native `<dialog>`, Popover API, and CSS `@layer lustrous` (Baseline 2024).
- **Tengwar Web Fonts & Shadow DOM:** `LustrousElement` extends Lit 3 `LitElement` with standard Shadow DOM. Existing `tengwarStyles` (`frontend/src/styles/tengwar-styles.ts`) + `/fonts/tengwar-*.woff` continue to compose via `static styles = [tengwarStyles, css\`...\`]` with zero conflicts against `@ghchinoy/lustrous-lit/fonts.css`.
- **Theming & Brand Palette:** Eldamo's Material 3 Neutral Blue + warm Elvish Gold (`#F3D082` dark / `#234178` light) overrides `--lustrous-*` tokens cleanly in an unlayered `theme.css` (winning automatically over `@layer lustrous` without `!important`).
- **CSP Hygiene:** Removes Shoelace runtime SVG `fetch("/shoelace/...")` calls and inline `style="..."` attributes across templates, preparing Eldamo for strict `style-src 'self'`.

---

## 4. Suggested Migration Plan (Phased, Low-Risk)

1. **Prep (`eldamo-app-36a` + `eldamo-app-tj7`):** Delete unused `entry-detail-modal.ts` and `settings-modal.ts`, switch `frontend/package.json` to `"type": "module"`, install `@ghchinoy/lustrous-lit`, and map Eldamo gold/blue overrides onto `--lustrous-*` tokens.
2. **App Shell & Chrome (`eldamo-app.ts`, `sidebar.ts`, `header.ts`, `right-rail.ts`, `status-footer.ts`):** Adopt `<lustrous-sidebar>`, `<lustrous-side-panel>`, `LustrousShortcutController`, `setLustrousTheme`, and `showSnack()` (incorporating `eldamo-app-trs` simplified footer copy).
3. **Feature Views & Dialogs (`search-bar.ts`, `browse-bar.ts`, `domain-bar.ts`, `concordance-bar.ts`, `transliterator-bar.ts`, `chat-bar.ts`, `settings-view.ts`, `result-card.ts`, `welcome-modal.ts`, `about-modal.ts`):** Migrate form controls, segmented controls, pressable cards, tabs, and dialogs; remove `@shoelace-style/shoelace` and delete `frontend/public/shoelace/`.
4. **Verify:** Run `make check`, `lustrous-reviewer` audit, and live `make dev` visual QA in Light & Dark modes.
