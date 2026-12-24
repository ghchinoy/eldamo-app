# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/)
and [Common Changelog](https://common-changelog.org/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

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

[Unreleased]: https://github.com/ghchinoy/eldamo-app/compare/v0.1.5...HEAD
[0.1.5]: https://github.com/ghchinoy/eldamo-app/compare/v0.1.4...v0.1.5
[0.1.4]: https://github.com/ghchinoy/eldamo-app/compare/v0.1.3...v0.1.4
[0.1.3]: https://github.com/ghchinoy/eldamo-app/compare/v0.1.2...v0.1.3
[0.1.2]: https://github.com/ghchinoy/eldamo-app/compare/v0.1.1...v0.1.2
[0.1.1]: https://github.com/ghchinoy/eldamo-app/compare/v0.1.0...v0.1.1
[0.1.0]: https://github.com/ghchinoy/eldamo-app/releases/tag/v0.1.0
