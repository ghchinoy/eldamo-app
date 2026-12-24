# `candir` MCP Server Contract (Verified for Optional AI Integration)

**Task:** `eldamo-app-6kt.4`  
**Source Inspected:** `~/projects/eldamo-server` (`github.com/ghchinoy/eldamoapi`)  
**Date:** 2026-12-24  
**Boundary Policy:** **`candir` is strictly an opt-in, optional AI feature.** Eldamo Desktop must make **zero** startup connections, discovery requests, or background probes to `candir` unless the user has explicitly enabled both **Optional AI Features** and **External Tools (`candir`)** in Settings.

---

## 1. Transport & Endpoints

`candir` (`eldamoapi`) is an **HTTP-only** MCP server built on `github.com/modelcontextprotocol/go-sdk v1.9.1` (MCP `2026-07-28`) — it **does not support `stdio`**.

| Environment | Canonical MCP URL | Transport | Auth Mode |
|---|---|---|---|
| **Hosted Remote (Default)** | `https://candir.mithlond.com/mcp` | Streamable HTTP (`StreamableClientTransport`) | OAuth 2.1 Bearer JWT (`Authorization: Bearer <token>`) |
| **Local Dev Server** | `http://127.0.0.1:8080/mcp` | Streamable HTTP (`StreamableClientTransport`) | None when server runs with `AUTH_BYPASS=true` |

> **Impact on `eldamo-app-6kt.5`:** `internal/mcpclient` only needs `StreamableClientTransport` (with optional Bearer token header) for `candir` — no subprocess/`CommandTransport` plumbing is required for `candir` itself (can remain a later power-user option if generic third-party stdio MCP servers are ever added).

---

## 2. Authentication & Discovery

- **Remote Hosted Server (`https://candir.mithlond.com/mcp`):**
  - Protected by **OAuth 2.1 Bearer JWT** middleware (`oauthMiddleware`) shared across `/mcp`, `/sse`, and `/a2a`.
  - Exposes **RFC 9728 Protected Resource Metadata** at `/.well-known/oauth-protected-resource` and **RFC 8414 Authorization Server Metadata** (`authorization_endpoint: https://www.mithlond.com/mcp-auth`, `token_endpoint: .../api/oauth/token`, `registration_endpoint: .../api/oauth/register`, PKCE `authorization_code` with `token_endpoint_auth_methods_supported: ["none"]`, CIMD & RFC 7591 DCR).
  - For initial `v0.3.0` opt-in integration in Eldamo Desktop:
    1. Support **Local `AUTH_BYPASS` URL** (`http://127.0.0.1:8080/mcp`, no token required) and **Remote URL + Bearer Token** (stored locally with `0600` permissions in `<configDir>/candir.token`, automatically redacted by `internal/logging`).
    2. Optional follow-up: interactive browser OAuth 2.1 PKCE login flow via `https://www.mithlond.com/mcp-auth` for one-click remote sign-in.

---

## 3. Exported MCP Tools & Verified `ToolAnnotations`

All tools return both human-readable Markdown `content` and typed JSON `structuredContent`, and carry SEP-2549 cache hints.

| MCP Tool Name | Namespaced in Eldamo | Arguments | `ReadOnlyHint` | `DestructiveHint` | `IdempotentHint` | `OpenWorldHint` | Additive Value Over Local SQLite |
|---|---|---|---:|---:|---:|---:|---|
| `enquire_lexicon` | `candir__enquire_lexicon` | `query` (req), `language`, `speech`, `category` | `true` | `false` | `true` | `false` | Redundant with local `local__search_fts` (local SQLite preferred offline) |
| `get_word_details` | `candir__get_word_details` | `id` (req page-id) | `true` | `false` | `true` | `false` | Redundant with local `local__get_entry` |
| `get_derivations` | `candir__get_derivations` | `id` (req), `direction` (`descendants` \| `ancestors`) | `true` | `false` | `true` | `false` | Multi-hop ancestor/descendant tree traversal |
| `get_root_anchors` | `candir__get_root_anchors` | `id` (req) | `true` | `false` | `true` | `false` | **High:** Recursive proper-name anchors (characters, places, stars, weapons) |
| `get_etymology_graph` | `candir__get_etymology_graph` | `ids` (req list), `max_depth`, `max_nodes` | `true` | `false` | `true` | `false` | **High:** Multi-hop diachronic etymology DAG + Mithlond Graphviz DOT |
| `render_elvish_audio` *(conditional)* | `candir__render_elvish_audio` | `text`, `speed`, etc. (only exposed when `ELVISH_TTS_URL` is set) | `true` | `false` | `true` | **`true`** | **High:** Kokoro Elvish audio pronunciation synthesis |

---

## 4. Exported MCP Prompts & Resources

### Prompts (4 scholarly linguistic workflows)
- `tolkien-translation` (`text` req, `language`)
- `tolkien-name-generator` (`concepts` req, `language`, `gender`)
- `neologism-builder` (`concept` req, `language`)
- `etymology-diagram` (`word` req, `language`)

### Resources & Templates (3 read-only resources)
- `eldamo://agent-card` — Extended AgentCard JSON metadata
- `eldamo://lexicon/stats` — Lexicon stats + embedded `data/manifest.json` provenance
- `eldamo://word/{id}` — Structured JSON entry lookup by page ID

---

## 5. Security, Consent & Offline Fallback Rules for `eldamo-app-6kt.5` / `6kt.6`

1. **Strict Opt-In Gate:** `candir` is disabled by default and gated behind **both** the master AI toggle (`ai_enabled`) and an explicit **Enable External Tools (`candir` MCP)** toggle in **Settings → AI & API Key**.
2. **Namespace Isolation:** Every remote tool is registered with the `candir__` prefix so remote schemas can never shadow `local__*` SQLite tools.
3. **Annotation-Driven Consent:**
   - Tools with `ReadOnlyHint: true` and `OpenWorldHint: false` (`candir__get_etymology_graph`, `candir__get_root_anchors`, `candir__get_derivations`, etc.) can optionally be auto-approved if the user checks *"Auto-approve read-only `candir` tools"*.
   - Tools with `OpenWorldHint: true` (such as `candir__render_elvish_audio`, which contacts an external TTS service) or any non-read-only tool always require explicit per-call user confirmation.
4. **Hard Limits & Fallback:** 15s timeout per MCP tool call, 16 KiB output truncation, max 5 tool rounds per turn, and automatic fallback to `local__*` SQLite tools + warning notification in Activity Log if `candir` is unreachable or returns `401 Unauthorized`.
