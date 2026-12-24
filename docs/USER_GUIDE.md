# Eldamo App — Complete User Guide

Welcome to **Eldamo App**, an offline-first desktop lexicon and optional AI research companion for J.R.R. Tolkien's constructed languages.

---

## Table of Contents

1. [Overview & Core Features](#1-overview--core-features)
2. [Application Shell & Keyboard Shortcuts](#2-application-shell--keyboard-shortcuts)
3. [First-Time Setup & Database Options](#3-first-time-setup--database-options)
4. [Search Modes & Retrieval Strategy](#4-search-modes--retrieval-strategy)
5. [Language Taxonomy & Filtering](#5-language-taxonomy--filtering)
6. [Entry Details, Etymologies & Source Attestations](#6-entry-details-etymologies--source-attestations)
7. [Tengwar Transliterator Tool](#7-tengwar-transliterator-tool)
8. [Lexicon Assistant (Optional AI)](#8-lexicon-assistant-optional-ai)
9. [Settings, Appearance & AI Controls](#9-settings-appearance--ai-controls)
10. [Activity & Error Log and Diagnostics](#10-activity--error-log-and-diagnostics)
11. [Offline-First, AI-Optional Clarity](#11-offline-first-ai-optional-clarity)

---

## 1. Overview & Core Features

Eldamo App provides local desktop access to Paul Strack's **Eldamo dataset (`v0.8.14`)** — containing over **35,994 lexical entries, 90,800+ source attestations, 18,500+ derivation chains, and 6,500+ cross-language cognates**.

Key capabilities:
- **100% Offline Lexicon**: Instant full-text search (FTS5 BM25), A–Z browsing, semantic domain taxonomy, bibliographic source concordance, etymology inspection, and Tengwar script rendering work with zero internet connection or API key.
- **Optional Conceptual Search & Lexicon Grounded AI**: Add your own Gemini API key in Settings whenever you want 768-dim semantic concept search or conversational Q&A grounded in authentic Eldamo entries.
- **Live Tengwar Rendering**: Automatic Elvish script transliteration on result cards, Entry Details, and the dedicated Tengwar tool using Glaemscribe and bundled web fonts (Annatar, Eldamar, Parmaite).
- **Lustrous Light & Dark Themes**: Accessible UI powered by `@ghchinoy/lustrous-lit` with Eldamo parchment light and deep obsidian dark palettes.

---

## 2. Application Shell & Keyboard Shortcuts

- **Left Sidebar**:
  - **Offline Lexicon**: **Search**, **Browse A–Z**, **Domains**, **Concordance**, and **Tengwar**.
  - **Optional AI**: **Lexicon Assistant** (hidden cleanly whenever AI features are turned off in Settings).
  - **Pinned & Recent Entries**: Automatically tracks your last 15 inspected entries and lets you pin favorites across sessions.
- **Main Workspace**: Sticky search/filter controls above your results, with a slim footer showing active database word count and AI mode status.
- **Docked Right Panels**:
  - **Entry Details Rail**: Opens beside your results when you click any word card or citation chip.
  - **Activity & Error Log Drawer**: Click the header bell icon (or press `⌘⇧L` / `Ctrl+Shift+L`) to inspect local activity and export redacted diagnostics.

| Shortcut | Action |
|---|---|
| `⌘B` / `Ctrl+B` | Collapse or expand the left sidebar |
| `⌘,` / `Ctrl+,` | Open **Settings** |
| `⌘⇧L` / `Ctrl+Shift+L` | Toggle the **Activity & Error Log** drawer |
| `Esc` | Close the open dialog or side panel |

---

## 3. First-Time Setup & Database Options

Eldamo Desktop ships as a lean binary without bundling the database. On first launch, open **Settings → Database** (`⌘,`) and pick the database that fits how you work:

1. **Offline / Non-AI Database (`eldamo-db-fts.zip`, ~15 MB)** — Compact download containing the complete lexicon, FTS5 search index, domains, concordance, and etymology graph. No AI vectors.
2. **Full AI + Offline Database (`eldamo-db.zip`, ~114 MB)** — Everything in the offline database plus precomputed 768-dim `gemini-embedding-2` vectors for semantic concept search.
3. **Build Local DB from XML** — Compile a fresh SQLite database directly from upstream `eldamo-data.xml` (FTS-only in ~2 seconds, or with local embeddings if an API key is configured).

---

## 4. Search Modes & Retrieval Strategy

### Exact Full-Text Search (FTS5 — Offline)
- **Best for**: Direct word lookups, exact glosses, or specific grammatical terms.
- **Examples**:
  - `elen` → Quenya *elen* ("star").
  - `glær` → Sindarin *glær* ("narrative poem, tale").
  - `"bright star"` → Exact phrase matching; `star*` for prefix matching.

### Semantic Vector Search (Optional AI)
- **Best for**: Conceptual queries, indirect meanings, or multi-word descriptive searches.
- **Examples**:
  - *"words related to radiance or morning light"* → Retrieves `calë` (light), `glær` (gleam), `galad` (radiance), `anar` (sun).
  - *"terms for ocean waves or sea foam"* → Retrieves `eär` (sea), `gaear` (ocean), `falma` (crest/wave), `Elroth` (star-foam).
- **Fallback**: If you are offline, using the FTS-only DB, or have not set a Gemini API key, Eldamo gracefully falls back to exact FTS keyword results.

---

## 5. Language Taxonomy & Filtering

Eldamo covers **48 distinct language definitions** organized into 4 conceptual eras:

| Era | Primary Languages |
|---|---|
| **Neo Languages** | Neo-Quenya (`nq`), Neo-Sindarin (`ns`), Neo-Primitive Elvish (`np`) |
| **Late Period (1950–1973)** | Quenya (`q`), Sindarin (`s`), Primitive Elvish (`p`), Adûnaic (`ad`), Westron (`wes`), Khuzdul (`kh`), Black Speech (`bs`) |
| **Middle Period (1930–1950)** | Middle Quenya (`mq`), Noldorin (`n`), Ilkorin (`ilk`), Danian (`dan`) |
| **Early Period (1910–1930)** | Early Quenya (`eq`), Gnomish (`g`), Early Noldorin (`en`) |

Use the language filter dropdown in **Search** or **Browse A–Z** to restrict results to a specific tongue.

---

## 6. Entry Details, Etymologies & Source Attestations

Clicking any entry card opens the **Entry Details** side panel:

- **Headword & Live Tengwar**: Word form, reliability mark (`†` = archaic, `*` = reconstructed, `!` = neologism), language/part-of-speech badges, and live Glaemscribe Tengwar rendering.
- **Gloss & Linguistic Notes**: English translation and cleaned commentary.
- **Etymological Derivations**: Clickable links tracing parent roots (e.g. Quenya *elen* ← Primitive Elvish `EL`).
- **Cross-Language Cognates**: Clickable sibling forms (e.g. Quenya *elen* ↔ Sindarin *êl*).
- **Derived Words / Children**: Entries descending from this headword or root.
- **Grouped Source Attestations**: Manuscript citations are grouped and prioritized by primary work (`LotR`, `S`, `UT`, `Let`, `PE17`, `WJ`, etc.). Click any source pill (e.g. `PE17`) to jump directly to **Source Concordance** filtered to that work.

---

## 7. Tengwar Transliterator Tool

Select **Tengwar** from the sidebar to transcribe arbitrary text offline:
- **Modes**: Quenya Classical, Sindarin General Use, Sindarin Beleriand, Adûnaic, Westron, Black Speech, and English.
- **Fonts**: Tengwar Annatar, Tengwar Eldamar, and Tengwar Parmaite (Glaemunicode PUA encoding).
- **Presets & Copy**: One-click sample phrases ("Elen síla...", "A Elbereth...", "Ash nazg...") and clipboard copy.

---

## 8. Lexicon Assistant (Optional AI)

Select **Lexicon Assistant** from the sidebar to ask natural-language questions about Tolkien's languages:
- Retrieves the top matching Eldamo entries locally and grounds the response in authentic linguistic records (default model: **`gemini-helium`**, configurable to `gemini-3.5-flash-lite` or a custom model ID in Settings).
- Explicitly flags unattested words rather than inventing forms, and displays clickable citation chips that open directly in Entry Details.
- Works offline as a **Lexicon Fallback** (returning the top matched Eldamo entries directly) when no Gemini API key is set.

---

## 9. Settings, Appearance & AI Controls

Open **Settings** (`⌘,` / `Ctrl+,`):
- **Appearance**: Switch between **System Auto**, **Light**, and **Dark** themes.
- **Database**: Inspect active database stats, download either the Offline or Full AI database archive, or rebuild locally from XML.
- **AI & API Key**:
  - Toggle **Enable Optional AI Features** on or off at any time.
  - Enter your Google AI Studio Gemini API key (stored locally at `~/Library/Application Support/eldamo-app/gemini.key` on macOS or `~/.config/eldamo-app/gemini.key` on Linux with `0600` permissions).
  - Select your preferred Gemini model (`gemini-helium` recommended, `gemini-3.5-flash-lite` fastest, or custom).

---

## 10. Activity & Error Log and Diagnostics

Open **Activity & Error Log** via the header bell icon, native menu (**Eldamo → Activity & Error Log**), or `⌘⇧L`:
- Displays a local, session-scoped audit trail of database loads, downloads/builds, offline fallbacks, optional AI calls (model, citation count, latency — **never** your API key or prompt text), and errors.
- Click **Copy Diagnostics** to copy a privacy-safe diagnostic report (app version, OS, database metadata, active log file path, recent activity, and redacted structured log lines) for troubleshooting or bug reports.

---

## 11. Offline-First, AI-Optional Clarity

- **Usable 100% Offline**: Search (FTS5), Browse A–Z, Domains, Concordance, Tengwar, and Entry Details never require an internet connection or API key.
- **Optional Gemini API Key**: Only used when you explicitly opt in to Semantic Vector Search, Lexicon Assistant AI responses, or local vector embedding rebuilds.
