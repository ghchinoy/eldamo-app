# Eldamo App — Developer & Contributor Guide

Welcome to the developer documentation for **Eldamo App**, a cross-platform desktop lexicon viewer and multilingual vector search engine for J.R.R. Tolkien's constructed languages.

---

## Table of Contents

1. [Architecture & Data Pipeline](#1-architecture--data-pipeline)
2. [Component Architecture & Event Flow](#2-component-architecture--event-flow)
3. [Development Setup](#3-development-setup)
4. [Database Pipeline & Makefile Commands](#4-database-pipeline--makefile-commands)
5. [Release & Packaging Process](#5-release--packaging-process)
6. [Issue Tracking & Contribution Workflow](#6-issue-tracking--contribution-workflow)

---

## 1. Architecture & Data Pipeline

```
                   ┌──────────────────────────────────────────────┐
                   │ eldamo-data.xml (35,900 words, 30MB)         │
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
                   │  mattn/go-sqlite3 + sqlite-vec CGO bindings  │
                   └──────────────────────┬───────────────────────┘
                                          │ IPC (Go struct bindings)
                   ┌──────────────────────┴───────────────────────┐
                   │           Vite + Lit Web Components          │
                   │  Material 3 Neutral Blue Theme + Glaemscribe │
                   └──────────────────────────────────────────────┘
```

The database co-locates structured dictionary records, an FTS5 full-text index, and `sqlite-vec` `vec0` virtual tables inside a single portable SQLite file (`eldamo.db`).

The application backend uses **Wails v2** (`v2.17.4`) to bind Go methods to TypeScript frontend handlers.

---

## 2. Component Architecture & Event Flow

Eldamo App uses Lit Web Components arranged in a responsive CSS Grid shell (`264px sidebar | 1fr main workspace | 360px right rail`).

![Component Hierarchy Diagram](component_hierarchy.webp)

*(Graphviz source available in [`docs/component_hierarchy.dot`](component_hierarchy.dot))*

### Key Lit Components:
- **`<eldamo-app>`**: Root container and view mode manager (`src/components/eldamo-app.ts`).
- **`<eldamo-sidebar>`**: Navigation, recent/pinned entry history, theme & settings anchors (`src/components/sidebar.ts`).
- **`<eldamo-header>`**: Slim topbar displaying current view title and sidebar toggle button (`src/components/header.ts`).
- **`<eldamo-search-bar>`**: FTS vs Vector search mode toggle, query input, and language filter (`src/components/search-bar.ts`).
- **`<eldamo-browse-bar>`**: Paginated A–Z letter selector strip and language filter (`src/components/browse-bar.ts`).
- **`<eldamo-domain-bar>`**: Semantic domain group and category picker (`src/components/domain-bar.ts`).
- **`<eldamo-concordance-bar>`**: Bibliographic source citation selector and root stem input (`src/components/concordance-bar.ts`).
- **`<eldamo-transliterator-bar>`**: Glaemscribe Tengwar transliteration tool view (`src/components/transliterator-bar.ts`).
- **`<eldamo-chat-bar>`**: Lexicon-grounded AI Assistant Q&A interface (`src/components/chat-bar.ts`).
- **`<eldamo-settings-view>`**: Full-page Settings surface for Appearance, Database management, and Gemini API Key (`src/components/settings-view.ts`).
- **`<eldamo-right-rail>`**: Side-by-side inspector panel for word details, Tengwar, etymological derivations, cognates, children, and attestations (`src/components/right-rail.ts`).
- **`<eldamo-result-card>`**: Dictionary entry card rendering live Tengwar transliterated headwords (`src/components/result-card.ts`).

---

## 3. Development Setup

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

# 3. Fetch XML dataset & build FTS database
make build-db-fts

# 4. Verify compilation & type-checking
make check

# 5. Launch application in Wails dev mode
make dev
```

---

## 4. Database Pipeline & Makefile Commands

Eldamo separates **app builds** from **database builds** and separates **100% offline/non-AI features** from **optional AI embeddings**:

- **Contributors who only want to build/develop the app** do not need an AI API key or a full embedding build — run `make fetch-db` to download a prebuilt database from GitHub Releases (or `make build-db-fts` for a 2-second offline FTS-only build).
- **Maintainers syncing upstream `pfstrack/eldamo` updates** run `make sync-db`, which incrementally seeds embeddings directly from the existing `dist/eldamo.db` (only calling the API for added/modified words), validates vector coverage (`>= 99.5%`), runs `make eval`, and packages both `dist/eldamo-db-fts.zip` (non-AI) and `dist/eldamo-db.zip` (FTS5 + 768-dim vectors).

```bash
# Option A (Fastest): Download a published prebuilt DB from GitHub Releases (no API key needed)
make fetch-db                   # Full vector + FTS5 DB (eldamo-db.zip)
make fetch-db DB_VARIANT=fts    # Compact 100% offline / non-AI DB (eldamo-db-fts.zip)

# Option B (100% Offline, Non-AI): Build FTS5 database locally from XML (~2 seconds)
make fetch-xml
make build-db-fts

# Check if upstream pfstrack/eldamo XML changed vs active DB
make check-dataset-update

# Preview added/modified/removed entries & API calls required (no writes or API calls)
make build-db-dry-run

# Build incremental 768-dim vector database (seeds from existing dist/eldamo.db)
export GEMINI_API_KEY="your-api-key"
make build-db

# Or use Google Cloud Vertex AI (ADC authentication, same gemini-embedding-2 model)
make build-db-vertex

# End-to-end maintainer sync (fetch XML -> FTS & Vector DBs -> eval -> release zips)
make sync-db                    # or: VERTEX=1 make sync-db

# Run search quality benchmark suite (MRR, Recall@5, Recall@10)
make eval

# Compile production Wails desktop application bundle
make build-app
```

---

## 5. Release & Packaging Process

Releases are automated via GitHub Actions (`.github/workflows/release.yml`).

### How to Release a New Version

1. **Bump version across all project files** (automatically synchronizes `app.go`, `wails.json`, `package.json`, `api.ts`, `about-modal.ts`, and `status-footer.ts`):
   ```bash
   make bump-version VERSION=0.1.4
   ```

2. **Verify builds**:
   ```bash
   make check
   ```

3. **Commit version bump & tag release**:
   ```bash
   git add -A
   git commit -m "chore: bump version to v0.1.4"
   git tag -a v0.1.4 -m "v0.1.4 release"
   git push origin main
   git push origin v0.1.4
   ```

4. **Automated Cross-Platform Binaries**:
   GitHub Actions compiles, packages, and attaches native installers to the Release:
   - 🍏 **macOS**: `Eldamo-macOS.dmg` (Developer ID signed, Apple notarized & stapled)
   - 🪟 **Windows**: `Eldamo-Windows-installer.exe` (NSIS installer via CGO MinGW)
   - 🐧 **Linux**: `Eldamo-Linux.tar.gz` (GTK3 / WebKit2 package)

5. **Package & Upload Database (if dataset changed)**:
   ```bash
   make package-db-release
   gh release upload v0.1.4 dist/eldamo-db.zip --clobber
   ```

---

## 6. Issue Tracking & Contribution Workflow

This project uses **`bd` (beads)** for issue tracking and task management.

```bash
# Check unblocked ready work
bd ready

# Claim a task
bd update <id> --claim

# Complete work
bd close <id> --reason "Completed"
```

Please run `make check` before submitting pull requests.
