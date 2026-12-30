<!-- headroom:rtk-instructions -->
# RTK (Rust Token Killer) - Token-Optimized Commands

When running shell commands, **always prefix with `rtk`**. This reduces context
usage by 60-90% with zero behavior change. If rtk has no filter for a command,
it passes through unchanged — so it is always safe to use.

## Key Commands
```bash
# Git (59-80% savings)
rtk git status          rtk git diff            rtk git log

# Files & Search (60-75% savings)
rtk ls <path>           rtk read <file>         rtk grep <pattern>
rtk find <pattern>      rtk diff <file>

# Test (90-99% savings) — shows failures only
rtk pytest tests/       rtk cargo test          rtk test <cmd>

# Build & Lint (80-90% savings) — shows errors only
rtk tsc                 rtk lint                rtk cargo build
rtk prettier --check    rtk mypy                rtk ruff check

# Analysis (70-90% savings)
rtk err <cmd>           rtk log <file>          rtk json <file>
rtk summary <cmd>       rtk deps                rtk env

# GitHub (26-87% savings)
rtk gh pr view <n>      rtk gh run list         rtk gh issue list

# Infrastructure (85% savings)
rtk docker ps           rtk kubectl get         rtk docker logs <c>

# Package managers (70-90% savings)
rtk pip list            rtk pnpm install        rtk npm run <script>
```

## Rules
- In command chains, prefix each segment: `rtk git add . && rtk git commit -m "msg"`
- For debugging, use raw command without rtk prefix
- `rtk proxy <cmd>` runs command without filtering but tracks usage
<!-- /headroom:rtk-instructions -->


<!-- BEGIN BEADS INTEGRATION v:1 profile:full hash:f2c52d34 -->
## Issue Tracking with bd (beads)

**IMPORTANT**: This project uses **bd (beads)** for ALL issue tracking. Do NOT use markdown TODOs, task lists, or other tracking methods.

### Why bd?

- Dependency-aware: Track blockers and relationships between issues
- Git-friendly: Dolt-powered version control with native sync
- Agent-optimized: JSON output, ready work detection, discovered-from links
- Prevents duplicate tracking systems and confusion

### Quick Start

**Check for ready work:**

```bash
bd ready --json
```

**Create new issues:**

```bash
bd create "Issue title" --description="Detailed context" -t bug|feature|task -p 0-4 --json
bd create "Issue title" --description="What this issue is about" -p 1 --deps discovered-from:bd-123 --json
```

**Claim and update:**

```bash
bd update <id> --claim --json
bd update bd-42 --priority 1 --json
```

**Complete work:**

```bash
bd close bd-42 --reason "Completed" --json
```

### Issue Types

- `bug` - Something broken
- `feature` - New functionality
- `task` - Work item (tests, docs, refactoring)
- `epic` - Large feature with subtasks
- `chore` - Maintenance (dependencies, tooling)

### Priorities

- `0` - Critical (security, data loss, broken builds)
- `1` - High (major features, important bugs)
- `2` - Medium (default, nice-to-have)
- `3` - Low (polish, optimization)
- `4` - Backlog (future ideas)

### Workflow for AI Agents

1. **Check ready work**: `bd ready` shows unblocked issues
2. **Claim your task atomically**: `bd update <id> --claim`
3. **Work on it**: Implement, test, document
4. **Discover new work?** Create linked issue:
   - `bd create "Found bug" --description="Details about what was found" -p 1 --deps discovered-from:<parent-id>`
5. **Complete**: `bd close <id> --reason "Done"`

### Quality
- Use `--acceptance` and `--design` fields when creating issues
- Use `--validate` to check description completeness

### Lifecycle
- `bd defer <id>` / `bd supersede <id>` for issue management
- `bd stale` / `bd orphans` / `bd lint` for hygiene
- `bd human <id>` to flag for human decisions
- `bd formula list` / `bd mol pour <name>` for structured workflows

### Sync

bd stores issue history in Dolt:

- Each write auto-commits to Dolt history
- Do not treat `.beads/issues.jsonl` as the sync protocol

**Architecture in one line:** issues live in a local Dolt DB; sync uses `refs/dolt/data` on your git remote; `.beads/issues.jsonl` is a passive export. See https://github.com/gastownhall/beads/blob/main/docs/SYNC_CONCEPTS.md for details and anti-patterns.

### Important Rules

