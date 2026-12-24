# Spike Memo: AI SDK Upgrade (`genai` vs. Genkit Go) & Opt-In `candir` MCP Client

- **Task:** `eldamo-app-8cz`
- **Date:** 2026-12-24
- **Current Stack:** Raw `net/http` in `internal/app/app.go` (`AskAssistant` L329–470, `fetchEmbeddingWithRetry` L884–942); Go `1.27.5`; Wails `v2.17.1`; `go.mod` has **4 direct / 27 indirect** dependencies
- **Candidates:**
  1. **Raw `net/http`** (status quo, extended with manual SSE + JSON-RPC)
  2. **`google.golang.org/genai` (`v1.82.x`) + `github.com/modelcontextprotocol/go-sdk` (`v1.9.x`)**
  3. **`github.com/firebase/genkit/go` (`v1.14.x`)** (core + `plugins/googlegenai` + `plugins/mcp` + optional `plugins/ollama`)
- **Sandbox Note:** `/Users/ghchinoy/projects/eldamo-server` is outside this workspace sandbox (`Operation not permitted`), so `candir`'s exact tool inventory and default transport were not directly inspected. The `v0.3.0` architecture below is transport-agnostic across MCP's two standard transports (**Streamable HTTP** and **stdio**) and flags a short schema-verification task against `eldamo-server` before implementation.

---

## Executive Recommendation

**Verdict: STRONG GO on `google.golang.org/genai` + `github.com/modelcontextprotocol/go-sdk` (phased). NO-GO on `github.com/firebase/genkit/go` for `v0.2.x`/`v0.3.0`.**

1. **Replace raw `net/http` with `google.golang.org/genai` behind a thin internal `internal/assistant.Provider` interface** for streaming (`Models.GenerateContentStream` / `Chats.SendMessageStream`), multi-turn history, and native local SQLite tool calling.
2. **Add `github.com/modelcontextprotocol/go-sdk` strictly as an opt-in MCP client in `v0.3.0`** for connecting to `candir` over Streamable HTTP (`StreamableClientTransport`) or local stdio (`CommandTransport`), bridged directly into `genai.FunctionDeclaration.ParametersJsonSchema`.
3. **Decline `github.com/firebase/genkit/go` for now:** Genkit Go is a single-module server framework whose dependency graph pulls in OpenTelemetry (`go.opentelemetry.io/otel/...`), Dotprompt (`github.com/google/dotprompt/go`), `github.com/invopop/jsonschema`, and reflection-heavy flow/telemetry registries. That server-side footprint runs counter to Eldamo Desktop's lean, offline-first binary discipline (we just removed `8.4 MB` of vendored Shoelace SVGs in `docs/SPIKE_LUSTROUS_LIT.md`).
4. **Preserve a clean seam for local LLMs (Ollama):** Putting a small ~30-line `Provider` interface in `internal/assistant/` avoids locking out Ollama or OpenAI-compatible local models later without paying Genkit's framework tax today. Revisit Genkit *only* if Eldamo later commits to 3+ first-class cloud/local model providers alongside Dotprompt evaluation workflows.

### Phased Rollout

| Phase | Target | Scope |
| :--- | :--- | :--- |
| **Phase 1** | `v0.2.x` | Introduce `internal/assistant` using `google.golang.org/genai`: Wails event streaming (`assistant_stream`), cancellation, multi-turn session history, and local SQLite tools (`search_fts`, `search_vector`, `get_entry`, `get_concordance`). Optionally unify `EmbedContent` with `cmd/builder`. |
| **Phase 2** | `v0.3.0` | Add `internal/mcpclient` using `github.com/modelcontextprotocol/go-sdk` (`StreamableClientTransport` + `CommandTransport`): opt-in `candir` connection, Settings UI, tool-consent guardrails, and graceful offline fallback. |
| **Phase 3 (Optional)** | `v0.4+` | If user demand warrants local offline chat, implement an `ollamaProvider` (standard OpenAI-compatible `/v1/chat/completions` streaming) against the existing `internal/assistant.Provider` interface. |

---

## 1. Current State (`internal/app/app.go`)

`AskAssistant` (`internal/app/app.go:329–470`) currently operates as a blocking, single-turn REST wrapper:

