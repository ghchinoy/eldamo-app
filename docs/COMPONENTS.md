# Eldamo App — Component Architecture Reference

This document details the **Lustrous Lit (`@ghchinoy/lustrous-lit`)** Web Component hierarchy, reactive properties, custom events, and Wails v2 IPC wiring in Eldamo App.

---

## Visual Component Architecture

![Component Hierarchy Diagram](component_hierarchy.webp)

*(Graphviz source available in [`docs/component_hierarchy.dot`](component_hierarchy.dot))*

---

## Shared Services & Design System

- **Design System**: [`@ghchinoy/lustrous-lit`](https://github.com/ghchinoy/lustrous-lit) (`^0.5.0`) with selective subpath imports and 34 tree-shaken core icons registered in `frontend/src/lustrous-icons.ts`.
- **Theming**: `frontend/src/styles/theme.css` + `frontend/src/services/theme.ts` map Eldamo parchment light & deep obsidian dark brand palettes onto `--lustrous-*` semantic tokens (`system` / `light` / `dark`).
- **Tengwar Shadow DOM**: `frontend/src/styles/tengwar-styles.ts` exports `tengwarStyles` (Annatar, Eldamar, Parmaite `@font-face` rules) imported into every component that renders Glaemunicode PUA glyphs (`result-card`, `right-rail`, `transliterator-bar`).
- **Wails IPC Bridge**: `frontend/src/api.ts` wraps `window.go.app.App.*` RPC calls and `window.runtime.EventsOn(...)` subscriptions (`db_progress`, `app_notification`, `app_activity`, `menu_open_about`, `menu_open_config`, `menu_open_notifications`), with web-dev mock fallbacks when running `vite` standalone.

---

## Lit Web Components Reference

### 1. `<eldamo-app>` (`frontend/src/components/eldamo-app.ts`)
- **Role**: Root flex app-shell container and top-level state coordinator. Manages Wails RPC calls, async sequence guards, `LustrousShortcutController` bindings (`Mod+B` sidebar, `Mod+,` settings, `Mod+Shift+L` activity log), toast snackbars (`showSnack`), and mutual exclusion between the Entry Details rail and Activity Log drawer.
- **View Modes**: `"search" | "browse" | "domain" | "concordance" | "transliterator" | "chat" | "settings"`.

### 2. `<eldamo-sidebar>` (`frontend/src/components/sidebar.ts`)
- **Role**: Collapsible navigation shell using `<lustrous-sidebar>`, `<lustrous-sidebar-header>`, `<lustrous-sidebar-nav>`, `<lustrous-sidebar-section>`, and `<lustrous-sidebar-item>` (`Offline Lexicon`, conditional `Optional AI`, `Pinned Entries`, `Recent Entries`, and `About`/`Settings` footer actions).
- **Events Emitted**: `mode-change`, `toggle-sidebar`, `select-entry`, `open-settings`, `open-about`.

### 3. `<eldamo-header>` (`frontend/src/components/header.ts`)
- **Role**: Top view bar showing the active surface title, sidebar expand toggle (when collapsed), and a trailing `<lustrous-icon-button icon="bell">` badge button opening the Activity & Error Log drawer.
- **Events Emitted**: `toggle-sidebar`, `open-notifications`.

### 4. `<eldamo-search-bar>` (`frontend/src/components/search-bar.ts`)
- **Role**: Search controls built with `<lustrous-search-bar>`, `<lustrous-select>` (language filter & minimum similarity threshold), and `<lustrous-segmented-control>` (Exact FTS vs. optional Semantic Vector mode with offline/API-key prompts).
- **Events Emitted**: `search-change`, `open-ai-settings`, `open-db-settings`.

### 5. `<eldamo-browse-bar>` (`frontend/src/components/browse-bar.ts`)
- **Role**: Paginated A–Z letter selector strip and language filter for offline alphabetical browsing.
- **Events Emitted**: `browse-change`.

### 6. `<eldamo-domain-bar>` (`frontend/src/components/domain-bar.ts`)
- **Role**: Semantic domain group and sub-category pickers (`<lustrous-select>`) for browsing Tolkien's conceptual taxonomy.
- **Events Emitted**: `domain-change`.

### 7. `<eldamo-concordance-bar>` (`frontend/src/components/concordance-bar.ts`)
- **Role**: Switches between **Root Stem Concordance** (`<lustrous-text-input>`) and **Bibliographic Source Citations** (`<lustrous-select>`). Supports programmatic deep-linking (`mode`, `selectedSource`) from `<eldamo-right-rail>` attestation chips.
- **Events Emitted**: `concordance-change`.

### 8. `<eldamo-transliterator-bar>` (`frontend/src/components/transliterator-bar.ts`)
- **Role**: Free-text Glaemscribe Tengwar transliterator with `<lustrous-text-area auto-grow>`, mode/font `<lustrous-select>` controls, preset Elvish phrases, and one-click clipboard copy.

### 9. `<eldamo-result-card>` (`frontend/src/components/result-card.ts`)
- **Role**: Interactive dictionary entry card (`<lustrous-pressable>`) rendering headword `v`, live Glaemscribe Tengwar glyphs, reliability mark, language/part-of-speech `<lustrous-badge>` chips, gloss, and notes preview.
- **Events Emitted**: `select-entry`.

### 10. `<eldamo-right-rail>` (`frontend/src/components/right-rail.ts`)
- **Role**: Docked Entry Details inspector (`<lustrous-side-panel presentation="split" side="inline-end" margin="none">`, width `clamp(320px, 30vw, 390px)`). Displays headword, live Tengwar, gloss, notes, clickable derivations, cognates, child words, and **source-grouped attestations** (`LotR`, `PE17`, `WJ`, `Let`, etc.) with Concordance deep-link chips and collapsible overflow.
- **Events Emitted**: `select-entry`, `open-concordance-source`, `close-rail`.

### 11. `<eldamo-notification-drawer>` (`frontend/src/components/notification-drawer.ts`)
- **Role**: Docked **Activity & Error Log** side panel (`<lustrous-side-panel>`) backed by the Go 50-event ring buffer (`GetNotificationHistory`). Shows timestamped database, AI, and system audit events, exposes **Clear**, and provides **Copy Diagnostics** (`ExportDiagnostics`) with automatic secret redaction.
- **Events Emitted**: `close-drawer`, `history-cleared`.

### 12. `<eldamo-chat-bar>` (`frontend/src/components/chat-bar.ts`)
- **Role**: Full-height Lexicon Assistant workspace using a single internal `<lustrous-scrollable-box>` message log, `<lustrous-text-area auto-grow>` composer, clickable citation chips, and offline fallback when no Gemini API key is configured.
- **Events Emitted**: `select-entry`.

### 13. `<eldamo-settings-view>` (`frontend/src/components/settings-view.ts`)
- **Role**: Full-page Settings view (`<lustrous-tabs>`) across **Appearance** (System/Light/Dark), **Database** (Offline FTS ~15 MB vs. Full AI Vector ~114 MB download + local XML rebuild), and **AI & API Key** (explicit AI master toggle, Gemini API key storage, and model selector defaulting to `gemini-helium`).
- **Events Emitted**: `ai-config-changed`.

### 14. `<eldamo-status-footer>`, `<eldamo-about-modal>`, `<eldamo-welcome-modal>`
- **`status-footer.ts`**: Slim footer displaying `Eldamo DB Active: N words`, the interactive AI mode pill (`Offline / Non-AI`, `Offline · AI Opt-In`, or `AI Ready`), live DB progress bar, and version string.
- **`about-modal.ts`**: `<lustrous-dialog modal>` highlighting Eldamo's offline-first, AI-optional mission, dataset version credit, and Glaemscribe attribution.
- **`welcome-modal.ts`**: First-launch `<lustrous-dialog modal>` guiding new users to download the Offline or Full database and optionally configure AI.
