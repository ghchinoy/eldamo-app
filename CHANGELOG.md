# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/)
and [Common Changelog](https://common-changelog.org/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [0.2.2] - 2026-12-24

_Universal macOS binary (`x86_64` + `arm64`), hardened Developer ID inside-out code signing with secure timestamps and explicit entitlements, refreshed macOS bundle metadata, and local Gatekeeper notarization workflow._

### Added

- **Hardened Runtime entitlements:** add `build/darwin/app.entitlements` (`com.apple.security.network.client`, Hardened Runtime without App Sandbox) `[eldamo-app-u6k.1]`.
- **CI macOS verification gates:** add fail-fast `plutil -lint`, PlistBuddy placeholder checks, `lipo -info` (`x86_64` + `arm64`), `otool -L` dynamic library portability, `codesign --verify --deep --strict`, `xcrun stapler validate`, and `spctl --assess` gates to `.github/workflows/release.yml` `[eldamo-app-u6k.1]`, `[eldamo-app-u6k.3]`.
- **Local macOS release & quarantine verification script:** add `scripts/build_and_notarize_macos.sh` wired to `make release-macos` and `make build-app-universal`, supporting both fast ad-hoc verification (`MACOS_SIGN_ID=-`) and full local Developer ID signing, Apple notarization, DMG packaging, and `com.apple.quarantine` Gatekeeper testing `[eldamo-app-u6k.5]`.

### Changed

- **macOS Universal binary:** switch CI macOS builds to `wails build -platform darwin/universal` so `Eldamo-macOS.dmg` ships native Apple Silicon (`arm64`) and Intel (`x86_64`) slices `[eldamo-app-u6k.3]`.
- **Inside-out Developer ID signing:** strip extended attributes (`xattr -cr`), remove `codesign --deep` during signing in favor of explicit inside-out signing, add `--timestamp` to both `.app` and `.dmg` signatures, and guarantee `AuthKey.p8` cleanup via `EXIT` traps `[eldamo-app-u6k.1]`.
- **macOS bundle metadata:** populate `companyName`, `productName`, `copyright`, and `comments` in `wails.json`, add `LSApplicationCategoryType` (`public.app-category.reference`) and `CFBundleDisplayName` to `build/darwin/Info.plist`, and raise `LSMinimumSystemVersion` from `10.13.0` to `12.0` `[eldamo-app-u6k.4]`.

## [0.2.1] - 2026-12-24

_Streaming multi-turn Lexicon Assistant powered by `google.golang.org/genai`, read-only local SQLite lexicon tools, safe Markdown rendering, and Wails v3 / `candir` MCP architecture contracts._

### Added

- **Google GenAI SDK & lazy `internal/assistant` provider:** adopt `google.golang.org/genai` (`v1.85.0`) behind an extensible `Provider` interface with lazy client initialization (zero startup goroutines or network sockets when offline) `[eldamo-app-6kt.1]`.
- **Streaming multi-turn Lexicon Assistant:** add `StartAssistantTurn`, `CancelAssistantTurn`, and `ResetAssistantSession` Wails RPCs with live `"assistant_stream"` token deltas, bounded multi-turn session history, **Stop** button during generation, and **New Chat** session reset `[eldamo-app-6kt.2]`.
- **Read-only local SQLite lexicon tools:** expose `local__search_fts`, `local__search_vector`, `local__get_entry`, `local__get_concordance`, and `local__get_attestations_by_source` to the assistant tool loop (5-round cap, 16 KiB output ceiling, automatic `page_id` citation deduplication, and live tool-activity pills in chat) `[eldamo-app-6kt.3]`.
- **Safe Markdown rendering in chat:** add a zero-dependency Markdown-to-Lit renderer (`frontend/src/utils/markdown.ts`, strict-CSP & XSS safe) formatting headings, bold/italic, inline code, fenced blocks, and lists cleanly in `<eldamo-chat-bar>`.
- **Architecture & contract docs:** publish `docs/SPIKE_WAILS_V3.md` (Wails `v3.2.0` GA evaluation for `v0.4.0`) and `docs/CANDIR_MCP_CONTRACT.md` (verified opt-in Streamable HTTP contract for `candir`) `[eldamo-app-44b]`, `[eldamo-app-6kt.4]`.

### Changed

- Align `github.com/wailsapp/wails/v2` in `go.mod` from `v2.17.1` to `v2.17.4` to match the CI release CLI.

### Fixed

- Preserve Gemini `thoughtSignature` across multi-round tool calls, hide internal `thought: true` reasoning text from streamed replies, and strip empty `{text: ""}` stream finish parts before replaying model turns.
- Clean up offline fallback entry formatting to omit blank glosses and empty notes lines.

## [0.2.0] - 2026-12-24

_Lustrous Lit design system migration (-8.3 MB embedded binary footprint), `gemini-helium` default model, local structured audit logging with Activity & Error Log drawer, grouped Right Rail attestations, and corrected semantic vector search scoring._

### Added

- **Lustrous Lit Design System:** migrate all 13 active UI components to `@ghchinoy/lustrous-lit` (`^0.5.0`) with Eldamo parchment light and obsidian dark semantic tokens, WCAG 2.1 AA form-associated controls, top-layer dialogs/side-panels, selective 34-icon registry, and `LustrousShortcutController` bindings (`⌘B` sidebar, `⌘,` settings, `⌘⇧L` activity log) `[eldamo-app-4cs]`.
- **Local structured audit & debug logging:** add `internal/logging` (`log/slog`) with size-rotating JSONL log files in `<configDir>/logs/eldamo.log`, `ELDAMO_LOG_LEVEL` verbosity control, Wails logger bridge, automatic API key/bearer secret redaction, and `ExportDiagnostics()` `[eldamo-app-80z]`.
- **Activity & Error Log drawer:** add a 50-event backend ring buffer (`GetNotificationHistory`), native OS menu entry (`Eldamo → Activity & Error Log`, `⌘⇧L`), header bell badge button, and `<eldamo-notification-drawer>` with one-click **Copy Diagnostics** `[eldamo-app-j3v.8]`.
- **Curated Right Rail attestations:** group and prioritize `word_refs` by primary source work (`LotR`, `S`, `UT`, `Let`, `PE17`–`PE22`, `WJ`, etc.) with collapsible overflow and clickable Concordance deep-link pills `[eldamo-app-j3v.4]`.
- **Badge hover tooltips & Welcome Guide access:** add `<lustrous-tooltip>` explanations for all 48 Eldamo language codes, parts of speech, reliability/editorial marks (`!`, `*`, `†`, `^`, `#`, `‽`, `-`, `|`), and semantic `% match` badges, plus a **Welcome Guide** button in the About dialog.
- **Architecture spikes & refreshed docs:** publish `docs/SPIKE_LUSTROUS_LIT.md`, `docs/SPIKE_GEMINI_MODELS.md`, and `docs/SPIKE_AI_SDK_MCP.md` (`google.golang.org/genai` + official MCP Go SDK recommendation for `v0.3.0`), update `README.md` and `docs/`, and capture a fresh 2560×1640 Lustrous `.webp` screenshot `[eldamo-app-5lr]`, `[eldamo-app-08l]`, `[eldamo-app-8cz]`, `[eldamo-app-xr1]`.

### Changed

- **Default Gemini model (`gemini-helium`):** promote `gemini-helium` to `DefaultGeminiModel` across Go backend and Settings presets, raise `AskAssistant` HTTP timeout from `20s` to `45s`, add a rune-safe 3,500-char notes truncation cap, and add an explicit unattested-word guardrail to the assistant prompt `[eldamo-app-ehc]`.
- **UI clarity & offline-first polish:** simplify status footer copy (`Eldamo DB Active: N words` and `AI Ready`), flatten Lexicon Assistant nested scroll and remove its duplicate API Key button, tighten Entry Details side-panel width (`clamp(320px, 30vw, 390px)`), and refocus the About modal on offline-first / AI-optional value `[eldamo-app-trs]`, `[eldamo-app-xhx]`.
- **ESM & Vite 8 code-splitting:** switch `frontend/package.json` to `"type": "module"` and configure Rolldown chunk groups to eliminate CJS/ESM and `>500 kB` chunk warnings `[eldamo-app-tj7]`.

### Removed

- **Shoelace & dead code (-8.3 MB embedded assets):** uninstall `@shoelace-style/shoelace`, delete `frontend/public/shoelace/` (8.4 MB of vendored SVGs), and remove unused `entry-detail-modal.ts`, `settings-modal.ts`, and duplicate root `wailsjs/` `[eldamo-app-36a]`, `[eldamo-app-4cs.5]`.

### Fixed

- **AI Semantic Search scoring & UX:** fix `db.SearchVector()` to convert `sqlite-vec` L2 Euclidean distance to true cosine similarity (`1 - d²/2` instead of `1 - d`), L2-normalize 768-dim query embeddings, calibrate default threshold to `45%` with an actionable *"Show All Matches"* empty state, add 350ms input debounce + language filtering + instant threshold refiltering, and add unit tests for `SearchVector`, `SearchFTS`, and `NormalizeL2` `[eldamo-app-xkj]`.
- **Leading whitespace in `pre-wrap` text:** eliminate template-indentation padding rendered before Gloss / Translation in `<eldamo-right-rail>` and user chat bubbles in `<eldamo-chat-bar>` `[eldamo-app-drt]`.

## [0.1.5] - 2026-12-24

_Security hardening release upgrading Go/Node/Wails toolchains, separating Offline/Non-AI and Optional AI workflows, and syncing the Eldamo dataset to v0.8.14._

### Security

- **Go stdlib & toolchain floor:** upgrade `go.mod` and CI release workflow to Go `1.27.5`, resolving 4 reachable symbol CVEs (`GO-2026-7038`, `GO-2026-7049`, `GO-2026-7051`, `GO-2026-7052`) and 2 package CVEs (`GO-2026-7037`, `GO-2026-7039`).
- **Node.js runtime & frontend dependencies:** upgrade CI release workflow from EOL Node `20` to `22.23.4`, declare `engines.node >=22.23.4`, and upgrade `vite` (`8.4.6`), `esbuild` (`0.28.2`), and `typescript` (`7.1.2`) to resolve all npm advisories including `GHSA-p4f5-76q4-ffq7`.
- **API key transport hygiene:** move Gemini API key authentication from URL query strings (`?key=`) to the `x-goog-api-key` HTTP header across desktop IPC, builder, and eval tools so secrets never leak in network error strings or chat fallbacks.
- **Download & model input validation:** enforce `https://` scheme and host checks plus a 2 GiB zip-extraction cap on custom database downloads, and strictly validate Gemini model identifiers against URL path/query injection.
- **Toast XSS prevention:** replace `innerHTML` string interpolation in `showToast` with safe DOM text-node construction.

### Added

- **Offline / Non-AI vs. Optional AI separation:** expose a persistent **Strict Offline / Non-AI Mode** toggle and a dedicated **AI & API Key** settings tab (with live key status badge, Save, and Clear API Key actions), and group Sidebar navigation into **Offline Lexicon** vs. **Optional AI** `[eldamo-app-ald]`.
- **Dual prebuilt database editions:** support both the compact **Offline / Non-AI FTS5** database (`eldamo-db-fts.zip`, ~15 MB) and the **Full AI-Ready Vector** database (`eldamo-db.zip`, ~114 MB) in Settings, Welcome modal, and `make fetch-db DB_VARIANT=fts|vectors` `[eldamo-app-ald]`.
- **Portable DB-seeded incremental builder:** `cmd/builder` now seeds incremental `gemini-embedding-2` vector reuse directly from an existing `eldamo.db`, adds `-dry-run` diffing, `-min-coverage` gating (default `99.5%`), `-exit-code` on `-check-update`, and unified `make sync-db` `[eldamo-app-ald]`.
- **Decoupled dataset distribution & upstream monitor:** carry forward `eldamo-db.zip` and `eldamo-db-fts.zip` from `dataset-latest` onto app releases in `release.yml`, and add a keyless weekly `check-upstream-dataset.yml` workflow to detect `pfstrack/eldamo` updates `[eldamo-app-ald]`.

### Changed

- Upgrade Wails v2 runtime and CI CLI from `v2.13.0` to `v2.17.4`, `mattn/go-sqlite3` to `v1.14.55`, and `golang.org/x/*` dependencies.
- Align `cmd/builder` Vertex AI embedding builds onto `gemini-embedding-2` so Gemini API and Vertex AI produce compatible 768-dim vector spaces.
- Upgrade Lit components for WCAG 2.2 keyboard/screen-reader accessibility: semantic `<button>` controls with `:focus-visible` outlines, Shoelace native `label`/`aria-label` attributes, and `role="log" aria-live="polite"` on the Lexicon Assistant transcript.

### Fixed

- Eliminate concurrent `App.db` data races during database downloads/rebuilds using `sync.RWMutex` and an atomic `dbOpInFlight` guard, and check all SQL `Begin`/`Prepare`/`Exec`/`Commit` errors.
- Guard frontend search, browse, domain, concordance, and entry-detail loaders with monotonic sequence counters to prevent stale async responses from overwriting newer UI state.
- Fix `.selectedLanguage` prop binding on `<eldamo-search-bar>`, `page_size` IPC argument casing in `browse_words`, CSS `flex-shrink: 0` typo in Settings, and status footer displaying `(none 768-dim)` for FTS-only databases.
- Refresh upstream `eldamo-data.xml` atomically during in-app local DB rebuilds (falling back cleanly to cached XML when offline).
- Isolate Go unit tests from the host user's OS config directory via `ELDAMO_CONFIG_DIR` and resolve all 116 `golangci-lint` findings.

## [0.1.4] - 2026-07-26

### Added

- Dataset version, SHA256, and build timestamp metadata display in Settings and About modal, plus `make check-dataset-update`.
- Atomic version bumper CLI (`cmd/bumpversion` / `make bump-version`) and `make package-db-release` maintainer workflow.

### Fixed

- Parse upstream Eldamo dataset version from `<word-data version="...">` root tag in `cmd/builder`.

## [0.1.3] - 2026-07-26

### Added

- Windows desktop release pipeline in CI using MinGW-w64 CGO, SQLite amalgamation headers, and NSIS (`Eldamo-Windows-installer.exe`) with installation and SmartScreen documentation.

## [0.1.2] - 2026-07-25

### Added

- Configurable Gemini model selector in Settings (defaulting to `gemini-3.5-flash-lite`) with automatic lexicon search fallback on API errors.

### Changed

- Standardize user-facing assistant copy on "Lexicon Grounded AI".

### Fixed

- Resolve writable database path (`~/Library/Application Support/eldamo-app/eldamo.db`) for packaged macOS bundles, dark mode contrast on cards/alerts, and sidebar scroll flex layout.

## [0.1.1] - 2026-07-25

### Added

- macOS Developer ID code signing, Apple notarization (`notarytool`), ticket stapling directly onto the `.app` bundle, and DMG installer packaging (`Eldamo-macOS.dmg`).

## [0.1.0] - 2026-07-25

_Initial release._

### Added

- Cross-platform Wails v2 + Lit Web Components desktop app for the Eldamo Tolkien lexicon (35,900+ entries, 48 language varieties).
- Offline FTS5 BM25 search, A–Z alphabetical browsing, semantic domain taxonomy, source concordance, persistent side-by-side etymology right rail, and optional 768-dim Gemini vector search & Lexicon Assistant.
- Live Glaemscribe Tengwar script transliteration with bundled Annatar, Eldamar, and Parmaite web fonts.

[Unreleased]: https://github.com/ghchinoy/eldamo-app/compare/v0.2.2...HEAD
[0.2.2]: https://github.com/ghchinoy/eldamo-app/compare/v0.2.1...v0.2.2
[0.2.1]: https://github.com/ghchinoy/eldamo-app/compare/v0.2.0...v0.2.1
[0.2.0]: https://github.com/ghchinoy/eldamo-app/compare/v0.1.5...v0.2.0
[0.1.5]: https://github.com/ghchinoy/eldamo-app/compare/v0.1.4...v0.1.5
[0.1.4]: https://github.com/ghchinoy/eldamo-app/compare/v0.1.3...v0.1.4
[0.1.3]: https://github.com/ghchinoy/eldamo-app/compare/v0.1.2...v0.1.3
[0.1.2]: https://github.com/ghchinoy/eldamo-app/compare/v0.1.1...v0.1.2
[0.1.1]: https://github.com/ghchinoy/eldamo-app/compare/v0.1.0...v0.1.1
[0.1.0]: https://github.com/ghchinoy/eldamo-app/releases/tag/v0.1.0