- ✅ Use bd for ALL task tracking
- ✅ Always use `--json` flag for programmatic use
- ✅ Link discovered work with `discovered-from` dependencies
- ✅ Check `bd ready` before asking "what should I work on?"
- ❌ Do NOT create markdown TODO lists
- ❌ Do NOT use external issue trackers
- ❌ Do NOT duplicate tracking systems

For more details, see README.md and docs/QUICKSTART.md.

## Agent Context Profiles

The managed Beads block is task-tracking guidance, not permission to override repository, user, or orchestrator instructions.

- **Conservative (default)**: Use `bd` for task tracking. Do not run git commits, git pushes, or Dolt remote sync unless explicitly asked. At handoff, report changed files, validation, and suggested next commands.
- **Minimal**: Keep tool instruction files as pointers to `bd prime`; use the same conservative git policy unless active instructions say otherwise.
- **Team-maintainer**: Only when the repository explicitly opts in, agents may close beads, run quality gates, commit, and push as part of session close. A current "do not commit" or "do not push" instruction still wins.

## Session Completion

This protocol applies when ending a Beads implementation workflow. It is subordinate to explicit user, repository, and orchestrator instructions.

1. **File issues for remaining work** - Create beads for anything that needs follow-up
2. **Run quality gates** (if code changed) - Tests, linters, builds
3. **Update issue status** - Close finished work, update in-progress items
4. **Handle git/sync by active profile**:
   ```bash
   # Conservative/minimal/default: report status and proposed commands; wait for approval.
   git status

   # Team-maintainer opt-in only, unless current instructions forbid it:
   git pull --rebase
   git push
   git status
   ```
5. **Hand off** - Summarize changes, validation, issue status, and any blocked sync/commit/push step

**Critical rules:**
- Explicit user or orchestrator instructions override this Beads block.
- Do not commit or push without clear authority from the active profile or the current user request.
- If a required sync or push is blocked, stop and report the exact command and error.

<!-- END BEADS INTEGRATION -->

## Project Architecture & Engineering Lessons

### Native OS Menu (Wails v2)
- Custom menu bar configured in `main.go` using `menu.NewMenu()`.
- Top-level submenus: Application Menu ("Mithlond Reader"), `menu.EditMenu()`, `menu.WindowMenu()`.
- Menu item clicks dispatch Go runtime events (`menu_open_about`, `menu_open_config`), which `api.ts` listens for to toggle Lit component modals.
- Version string source of truth is defined in `internal/app/app.go` (`AppVersion = "1.0.0"`) and exposed via Wails `GetAppVersion()`.

### Glaemscribe & Tengwar Transliteration
- **Charset Encoding**: Always use `tengwar_guni_*` (Glaemunicode Private-Use-Area) charsets for Glaemscribe transcription in this app. The old Dan Smith (`tengwar_ds_*`) charsets map glyphs onto ASCII characters (0x20-0x7E) which cause garbled text with the vendored web fonts.
- **Web Fonts**: Embedded `@font-face` definitions for Tengwar Annatar, Eldamar, and Parmaite live in `frontend/src/styles/tengwar-styles.ts`.
- **Lit Shadow DOM**: Because Lit components use Shadow DOM encapsulation by default, document-level CSS rules (like `.tengwar-text`) do not cross shadow boundaries. Always import `tengwarStyles` from `../styles/tengwar-styles` and include it in `static styles = [tengwarStyles, css`...`]` for any component rendering Tengwar glyphs (`result-card`, `entry-detail-modal`, `transliterator-bar`).
- **Header Navigation**: When extending `viewMode` in `header.ts` and `eldamo-app.ts`, ensure header bar render conditionals use explicit mode checks (`this.viewMode === "concordance" ? ... : ""`) rather than an unconditional `else` fallback, to avoid leaking header controls across tabs.

### Release & Version Management
- **Never hand-edit version strings.** The version appears in 7 files/9 occurrences (`internal/app/app.go`, `wails.json`, `frontend/package.json`, `frontend/src/api.ts`, `frontend/src/components/about-modal.ts` x2, `frontend/src/components/status-footer.ts` x2, `build/windows/msix/AppxManifest.xml`). Always use `make bump-version VERSION=0.x.x` (built via `cmd/bumpversion`), which updates all of them atomically and validates consistency.
- Full release process is documented in `docs/DEVELOPER_GUIDE.md` §6 — follow it exactly (bump → changelog → check → tag → push → CI builds GitHub Releases + MSIX artifact → upload MSIX to Microsoft Partner Center `9P1261DZB278`).
- **Release asset filenames are a public contract.** `mithlond-web`'s download landing page (`~/projects/mithlond-web/public/apps/eldamo-desktop/index.html`) hardcodes the exact asset names `Eldamo-macOS.dmg`, `Eldamo-Windows-installer.exe`, `Eldamo-Linux.tar.gz`. If you rename release assets in `.github/workflows/release.yml`, you MUST update that page too, or its download buttons will silently 404.

