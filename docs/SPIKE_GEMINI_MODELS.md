# Spike Report: Evaluating `gemini-helium` & `gemini-4-neon` for Lexicon Assistant

- **Task:** `eldamo-app-08l`
- **Date:** 2026-12-24
- **Dataset:** `dist/eldamo.db` (`v0.8.14`, 35,944 words)
- **Endpoint:** `POST https://generativelanguage.googleapis.com/v1beta/models/<model>:generateContent` (`x-goog-api-key` header, exact `AskAssistant` prompt & grounding format)

---

## 1. `/v1beta/models` Availability & Wire Safety

All candidate IDs exist verbatim and support `generateContent`:

| Preset / Candidate | Exact API Name | Resolved `modelVersion` | Default Thinking |
| :--- | :--- | :--- | :--- |
| `gemini-3.5-flash-lite` *(current default)* | `models/gemini-3.5-flash-lite` | `gemini-3.5-flash-lite` | OFF (`null`) |
| `gemini-3.6-flash` *(current preset)* | `models/gemini-3.6-flash` | `gemini-3.6-flash` | ON (~1,081 tok) |
| `gemini-helium` *(candidate)* | `models/gemini-helium` | `gemini-helium` | ON (~1,283 tok) |
| `gemini-4-helium` *(alias)* | `models/gemini-4-helium` | **`gemini-helium`** | ON (~1,197 tok) |
| `gemini-4-neon` *(candidate)* | `models/gemini-4-neon` | `gemini-4-neon` | ON (~1,324 tok) |

- **Canonical ID:** Use **`gemini-helium`** (`gemini-4-helium` resolves server-side to `gemini-helium`).
- **Wire Safety:** 0/25 responses leaked `thought: true` parts into `candidates[0].content.parts`, so `AskAssistant` safely concatenates `part.Text` across all tested models.

---

## 2. Benchmark Summary (5 Tolkien Linguistics Queries)

Queries tested: (Q1) Quenya *star* / `√EL`, (Q2) Quenya `Anar` vs. Sindarin `Anor`, (Q3) Adûnaic `adûn` family, (Q4) Sindarin soft mutation grammar (71.5k chars / ~18.6k tok large-context stress test), and (Q5) fabricated `'calamíriel'` & unattested Sindarin `'clockwork'` (hallucination check).

| Model | HTTP 200 | >20s (`app.go` timeout) | Latency p50 / Mean | Grounding & Citations | Q5 Hallucination Check | Markdown Output |
| :--- | :--- | :--- | :--- | :--- | :--- | :--- |
| **`gemini-3.5-flash-lite`** | 5/5 | **0/5** | **1.42s / 1.54s** | Basic; omits source refs | **FAIL** (fabricated attestation & wrong glosses) | Raw LaTeX (`$p, t, c$`) |
| **`gemini-3.6-flash`** | 5/5 | **0/5** | 6.15s / 8.17s | Strong | **PASS** | Raw LaTeX (`$p, t, c$`) |
| **`gemini-helium`** | 5/5 | **0/5** | 7.33s / 8.43s | **Best** (`WJ/360`, `PE17/67`, `SD/435`, `†eldi`) | **PASS** | **Clean Markdown tables & `→`** |
| **`gemini-4-neon`** | 4/5 *(1 >45s)* | **2/5 FAIL** (Q4 24.6s, Q5 >45s) | 13.66s / 15.28s | Comparable to `helium`, more verbose | **PASS** (17.3s on 90s re-probe) | **Clean Markdown tables & `→`** |

---

## 3. Concrete Recommendations

1. **Promote `gemini-helium` to `DefaultGeminiModel`** (`internal/app/app.go` & `frontend/src/api.ts`):
   - Eliminates `gemini-3.5-flash-lite`'s hallucination on unattested Elvish words (critical for a *Lexicon Grounded AI* tool).
   - Beats `gemini-3.6-flash` on Eldamo scholarship citations and Markdown cleanliness at essentially identical latency (`8.43s` vs `8.17s`, `0/5` timeouts).
2. **Update `<eldamo-settings-view>` Model Dropdown:**
   - `gemini-helium` — *High accuracy & grounding (Recommended)* (new default)
   - `gemini-3.5-flash-lite` — *Fastest & lowest cost (~1.5s)*
   - *(Optional, only if timeout is raised to ≥45s)* `gemini-4-neon` — *Deep reasoning (slower)*; otherwise leave reachable via *Custom model ID...*
   - Drop `gemini-3.6-flash` from presets (existing saved configs fall cleanly into the `custom` branch).
3. **Hardening Follow-Ups in `AskAssistant` (`internal/app/app.go`):**
   - Increase HTTP client timeout from `20s` → **`45s`** (gives headroom on large grammar contexts and `gemini-4-neon` custom users).
   - Cap per-entry `NotesClean` at ~**3,500 chars** in `contextBuilder` (prevents 5 grammar entries from inflating prompts to 71k+ chars).
   - Add an explicit unattested-word instruction to the system prompt so even `gemini-3.5-flash-lite` resists fabricating glosses.
