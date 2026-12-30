# Mithlond Reader for Eldamo — Developer & Contributor Guide

Welcome to the developer documentation for **Mithlond Reader for Eldamo** (`eldamo-app`), an independent offline-first cross-platform desktop lexicon viewer and optional semantic search engine for J.R.R. Tolkien's constructed languages.

---

## Table of Contents

1. [Architecture & Data Pipeline](#1-architecture--data-pipeline)
2. [Component Architecture & Event Flow](#2-component-architecture--event-flow)
3. [Local Structured Logging & Diagnostics](#3-local-structured-logging--diagnostics)
4. [Development Setup](#4-development-setup)
5. [Database Pipeline & Makefile Commands](#5-database-pipeline--makefile-commands)
6. [Release & Packaging Process](#6-release--packaging-process)
7. [Issue Tracking & Contribution Workflow](#7-issue-tracking--contribution-workflow)

---

## 1. Architecture & Data Pipeline

```
                   ┌──────────────────────────────────────────────┐
                   │ eldamo-data.xml (35,944 words, ~30 MB)       │
                   └──────────────────────┬───────────────────────┘
                                          │
                        go run ./cmd/builder (-vectors)
                                          │
                                          ▼
                   ┌──────────────────────────────────────────────┐
                   │ dist/eldamo.db (SQLite + FTS5 + sqlite-vec)  │
                   └──────────────────────┬───────────────────────┘
                                          │
                   ┌──────────────────────┴───────────────────────┐
                   │             Wails v2 (Go) Backend            │
                   │  modernc.org/sqlite (/vec) + slog logs       │
                   └──────────────────────┬───────────────────────┘
                                          │ IPC (Go struct bindings)
                   ┌──────────────────────┴───────────────────────┐
                   │       Vite 8 + Lit 3 + Lustrous Lit UI       │
                   │   @ghchinoy/lustrous-lit + Glaemscribe PUA   │
                   └──────────────────────────────────────────────┘
```

The database co-locates structured dictionary records, an FTS5 full-text index, and optional `sqlite-vec` `vec0` virtual tables inside a single portable SQLite file (`eldamo.db`).

The desktop backend uses **Wails v2** (`v2.17.4`) to bind Go methods in `internal/app` to TypeScript callers in `frontend/src/api.ts`, and embeds `frontend/dist` (~3.3 MB total) directly into the binary via `//go:embed`.

---

## 2. Component Architecture & Event Flow

Mithlond Reader for Eldamo uses **Lit 3** Web Components styled with **`@ghchinoy/lustrous-lit`** arranged in a flex app shell (`<lustrous-sidebar>` | scrollable main workspace | docked `<lustrous-side-panel>` rail).

![Component Hierarchy Diagram](component_hierarchy.webp)

*(Graphviz source available in [`docs/component_hierarchy.dot`](component_hierarchy.dot) — see [`docs/COMPONENTS.md`](COMPONENTS.md) for the full component reference)*

### Key Lit Components (`frontend/src/components/`):
- **`<eldamo-app>`**: Root shell, view mode router, shortcut controllers (`Mod+B`, `Mod+,`, `Mod+Shift+L`), snackbars, and right-panel coordination (`eldamo-app.ts`).
- **`<eldamo-sidebar>`**: Collapsible `<lustrous-sidebar>` navigation (`Offline Lexicon`, conditional `Optional AI`, pinned/recent history, About/Settings) (`sidebar.ts`).
- **`<eldamo-header>`**: View title bar, sidebar expand toggle, and Activity & Error Log bell badge button (`header.ts`).
- **`<eldamo-search-bar>`**: FTS vs. optional Vector search toggle, query input, similarity threshold, and language filter (`search-bar.ts`).
- **`<eldamo-browse-bar>` / `<eldamo-domain-bar>` / `<eldamo-concordance-bar>`**: Offline A–Z, semantic domain, and root/source concordance surfaces.
- **`<eldamo-transliterator-bar>`**: Offline Glaemscribe Tengwar transliterator (`transliterator-bar.ts`).
- **`<eldamo-chat-bar>`**: Lexicon Grounded AI chat (`gemini-helium` default, offline lexicon fallback) (`chat-bar.ts`).
- **`<eldamo-settings-view>`**: Appearance, Database (Offline ~15 MB vs. Full ~114 MB / local XML build), and AI & API Key configuration (`settings-view.ts`).
- **`<eldamo-right-rail>`**: Docked Entry Details inspector with live Tengwar, derivations, cognates, children, and source-grouped attestations deep-linking into Concordance (`right-rail.ts`).
- **`<eldamo-notification-drawer>`**: Docked Activity & Error Log drawer backed by the Go 50-event ring buffer + `ExportDiagnostics()` (`notification-drawer.ts`).
- **`<eldamo-result-card>` / `<eldamo-status-footer>` / `<eldamo-about-modal>` / `<eldamo-welcome-modal>`**: Result cards, slim status footer, and top-layer modals.

---

## 3. Local Structured Logging & Diagnostics

Local observability lives in `internal/logging` (`log/slog`, zero external dependencies):

- **Rotating JSONL File Sink**: Writes structured JSON logs to `<configDir>/logs/eldamo.log` (`0600` permissions, rotates at `2 MiB` keeping 2 backups) alongside text output to `stderr`.
  - macOS: `~/Library/Application Support/eldamo-app/logs/eldamo.log`
  - Linux: `~/.config/eldamo-app/logs/eldamo.log`
  - Override config root with `ELDAMO_CONFIG_DIR=/path/to/dir`.
- **Verbosity Control**: Set `ELDAMO_LOG_LEVEL=debug|info|warn|error` (defaults to `info`).
- **Wails Logger Bridge**: `main.go` wires `application.WailsLogger()` into `options.App.Logger` so Wails runtime lifecycle messages flow into the same structured sink.
- **Secret Redaction**: `logging.ReplaceAttr` and `logging.RedactString` scrub sensitive attribute keys (`key`, `token`, `secret`, `auth`, `password`, `credential`) and inline Google API keys / bearer tokens before writing to disk, stderr, or diagnostics exports.
- **End-User Audit Trail**: `App.GetNotificationHistory()` returns the latest 50 activity/error events (DB loads/syncs, offline fallbacks, AI model + latency + HTTP status — never prompt text or API keys), and `App.ExportDiagnostics()` generates a copyable redacted report.

---

## 4. Development Setup

### Prerequisites

- **Go toolchain** (`1.27.5+`): `go version`
- **Wails v2 CLI** (`v2.17.4`): `go install github.com/wailsapp/wails/v2/cmd/wails@v2.17.4`
- **Node.js** (`>=22.23.4`): `node --version`

### Quickstart

```bash
# 1. Clone repository
git clone https://github.com/ghchinoy/eldamo-app.git
cd eldamo-app

# 2. Install frontend dependencies
npm install --prefix frontend

# 3. Fetch prebuilt DB (no API key needed) or build offline FTS DB (~2s)
make fetch-db           # or: make build-db-fts

# 4. Verify TypeScript, Vite build, and Go compilation
make check

# 5. Run Go race tests & linter
go test -race ./...
golangci-lint run ./...

# 6. Launch application in Wails dev mode
ELDAMO_LOG_LEVEL=debug make dev
```

---

## 5. Database Pipeline & Makefile Commands

Eldamo separates **app builds** from **database builds** and separates **100% offline/non-AI features** from **optional AI embeddings**:

- **Contributors developing the app** do not need an AI API key or embedding rebuild — run `make fetch-db` to download a prebuilt database from GitHub Releases (or `make build-db-fts` for a 2-second offline FTS-only build).
- **Maintainers syncing upstream `pfstrack/eldamo` updates** run `make fetch-xml && make build-db-dry-run` first to review the **Upstream Impact Report** (per-table row deltas across all 12 SQLite tables, sample added/modified/removed headwords, and **Schema Drift Check** for unknown `<word>` child tags or undeclared language codes), then run `make sync-db`, which incrementally seeds embeddings directly from the existing `dist/eldamo.db` (only calling the API for added/modified words), validates vector coverage (`>= 99.5%`), runs `make eval`, and packages `dist/eldamo-db-fts.zip` (non-AI), `dist/eldamo-db.zip` (FTS5 + 768-dim vectors), and `dist/dataset-manifest.json` (metadata powering the in-app **About → Check for Updates** button).

```bash
# Option A (Fastest): Download a published prebuilt DB from GitHub Releases (no API key needed)
make fetch-db                   # Full vector + FTS5 DB (eldamo-db.zip)
make fetch-db DB_VARIANT=fts    # Compact 100% offline / non-AI DB (eldamo-db-fts.zip)

# Option B (100% Offline, Non-AI): Build FTS5 database locally from XML (~2 seconds)
make fetch-xml
make build-db-fts

# Check if upstream pfstrack/eldamo XML changed vs active DB
make check-dataset-update

# Preview 12-table row deltas, schema drift warnings, sample changed words & API calls needed
make build-db-dry-run

# Emit dataset-manifest.json from an existing SQLite DB (also run by package-db-release)
go run ./cmd/builder -db dist/eldamo.db -write-manifest dist/dataset-manifest.json

# Build incremental 768-dim vector database (seeds from existing dist/eldamo.db)
export GEMINI_API_KEY="your-api-key"
make build-db

# Or use Google Cloud Vertex AI (ADC authentication, same gemini-embedding-2 model)
make build-db-vertex

# End-to-end maintainer sync (fetch XML -> FTS & Vector DBs -> eval -> zips + manifest)
make sync-db                    # or: VERTEX=1 make sync-db

# Run search quality benchmark suite (MRR, Recall@5, Recall@10)
make eval

# Compile production Wails desktop application bundle
make build-app
```

> **Note on Schema Drift Warnings:** `cmd/builder/impact.go` tracks known direct child elements of `<word>` in `knownWordChildTags`. If `make build-db-dry-run` flags an unknown `<word>` tag or undeclared language code after an upstream `pfstrack/eldamo` release, inspect the XML before syncing to decide whether `cmd/builder/main.go` needs parser support and then update `knownWordChildTags`.

---

## 6. Release & Packaging Process

Releases are automated via GitHub Actions (`.github/workflows/release.yml` for GitHub Releases and `.github/workflows/build-windows-msix.yml` for Microsoft Store MSIX packaging), and upstream dataset drift is monitored weekly by `.github/workflows/check-upstream-dataset.yml`.

### How to Release a New App Version

1. **Bump version across all 7 files / 9 occurrences** (`app.go`, `wails.json`, `package.json`, `api.ts`, `about-modal.ts`, `status-footer.ts`, `build/windows/msix/AppxManifest.xml` — never hand-edit version strings):
   ```bash
   make bump-version VERSION=0.3.5
   ```

2. **Update `CHANGELOG.md` and verify builds & tests**:
   ```bash
   make check
   go test -race ./...
   golangci-lint run ./...
   ```

3. **Commit version bump & tag release**:
   ```bash
   git add CHANGELOG.md internal/app/app.go wails.json frontend/package.json frontend/src/api.ts frontend/src/components/about-modal.ts frontend/src/components/status-footer.ts build/windows/msix/AppxManifest.xml
   git commit -m "chore: bump version to v0.3.5"
   git tag -a v0.3.5 -m "v0.3.5 release"
   git push origin main
   git push origin v0.3.5
   ```

4. **Automated Cross-Platform Binaries, MSIX Artifact & Dataset Carry-Forward**:
   Pushing `v*.*.*` triggers two workflows in parallel:
   - **`.github/workflows/release.yml`** compiles, packages, and attaches native installers to GitHub Releases, generates `SHA256SUMS.txt`, and carries forward `eldamo-db.zip` and `eldamo-db-fts.zip` from `dataset-latest`:
     - **macOS**: `Eldamo-macOS.dmg` (Universal `x86_64` + `arm64`, inside-out Developer ID signed with `--timestamp` + `build/darwin/app.entitlements`, Apple notarized, stapled to `Mithlond Reader for Eldamo.app` before DMG packaging, and verified with `lipo`, `otool -L`, `codesign --verify`, `stapler validate`, and `spctl --assess`)
     - **Windows (Direct Fallback)**: `Eldamo-Windows-installer.exe` (Per-user NSIS installer via `-installscope user`, 100% pure-Go `CGO_ENABLED=0` via `modernc.org/sqlite` + `/vec`)
     - **Linux**: `Eldamo-Linux.tar.gz` (GTK3 / WebKit2 package)
   - **`.github/workflows/build-windows-msix.yml`** compiles `Eldamo.exe` (`CGO_ENABLED=0`), packs `MithlondReaderForEldamo-x64.msix` using `MakeAppx.exe` from `build/windows/msix/`, and saves it as a **GitHub Actions workflow artifact** (`MithlondReaderForEldamo-x64-msix`, kept off public GitHub Releases because unsigned `.msix` packages cannot be double-click installed until Microsoft signs them in the Store).

5. **Publish Update to Microsoft Store (`9P1261DZB278`)**:
   ```bash
   # Find the latest build-windows-msix.yml run ID and download the MSIX artifact
   gh run list --workflow="build-windows-msix.yml" --limit 3
   gh run download <RUN_ID> -n MithlondReaderForEldamo-x64-msix --dir dist
   ```
   Open [Partner Center (`9P1261DZB278`)](https://partner.microsoft.com/en-us/dashboard/products/9P1261DZB278/overview) → **Update** → upload `dist/MithlondReaderForEldamo-x64.msix` → paste *"What's new"* → **Submit**. Microsoft re-signs the package and pushes automatic updates to Microsoft Store and `winget install 9P1261DZB278` users. *(Can also be triggered manually anytime via `gh workflow run build-windows-msix.yml --ref main`.)*

6. **Local macOS Signing, Notarization & Fallback Release (`make release-macos`)**:
   To test signing/entitlements locally or produce `dist/Eldamo-macOS.dmg` if GitHub Actions macOS runners hit queue capacity timeouts:
   ```bash
   # Fast local ad-hoc verification (universal build + Info.plist + lipo + otool + codesign)
   make release-macos MACOS_SIGN_ID=-

   # Full local Developer ID signing, notarization, DMG, and com.apple.quarantine Gatekeeper test
   # (Requires one-time: xcrun notarytool store-credentials "AC_NOTARY_PROFILE" ...)
   MACOS_SIGN_ID=45F90CC4B7730DB802D7B10C8106B6BADC94B8DD make release-macos
   gh release upload v0.3.5 dist/Eldamo-macOS.dmg --clobber
   ```

7. **Publish a Dataset Update (independent of app releases)**:
   ```bash
   make fetch-db          # ensure local dist/eldamo.db seeds incremental vectors
   make fetch-xml         # download latest upstream eldamo-data.xml
   make build-db-dry-run  # inspect 12-table row deltas, schema drift & sample changes
   make sync-db           # build FTS & vector DBs, run eval, zip + write dataset-manifest.json
   gh release upload dataset-latest dist/eldamo-db.zip dist/eldamo-db-fts.zip dist/dataset-manifest.json --clobber
   ```

---

## 7. Issue Tracking & Contribution Workflow

This project uses **`bd` (beads)** for issue tracking and task management.

```bash
# Check unblocked ready work
bd ready

# Claim a task
bd update <id> --claim

# Complete work
bd close <id> --reason "Completed"
```

Please run `make check` and `go test -race ./...` before submitting pull requests.