- **Fixed Pre-Fetch Grounding (`L335–347`):** Runs a single `SearchVectorQuery(prompt, 5)` (falling back to `SearchFTS(..., 5)`), concatenates up to 5 entries (`NotesClean` capped at 3,500 chars via `truncateNotes`), and injects them into a single user message. The model cannot issue follow-up lookups (e.g., resolving parent roots, cognates, or source attestations).
- **Single-Turn & Blocking (`L394–469`):** Posts an untyped `map[string]any` to `/v1beta/models/{model}:generateContent` with a `45s` `http.Client` timeout (`L383`). The UI (`frontend/src/components/chat-bar.ts:145–176`) shows a spinner for 7–15+ seconds (`docs/SPIKE_GEMINI_MODELS.md` benchmark: `gemini-helium` mean `8.43s`, `gemini-4-neon` mean `15.28s`) with no incremental token rendering and no Stop/Cancel control.
- **Manual Response Parsing (`L446–465`):** Decodes only `candidates[0].content.parts[].text`. Extending this by hand to support SSE chunk framing (`:streamGenerateContent?alt=sse`), thinking-part exclusion (`thought: true`), `thoughtSignature` preservation across multi-turn tool calls, and `functionCall`/`functionResponse` loops would replicate substantial SDK logic in fragile custom code.
- **Separate Raw Embedding Calls (`L472–475`, `L884–942`):** `fetchEmbeddingWithRetry` hand-rolls JSON marshaling and exponential backoff against `gemini-embedding-2:embedContent`, and `cmd/builder/main.go` duplicates Gemini + Vertex AI OAuth2 embedding plumbing.
- **Lean Baseline (`go.mod`):** Only 4 direct requires (`sqlite-vec-go-bindings`, `go-sqlite3`, `wails/v2`, `golang.org/x/oauth2`) and 27 indirects. Notice `golang.org/x/oauth2`, `cloud.google.com/go/compute/metadata`, `github.com/gorilla/websocket`, and `github.com/google/uuid` are **already** in `go.mod`.

---

## 2. Comparison Matrix

| Dimension | Raw `net/http` (Extended) | `google.golang.org/genai` + `modelcontextprotocol/go-sdk` *(Recommended)* | `github.com/firebase/genkit/go` (`v1.14.x`) |
| :--- | :--- | :--- | :--- |
| **Streaming over Wails v2 (`runtime.EventsEmit`)** | Manual SSE line scanner + partial JSON buffer; easy to get wrong on chunk boundaries and error trailers. | **Native `iter.Seq2`:** `Models.GenerateContentStream` / `chat.SendMessageStream` loops directly into `runtime.EventsEmit(a.ctx, "assistant_stream", chunk)` with clean `ctx` cancellation. | **Good:** `genkit.GenerateStream` + `ai.WithStreaming(cb)` wraps chunks cleanly into `EventsEmit`, but hides raw Gemini part fields behind Genkit abstractions. |
| **Multi-turn History & Tool Calling** | Must hand-maintain `contents[]`, `functionCall`/`functionResponse` schemas, and Gemini thinking/thought-signature round-tripping. | **First-class:** Typed `genai.Content`, `genai.Chat`, `genai.FunctionDeclaration` with `ParametersJsonSchema` (`any`) for raw JSON Schema 2020-12. Deterministic custom tool loop (~100 LOC) gives full control over max turns, citations, and UI events. | **Batteries-included:** Automatic multi-step tool loop (`ai.WithTools`, `ai.WithMaxTurns`, `genkit.DefineTool`) and struct-to-schema reflection. Less direct control when intercepting tool calls for desktop UI consent prompts. |
| **MCP Client Support (`candir`)** | Unviable: must implement MCP lifecycle, capabilities negotiation, stdio framing, and Streamable HTTP SSE/JSON-RPC from scratch. | **Canonical SDK (`v1.9.x`):** Official `github.com/modelcontextprotocol/go-sdk/mcp` supports `CommandTransport` (stdio) and `StreamableClientTransport` (Streamable HTTP, `v1.7.0+`). Direct pass-through of `tool.InputSchema` → `genai.FunctionDeclaration.ParametersJsonSchema`. | **Supported (`plugins/mcp`):** `MCPClientOptions` supports `Stdio`, `SSE`, and `StreamableHTTP` (`StreamableHTTPConfig`) and auto-binds tools via `GetActiveTools(ctx, g)`. Adds a wrapper layer over MCP lifecycle & timeouts (note `StreamableHTTPConfig.Timeout` caveat on long SSE reads). |
| **Local / Multi-Provider LLMs (e.g., Ollama)** | Possible via hand-written adapters per provider. | Gemini-only out of the box (Gemini API + Vertex AI). Pair with a small internal `assistant.Provider` interface to plug in Ollama's OpenAI-compatible HTTP endpoint later if needed. | **Strongest:** Built-in `plugins/ollama`, `plugins/googlegenai`, `plugins/compat_oai`, `plugins/anthropic` under one `ai.Model` interface. |
| **Dependency Footprint & Binary Size** | **Zero** new deps. | **Lean:** `genai` overlaps with existing `oauth2`, `compute/metadata`, `gorilla/websocket`, `uuid` in `go.mod` and adds `cloud.google.com/go/auth` + `google.golang.org/api` (linker strips unused Vertex/gRPC paths on `BackendGeminiAPI`). `modelcontextprotocol/go-sdk` adds only **2 core deps** (`google/jsonschema-go`, `yosida95/uritemplate/v3`). | **Heavy:** Monorepo single Go module pulls `google.golang.org/genai` *plus* OpenTelemetry (`otel`, `otel/sdk`, `otel/trace`), `google/dotprompt/go` (Handlebars/YAML), `invopop/jsonschema`, and reflection/telemetry registries. Bloats `go.mod` and compiled binary even when unused. |
| **Offline-First / AI-Optional Boundary** | Strict; zero startup state. | **Strict:** Both `genai.Client` and `mcp.ClientSession` construct lazily on user request. Zero background goroutines, zero telemetry servers, zero network/subprocess activity on startup or when AI is disabled. | **Heavier runtime model:** `genkit.Init(...)` boots an action registry and OTel tracer provider; must be explicitly deferred/guarded so startup stays strictly offline and lightweight. |
| **Maintenance Ergonomics** | High ongoing tax tracking Gemini API & MCP spec revisions (`2025-03-26` / `2026-07-28`). | **High leverage, low magic:** Both SDKs are maintained directly by Google / MCP steering teams, track spec changes promptly, and stay idiomatic Go with minimal indirection. | **Best for multi-provider cloud services:** Overkill for a single-user Wails desktop app; single-module upgrades tie core + all plugins together. |

