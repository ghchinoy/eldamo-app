# Mithlond Reader for Eldamo

An independent offline-first desktop lexicon reader and optional AI research companion for J.R.R. Tolkien's constructed languages — built on [Paul Strack's Eldamo lexicon](https://eldamo.org/) (CC BY 4.0) covering 35,944+ entries across Quenya, Sindarin, Primitive Elvish, Adûnaic, Khuzdul, and 43 other dialects.

![Mithlond Reader for Eldamo Screenshot](docs/assets/app_main.webp)

---

## Table of Contents

- [Quick Start & Installation](#quick-start--installation)
- [Usage Examples](#usage-examples)
- [Offline-First, AI-Optional Design](#offline-first-ai-optional-design)
- [Key Features](#key-features)
- [Local Development Setup](#local-development-setup)
- [Release & Publishing](#release--publishing)
- [Documentation](#documentation)
- [Contributing](#contributing)
- [Credits & License](#credits--license)

---

## Quick Start & Installation

Download the latest native desktop release for **macOS**, **Windows**, or **Linux** from the **[Microsoft Store](https://apps.microsoft.com/detail/9P1261DZB278)** (Windows) or **[GitHub Releases](https://github.com/ghchinoy/eldamo-app/releases/latest)**:

```bash
# macOS (Universal: Apple Silicon & Intel, macOS 12+): Mount the signed & notarized DMG and drag Mithlond Reader for Eldamo to /Applications
hdiutil attach Eldamo-macOS.dmg

# Windows (Recommended — Microsoft Store signed MSIX, zero SmartScreen, auto-updates):
winget install 9P1261DZB278
# Or download standalone Eldamo-Windows-installer.exe from GitHub Releases

# Linux: Extract and launch
tar -xzvf Eldamo-Linux.tar.gz
./Eldamo
```

On first launch, open **Settings → Database** (`⌘,` / `Ctrl+,`) and choose either:
- **Offline / Non-AI Database** (`eldamo-db-fts.zip`, ~15 MB) — complete dictionary, FTS5 search, etymologies, domains, concordance, and Tengwar with zero AI features.
- **Full AI + Offline Database** (`eldamo-db.zip`, ~114 MB) — everything above plus precomputed 768-dim semantic embeddings.

---

## Usage Examples

### Keyword & Conceptual Search
```text
# Exact full-text search (100% offline, instant FTS5 BM25)
elen           -> Quenya "star" (root √EL), Sindarin cognate êl, PE17/LotR/WJ attestations
"bright star"  -> Exact phrase matches across glosses and linguistic notes

# Optional semantic concept search (requires Full DB + Gemini API key)
words related to radiance or morning light
  -> calë (light), glær (gleam), galad (radiance), anar (sun)
```

### Live Tengwar Transliteration (100% Offline)
| Language | Input Phrase | Glaemscribe Mode |
|---|---|---|
| **Quenya** | `namárië` | Quenya Classical |
| **Sindarin** | `A Elbereth` | Sindarin General Use |
| **Black Speech** | `ash nazg durbatulûk` | Black Speech |

---

## Offline-First, AI-Optional Design

Mithlond Reader for Eldamo is built around a strict boundary between **core offline linguistic tools** and **opt-in online AI features**:

- **100% Offline Core (No Account, No Key, No Network):** Exact full-text search (`FTS5`), A–Z browsing, semantic domain taxonomy, bibliographic source concordance, grouped manuscript attestations, etymological derivations/cognates, and Glaemscribe Tengwar rendering all execute locally on disk.
- **Explicit AI Opt-In:** Toggle AI features on or off in **Settings → AI & API Key**. Add your own Google AI Studio Gemini API key only if you want:
  1. **Live Semantic Vector Search** (falls back cleanly to FTS5 keyword search if offline or unconfigured).
  2. **Lexicon Grounded AI Assistant** (defaults to `gemini-helium`, grounded in retrieved Eldamo entries with clickable citation chips and an offline fallback).
  3. **Local Vector Rebuilds** when compiling custom embeddings from upstream XML.

---

## Key Features

- **35,994+ Lexicon Entries (`v0.8.14`)**: Full coverage of Paul Strack's Eldamo dataset across 48 Tolkien language periods and dialects.
- **Lustrous Lit Design System**: Built on `@ghchinoy/lustrous-lit` with Eldamo parchment light & deep obsidian dark themes, WCAG 2.1 AA form controls, top-layer dialogs/panels, and keyboard shortcuts (`⌘B` sidebar, `⌘,` settings, `⌘⇧L` activity log).
- **Curated Entry Details Rail**: Inspect headwords, live Tengwar glyphs, etymological derivations, cross-language cognates, child forms, and **source-grouped attestations** (`LotR`, `PE17`, `WJ`, `Let`, etc.) with one-click deep-links into Source Concordance.
- **Glaemscribe Tengwar Engine**: Live Elvish script transliteration across 7 modes with bundled Tengwar Annatar, Eldamar, and Parmaite web fonts.
- **Local Structured Audit & Activity Log**: Privacy-safe rotating JSONL logs (`slog`) with automatic API-key redaction, an in-app **Activity & Error Log** drawer (`⌘⇧L`), and one-click **Copy Diagnostics**.

---

## Local Development Setup

### Prerequisites
- **Go** `1.27.5+`
- **Wails v2 CLI** `v2.17.4` (`go install github.com/wailsapp/wails/v2/cmd/wails@v2.17.4`)
- **Node.js** `>=22.23.4`

### Clone, Fetch Database & Run
```bash
git clone https://github.com/ghchinoy/eldamo-app.git
cd eldamo-app

# 1. Install frontend dependencies
npm install --prefix frontend

# 2. Get a local database (choose one — no API key required)
make fetch-db                   # Download prebuilt vector + FTS5 DB from GitHub Releases
# OR:
make build-db-fts               # Build 100% offline FTS5 DB locally from XML (~2 seconds)

# 3. Verify TypeScript, Vite, and Go builds
make check

# 4. Run desktop app in hot-reload dev mode (Vite dev server on :1425)
ELDAMO_LOG_LEVEL=debug make dev
```

---

## Release & Publishing

App releases and dataset releases are decoupled:
- **App binaries** are built, signed, notarized (macOS), and published automatically to GitHub Releases by `.github/workflows/release.yml` when a semver tag (`vX.Y.Z`) is pushed after `make bump-version VERSION=X.Y.Z`.
- **Microsoft Store MSIX** (`MithlondReaderForEldamo-x64.msix`, Store ID `9P1261DZB278`) is built automatically on every tag by `.github/workflows/build-windows-msix.yml` as a workflow artifact ready for Partner Center submission.
- **Dataset archives** (`eldamo-db.zip`, `eldamo-db-fts.zip`, and `dataset-manifest.json`) are published to the rolling `dataset-latest` release via `make sync-db` and carried forward onto app releases automatically.

See [Developer Guide §6](docs/DEVELOPER_GUIDE.md#6-release--packaging-process) for the exact step-by-step release checklist.

---

## Documentation

| Guide | Description |
|---|---|
| [User Guide](docs/USER_GUIDE.md) | Complete walkthrough of offline search, source concordance, Right Rail etymologies, Tengwar tools, Lexicon Assistant, and local diagnostics. |
| [Developer Guide](docs/DEVELOPER_GUIDE.md) | Architecture, Makefile targets, `internal/logging` instrumentation, incremental database sync, and release automation. |
| [Component Reference](docs/COMPONENTS.md) | Lustrous Lit Web Component hierarchy, properties, custom events, and keyboard shortcuts. |

---

## Contributing

Contributions are welcome!

1. Read the [Developer Guide](docs/DEVELOPER_GUIDE.md) for architecture conventions and setup.
2. Check unblocked tasks via `bd ready` (`bd` issue tracker).
3. Run `make check` and `go test -race ./...` before opening a pull request.

---

## Credits & License

- **Eldamo Dataset**: Compiled and maintained by **Paul Strack** at [Eldamo.org](https://eldamo.org) ([CC BY 4.0](https://creativecommons.org/licenses/by/4.0/)) — Mithlond Reader for Eldamo is an independent offline companion built with gratitude on his scholarship.
- **Glaemscribe Engine**: Created by **Benjamin Babut** ([Talagan](https://github.com/BenTalagan/glaemscribe)) under the AGPLv3 license.
- **License**: Mithlond Reader for Eldamo source code is licensed under the **[MIT License](LICENSE)**.
