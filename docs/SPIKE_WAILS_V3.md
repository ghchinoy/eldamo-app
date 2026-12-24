# Spike: Wails v3 (`v3.2.0`) vs. Wails v2 (`v2.17.x`) Upgrade Evaluation

**Task:** `eldamo-app-44b`  
**Date:** 2026-12-24  
**Current Stack:** Go `1.27.5`, Wails `v2.17.1` (`go.mod`) / CLI `v2.17.4` (`release.yml`), SQLite (`mattn/go-sqlite3`) + `sqlite-vec` (CGO), Lit 3 + `@ghchinoy/lustrous-lit`

---

## 1. Executive Recommendation

**Verdict: HOLD for `v0.3.0` (stay on Wails `v2.17.4`), PLAN isolated migration to Wails `v3.2+` for `v0.4.0`.**

- **Upstream status (verified via GitHub Releases):** Wails v3 reached stable **General Availability (`v3.0.0`) on 2026-10-26**, followed by `v3.1.0` (2026-11-01) and **`v3.2.0` (2026-12-23)**. Wails v3 is no longer alpha/beta — it is now the active GA release line, while Wails v2 (`v2.17.1`–`v2.17.4`) remains in active security-maintenance mode.
- **Why HOLD for `v0.3.0`:**
  1. Wails `v2.17.x` has **zero blockers** for `v0.3.0` (`google.golang.org/genai` token streaming over `runtime.EventsEmit` + opt-in `candir` MCP client).
  2. Our 3-OS release pipeline (macOS Developer ID signing + `.app` stapled notarization + DMG, Windows MinGW CGO + SQLite amalgamation + NSIS, Linux `webkit2_41`) is proven green on `v0.1.5` and `v0.2.0`. Rewriting `release.yml` for `wails3` alongside `v0.3.0` AI/MCP changes introduces avoidable release risk.
  3. **Quick win now:** Align `go.mod` (`v2.17.1`) with the CI CLI (`v2.17.4`) in a 1-line patch.
- **Why GO for `v0.4.0` (dedicated milestone):**
  1. Eldamo Desktop's Go + TypeScript Wails surface is unusually compact (only 4 files, 7 runtime calls).
  2. Wails `v3.2+` unlocks high-value desktop features that fit Eldamo's roadmap: **multi-window support** (pop-out Tengwar Transliterator, detached Etymology Graph window, or menu-bar quick-lookup popover), **macOS native backdrop vibrancy (`NSVisualEffectMaterialSidebar`)**, **native `*slog.Logger` integration** (removing our `WailsLogger` adapter), and **unified cross-platform application menus** (`UseApplicationMenu: true` on Windows/Linux).

---

## 2. Side-by-Side Comparison

| Dimension | Wails `v2.17.x` (Current) | Wails `v3.2.0` (GA) | Impact on Eldamo Desktop |
|---|---|---|---|
| **Release Maturity** | Stable maintenance (`v2.17.4`, security-patched incl. Linux iframe IPC fix `GHSA-r5j2-ghh9-2jqw`) | Stable GA (`v3.0.0` Oct 2026 → `v3.2.0` Dec 2026; Go `1.26+` required) | Both are production-safe; v3 is where all new desktop/OS work happens |
| **App & Service Model** | Single `wails.Run(&options.App{...})` + `ctx` stored on `*App` | Explicit `application.New(...)`, `Services`, `app.Window.NewWithOptions(...)` | Cleaner Go code; eliminates `a.ctx` plumbing in `internal/app/app.go` |
| **Multi-Window & Tray** | Single main window only | First-class multi-window + tray-attached popover windows | Enables pop-out Tengwar / Etymology Graph / quick-lookup tray in `v0.4.0` |
| **Native OS Menus** | `menu.NewMenu()` (macOS works well; Windows/Linux menu ergonomics limited) | Unified `app.NewMenu()`, standard roles (`AppMenu`, `EditMenu`, `WindowMenu`), `UseApplicationMenu: true` | Cleaner cross-platform native menus & shortcuts |
| **Logging** | Custom `logger.Logger` interface (`WailsLogger` adapter in `internal/logging`) | Native `*slog.Logger` directly in `application.Options.Logger` | Deletes 15-line `WailsLogger` adapter; seamless `internal/logging` fit |
| **IPC & Events** | `runtime.EventsEmit(ctx, ...)` + `window.go.app.App.*` | `app.Event.Emit(...)` + typed `@wailsio/runtime` & generated bindings | Low effort — all calls are already isolated inside `frontend/src/api.ts` |
| **CGO Requirement** | CGO required (macOS, Linux, Windows MinGW) | Experimental CGO-free macOS/Linux backends (`v3.1.0`), **but Eldamo still needs CGO** | **Neutral** — `mattn/go-sqlite3` (`sqlite_fts5`) + `sqlite-vec` require CGO regardless |
| **macOS Signing / Notarization** | Proven in `release.yml` (`codesign` → `notarytool` → `stapler` → `create-dmg` → DMG sign/notarize) | New `wails3` Taskfile / YAML build & packaging config (`PR #6531`) | Must re-verify `.app` bundle path, stapling before DMG, and `Eldamo-macOS.dmg` filename contract |
| **Windows NSIS + CGO** | Proven in `release.yml` (MinGW + SQLite amalgamation `CGO_CFLAGS` + `wails build -nsis`) | `wails3` NSIS / MSIX Taskfile templates | Must re-verify `CGO_CFLAGS` + `sqlite3.h` + `Eldamo-Windows-installer.exe` contract |
| **Linux WebKit2GTK** | `libwebkit2gtk-4.1-dev` with `-tags "sqlite_fts5,webkit2_41"` | `webkit2gtk-4.1` native default + hicolor icon generation (`v3.2.0`) | Cleaner Linux desktop packaging |