### Key Tie-Breaker Details

- **Schema Interop Without Translation Debt:** `genai.FunctionDeclaration` exposes `ParametersJsonSchema any` (mutually exclusive with `*genai.Schema`), accepting raw JSON Schema objects directly. Because `modelcontextprotocol/go-sdk` returns standard JSON Schema 2020-12 on `session.ListTools()`, bridging `candir` tools into Gemini requires no lossy schema converter.
- **Embedding Consolidation Bonus:** `google.golang.org/genai` supports `client.Models.EmbedContent` with `OutputDimensionality: genai.Ptr[int32](768)` on both `BackendGeminiAPI` and `BackendVertexAI`, allowing future cleanup of duplicate HTTP/OAuth2 code in `internal/app/app.go` and `cmd/builder/main.go`.
- **Why Genkit's Ollama Advantage Doesn't Flip the Decision Today:** Eldamo Desktop's vector index (`eldamo.db`) is built with `gemini-embedding-2` (768-dim), and Settings (`frontend/src/components/settings-view.ts`) currently only configures a Gemini API key and model preset. Shipping OpenTelemetry + Dotprompt + Genkit's plugin registry inside macOS/Windows/Linux desktop installers for an unscheduled Ollama feature is premature.

---

## 3. Proposed `v0.3.0` Architecture: Streaming Assistant + Opt-In `candir` MCP Client

### 3.1 High-Level Component Layout