### macOS Notarization Gotcha
- The notarization ticket must be stapled to the **`.app` bundle itself** (`xcrun stapler staple "build/bin/Mithlond Reader for Eldamo.app"`) **before** packaging into a DMG — not just stapled to the DMG. Stapling only the DMG leaves the extracted `.app` (once dragged to `/Applications`) without an embedded ticket, forcing Gatekeeper to verify online; any network hiccup then surfaces as a misleading "app is damaged" error instead of a clear offline-verification message.

### Windows Microsoft Store (MSIX)
- **Live Store Identity:** Product ID `9P1261DZB278` (`https://apps.microsoft.com/detail/9P1261DZB278`, `winget install 9P1261DZB278`), Package Identity `BespokeLabs.MithlondReaderforEldamo`, Publisher `CN=53FF8034-B804-493E-B686-A597566B542D` (`Bespoke Labs`).
- **4-Part Version Contract:** `build/windows/msix/AppxManifest.xml` MUST always end in `.0` (`X.Y.Z.0` — Partner Center reserves the 4th segment). `make bump-version` updates it automatically.
- **Keep MSIX as a Workflow Artifact, Not a Public Release Asset:** `.github/workflows/build-windows-msix.yml` builds an unsigned `MithlondReaderForEldamo-x64.msix` via `MakeAppx.exe` and uploads it as a GitHub Actions artifact for Partner Center (where Microsoft signs it). Do not attach the unsigned `.msix` to public GitHub Releases, as Windows blocks double-click sideloading of unsigned MSIX packages.
- **Icon Asset Naming:** Keep exact base filenames (`StoreLogo.png`, `Square44x44Logo.png`, `Square150x150Logo.png`) in `build/windows/msix/Assets/` so `MakeAppx.exe` packs cleanly without needing `makepri.exe` PRI generation.

### SQLite & Vector Engine (Pure Go)
- The app uses pure-Go `modernc.org/sqlite` + `modernc.org/sqlite/vec` (`sql.Open("sqlite", ...)`). FTS5 and `sqlite-vec` (`vec0`) are built in with zero CGO or `-tags sqlite_fts5` required.
- Windows CI (`release.yml`) builds with `CGO_ENABLED=0` and only needs NSIS (`choco install nsis`) — no MinGW or SQLite amalgamation headers.
- When passing SQLite URI query parameters like `?mode=ro` to `modernc.org/sqlite`, always use the `file:` URI prefix with forward slashes (`"file:" + filepath.ToSlash(path) + "?mode=ro"`).

### Eldamo Dataset Sync, Impact Triage & Manifest
- **Upstream Version Tag**: The upstream dataset's version lives in the **`<word-data version="X">`** root tag (e.g. `0.8.14`), not a hypothetical `<eldamo>` tag. `cmd/builder`'s `parseXML` and `checkDatasetUpdate` both parse this correctly now — don't reintroduce the old `<eldamo` search pattern.
- **Always Dry-Run Before Syncing**: Before running `make sync-db` on an upstream `pfstrack/eldamo` XML update, run `make fetch-xml && make build-db-dry-run` to review the **Upstream Impact Report** (12-table row deltas, sample added/modified/removed headwords, and **Schema Drift Check**).
- **Schema Drift Triage**: `cmd/builder/impact.go` tracks expected direct child tags of `<word>` in `knownWordChildTags`. If `-dry-run` warns about a new XML tag or undeclared language code, check whether `cmd/builder/main.go` needs parser support before adding it to `knownWordChildTags`.
- **Dataset Manifest Contract**: `make package-db-release` emits `dist/dataset-manifest.json` via `cmd/builder -write-manifest`. Always upload all three files to `dataset-latest` (`dist/eldamo-db.zip`, `dist/eldamo-db-fts.zip`, `dist/dataset-manifest.json`) — the in-app **About → Check for Updates** button (`internal/app/updates.go`) reads `dataset-manifest.json` directly.

### Terminology
- Use **"Lexicon Grounded AI"** in user-facing copy, never "RAG" (meaningless jargon to the target audience of Tolkien linguistics enthusiasts).