---

## 3. Exact Migration Surface in Eldamo Desktop

Auditing the repository confirms our Wails v2 coupling is tightly localized:

1. **`main.go` (67 lines):** Replace `wails.Run(&options.App{...})` and `menu.NewMenu()` with `application.New(...)`, `application.NewService(application)`, `app.NewMenu()`, and `app.Window.NewWithOptions(...)`. Pass `logBundle.Logger` (`*slog.Logger`) directly.
2. **`internal/app/app.go` (7 runtime call sites):**
   - Replace 6 `runtime.EventsEmit(a.ctx, ...)` calls (`app_notification`, `app_activity`, `db_progress`, `menu_open_about`, `menu_open_config`, `menu_open_notifications`) with `a.wailsApp.Event.Emit(...)`.
   - Replace `runtime.Quit(a.ctx)` with `a.wailsApp.Quit()`.
   - Zero signature changes required across all 24 bound RPC methods (`GetDBInfo`, `SearchFTS`, `SearchVectorQuery`, `AskAssistant`, `GetNotificationHistory`, `ExportDiagnostics`, etc.).
3. **`frontend/src/api.ts` (~40 lines):** Swap `window.go.app.App` / `window.runtime.EventsOn` for generated v3 bindings + `@wailsio/runtime`, retaining the existing web-dev mock fallback for standalone Vite/screenshot runs.
4. **Build & CI (`wails.json`, `Makefile`, `.github/workflows/release.yml`):**
   - Replace `wails.json` with Wails v3 `build/config.yml` + Taskfile (update `cmd/bumpversion/main.go` to target the new config manifest instead of `wails.json`).
   - Update `release.yml` to install `github.com/wailsapp/wails/v3/cmd/wails3@v3.2.x`, preserve `sqlite_fts5` + Windows MinGW/`sqlite3.h` CGO env, preserve `.app`-level stapling before `create-dmg`, and preserve exact public asset filenames (`Eldamo-macOS.dmg`, `Eldamo-Windows-installer.exe`, `Eldamo-Linux.tar.gz`) required by `mithlond-web`.

**Estimated Effort:** ~1 day for Go + TypeScript code migration, ~1–2 days for CI 3-OS packaging, macOS notarization verification, and Windows/Linux smoke testing.

---

## 4. Recommended Phased Plan

1. **Immediate (optional hygiene before `v0.3.0`):** Bump `github.com/wailsapp/wails/v2` in `go.mod` from `v2.17.1` → `v2.17.4` so Go module and CI CLI versions match identically.
2. **`v0.3.0` (stay on Wails `v2.17.4`):** Ship `eldamo-app-6kt` (Streaming Lexicon Assistant via `google.golang.org/genai` + opt-in `candir` MCP client) without taking on desktop-shell CI risk at the same time.
3. **`v0.4.0` (dedicated Wails v3 milestone):** Migrate to Wails `v3.2+` and pair the upgrade with user-visible desktop wins that only v3 makes clean:
   - Native macOS translucent sidebar backdrop (`MacBackdropTranslucent` / `NSVisualEffectMaterialSidebar`)
   - Multi-window pop-out support (e.g., detached Etymology Graph from `eldamo-app-j3v.5` or floating Tengwar Transliterator)
   - Cross-platform native application menus and direct `*slog.Logger` wiring