```
┌──────────────────────────────────────────────────────────────────────┐
│  Lit Frontend (<eldamo-chat-bar>, <eldamo-settings-view>)            │
│  • Invokes StartAssistantTurn(sessionID, prompt) / CancelTurn(id)    │
│  • Subscribes to Wails event: "assistant_stream"                     │
│  • Renders token deltas, tool-call status chips, citation pills      │
└───────────────────────────────┬──────────────────────────────────────┘
                                │ Wails v2 IPC + runtime.EventsEmit
┌───────────────────────────────▼──────────────────────────────────────┐
│  internal/app (Wails bindings)                                       │
│  • Thin facade preserving offline FTS fallback when AI disabled /    │
│    no API key / network error                                        │
└───────────────────────────────┬──────────────────────────────────────┘
                                │
┌───────────────────────────────▼──────────────────────────────────────┐
│  internal/assistant (lazy-initialized, per-session history)          │
│  • Provider interface ──► geminiProvider (google.golang.org/genai)   │
│  • ToolRouter (max 5 tool rounds, 15s per-call timeout):             │
│      1. local__*  ──► SQLite FTS5, Vec0, GetFullEntry, Concordance   │
│      2. candir__* ──► internal/mcpclient (ONLY if user opted in)     │
└───────────────────────────────┬──────────────────────────────────────┘
                                │ (opt-in only; nil when disabled)
┌───────────────────────────────▼──────────────────────────────────────┐
│  internal/mcpclient (github.com/modelcontextprotocol/go-sdk/mcp)     │
│  • Transport A (Default): StreamableClientTransport (HTTP/HTTPS)     │
│  • Transport B (Power-user): CommandTransport (local stdio binary)   │
└──────────────────────────────────────────────────────────────────────┘
```

### 3.2 Streaming & Multi-Turn Contract over Wails v2

Keep `AskAssistant(prompt)` working (or deprecate cleanly) while introducing a streaming turn lifecycle modeled on the existing `db_progress` pattern (`internal/app/app.go:497–509`):

- **IPC methods:** `StartAssistantTurn(sessionID, prompt string) (turnID string, err error)`, `CancelAssistantTurn(turnID string)`, `ResetAssistantSession(sessionID string)`.
- **Wails Event (`assistant_stream`):**
  ```go
  type AssistantStreamEvent struct {
      SessionID string         `json:"session_id"`
      TurnID    string         `json:"turn_id"`
      Kind      string         `json:"kind"` // "delta" | "tool_start" | "tool_done" | "citations" | "done" | "error"
      Text      string         `json:"text,omitempty"`
      ToolName  string         `json:"tool_name,omitempty"`
      ToolSource string        `json:"tool_source,omitempty"` // "local" | "candir"
      Citations []db.WordEntry `json:"citations,omitempty"`
      Error     string         `json:"error,omitempty"`
  }
  ```
- **Local Lexicon Tools (`local__*`):** Expose read-only SQLite tools directly from `internal/db`:
  - `local__search_fts(query, lang?, speech?, limit?)`
  - `local__search_vector(query, limit?)` *(when vector index + API key are available)*
  - `local__get_entry(page_id)` *(returns full derivations, cognates, refs, and child words — far richer than current 5-entry flat notes)*
  - `local__get_concordance(root, page?)` & `local__get_attestations_by_source(source, page?)`
  - Any `db.WordEntry` returned by a `local__*` tool is automatically deduplicated into the turn's `Citations` slice so clickable citation chips in `<eldamo-chat-bar>` stay accurate across multi-step tool calls.
- **Session History Bounds:** Maintain in-memory conversation turns per `sessionID` (capped at a sliding window, e.g., last 12 turns / ~32k chars of tool payloads) with a **New Chat** button in `<eldamo-chat-bar>`. No chat logs are persisted unless explicitly added later.

### 3.3 `candir` MCP Transport Choice: Streamable HTTP vs. Stdio

Because `eldamo-server` (`candir`) could not be inspected inside this sandbox, `internal/mcpclient` should abstract transport selection via config while recommending **Streamable HTTP as the primary path**:

| Transport | `go-sdk` Type | Best For | Trade-offs in a Desktop App |
| :--- | :--- | :--- | :--- |
| **Streamable HTTP** *(Primary / Recommended)* | `&mcp.StreamableClientTransport{Endpoint: url, HTTPClient: hc}` | Connecting to a local daemon (`http://127.0.0.1:<port>/mcp`) or hosted `candir` server (`https://...`). | **Cleanest desktop UX:** No child-process lifecycle, no macOS App Sandbox / notarization issues, works identically across macOS/Windows/Linux, supports Bearer token headers. Requires `candir` to expose Streamable HTTP. |
| **Stdio** *(Secondary / Power-user)* | `&mcp.CommandTransport{Command: exec.CommandContext(ctx, binPath, args...)}` | Local `candir` CLI binary on the user's machine with no HTTP listener. | Zero open ports; easy local dev. **Desktop hazards:** User must supply/install the binary; orphaned subprocess risk if not torn down in `App.Shutdown()`; GUI apps on macOS don't inherit shell `PATH` (must accept absolute path). |

### 3.4 Security, Consent & Offline-First Guardrails

1. **Strict Default-OFF Boundary:** `mcp_enabled` defaults to `false` and is disabled whenever `ai_enabled == false`. On `App.Startup()`, **no MCP connection is opened and no subprocess is spawned**. Connections open lazily on first assistant turn (or explicit **Test Connection** click in Settings) and close cleanly in `App.Shutdown()`.
2. **Endpoint & Process Validation:**
   - **Streamable HTTP:** Reject non-HTTPS URLs *except* explicit loopback hosts (`localhost`, `127.0.0.1`, `[::1]`). Store optional Bearer auth tokens in `getConfigDir()` with `0600` permissions (matching `gemini.key` at `internal/app/app.go:1005–1011`).
   - **Stdio:** Execute via `exec.CommandContext(ctx, binaryPath, args...)` with **no shell wrapper** (`sh -c` forbidden), validate the executable exists and is not a directory, and pass a minimal scrubbed environment.
3. **Tool Namespacing & Trust Policy:**
   - Prefix all remote tools as `candir__<name>` so an external MCP server can **never shadow or hijack** `local__*` lexicon tools.
   - Inspect MCP `ToolAnnotations` (`ReadOnlyHint`, `DestructiveHint`, `OpenWorldHint`):
     - Default policy: **Prompt before executing** any `candir__*` tool (or allow auto-running read-only tools only if the user checks *"Auto-approve read-only `candir` tools"* in Settings).
     - Show every tool invocation transparently in `<eldamo-chat-bar>` (`tool_start` / `tool_done` badges).
   - Enforce hard safety ceilings: max **5 tool-call rounds** per turn, **15s timeout** per MCP `CallTool`, and **16 KiB truncation** on tool text output before feeding back to Gemini (guards against prompt bloat and indirect prompt injection).
4. **Guaranteed Offline Fallback:**
   - If `candir` fails to connect or times out mid-turn: emit an `app_notification` (`warning`), drop `candir__*` tools for that turn, and complete the answer using `local__*` SQLite tools.
   - If Gemini is unreachable, no API key is configured, or `ai_enabled == false`: short-circuit directly to the existing deterministic offline FTS5 fallback response (zero network calls, zero error dead-ends).

---

## 4. Suggested Follow-Up Work Breakdown (Beads Tasks for `v0.2.x` / `v0.3.0`)

1. **`assistant-core` (`v0.2.x`, P1):** Add `google.golang.org/genai` to `go.mod`, create `internal/assistant` with a `Provider` interface + `geminiProvider`, and verify binary size delta via `make build-app`.
2. **`assistant-streaming` (`v0.2.x`, P1):** Implement `StartAssistantTurn` / `CancelAssistantTurn` / `ResetAssistantSession` with Wails `assistant_stream` events, multi-turn session memory, and streaming UI + Stop button + New Chat button in `<eldamo-chat-bar>` (`frontend/src/components/chat-bar.ts`).
3. **`assistant-local-tools` (`v0.2.x`, P1):** Wire read-only `local__*` SQLite tools (`search_fts`, `search_vector`, `get_entry`, `get_concordance`, `get_attestations_by_source`) into the `genai` tool loop with automatic citation deduplication and unit tests in `internal/assistant/`.
4. **`candir-contract-verify` (`v0.3.0`, P2):** Inspect `~/projects/eldamo-server` (`candir`) to confirm supported transport (Streamable HTTP endpoint path vs. stdio flags), auth scheme, and exported tool schemas/annotations.
5. **`mcp-client-core` (`v0.3.0`, P2):** Add `github.com/modelcontextprotocol/go-sdk` and build `internal/mcpclient` supporting `StreamableClientTransport` and `CommandTransport`, lazy connect/teardown on `App.Shutdown()`, `candir__` namespacing, timeouts, and offline fallback.
6. **`mcp-settings-consent-ui` (`v0.3.0`, P2):** Add an opt-in **External Tools (MCP / `candir`)** card under Settings → AI (`frontend/src/components/settings-view.ts`) with Enable toggle, transport selector, **Test Connection** tool-list preview, and per-tool / read-only consent controls in `<eldamo-chat-bar>`.
7. **`embeddings-sdk-cleanup` (`v0.3.0`, P3):** Migrate `generateSingleEmbedding` (`internal/app/app.go:472`) and `cmd/builder` to `genai.Client.Models.EmbedContent` (`BackendGeminiAPI` + `BackendVertexAI`) to remove duplicate raw `net/http` embedding retry code.
