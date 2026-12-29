# Eldamo App Makefile
# Configurable variables via environment or command-line arguments

ELDAMO_XML_URL     ?= https://raw.githubusercontent.com/pfstrack/eldamo/master/src/data/eldamo-data.xml
ELDAMO_XML_PATH    ?= data/eldamo-data.xml
ELDAMO_DB_PATH     ?= dist/eldamo.db
ELDAMO_FTS_DB_PATH ?= dist/eldamo-fts.db
DB_VARIANT         ?= vectors
DB_RELEASE_REPO    ?= ghchinoy/eldamo-app
DB_RELEASE_TAG     ?= dataset-latest
WAILS                ?= $(HOME)/go/bin/wails
GO_TAGS              ?=
MACOS_SIGN_ID        ?= Developer ID Application: Hussain Chinoy (RXEF4MXK8Y)
MACOS_NOTARY_PROFILE ?= AC_NOTARY_PROFILE

.PHONY: help fetch-xml fetch-db check-dataset-update bump-version build-db-fts build-db build-db-vertex build-db-dry-run sync-db build-frontend build-app build-app-universal release-macos package-db-release package-db-fts-release check eval dev clean

help:
	@echo "Eldamo App Build System"
	@echo ""
	@echo "Configurable Environment Variables:"
	@echo "  ELDAMO_XML_URL   - URL to download eldamo-data.xml (Default: upstream pfstrack/eldamo master)"
	@echo "  ELDAMO_XML_PATH  - Path to eldamo-data.xml (Default: data/eldamo-data.xml)"
	@echo "  ELDAMO_DB_PATH   - Output SQLite database path (Default: dist/eldamo.db)"
	@echo "  DB_VARIANT       - Variant for 'make fetch-db': vectors (default) or fts (compact non-AI)"
	@echo "  DB_RELEASE_TAG   - GitHub release tag for 'make fetch-db' (Default: dataset-latest, falls back to latest)"
	@echo "  GEMINI_API_KEY   - Google Gemini API key for generating 768-dim embeddings"
	@echo "  VERTEX           - Set VERTEX=1 with 'make sync-db' to use Google Cloud Vertex AI ADC"
	@echo "  VERSION          - Target version for 'make bump-version VERSION=0.x.x'"
	@echo ""
	@echo "Available Targets:"
	@echo "  make fetch-db             Download prebuilt DB from GitHub Releases (no API key needed; DB_VARIANT=fts|vectors)"
	@echo "  make fetch-xml            Download eldamo-data.xml from ELDAMO_XML_URL to ELDAMO_XML_PATH"
	@echo "  make check-dataset-update Check pfstrack/eldamo master for dataset updates vs active database"
	@echo "  make build-db-dry-run     Preview 12-table impact report, schema drift & embedding API calls without writing DB"
	@echo "  make build-db-fts         Build SQLite database with structured dictionary & FTS5 (100% offline, non-AI)"
	@echo "  make build-db             Build incremental vector DB with Gemini Embedding 2 (seeds from prior DB)"
	@echo "  make build-db-vertex      Build incremental vector DB using Vertex AI ADC (seeds from prior DB)"
	@echo "  make sync-db              End-to-end maintainer sync: fetch XML -> FTS & Vector DBs -> eval -> zips + manifest"
	@echo "  make package-db-release   Zip dist/eldamo.db & emit dist/dataset-manifest.json for release upload"
	@echo "  make package-db-fts-release Build & zip compact non-AI FTS DB into dist/eldamo-db-fts.zip"
	@echo "  make bump-version         Bump version string across all project files (VERSION=0.x.x)"
	@echo "  make eval                 Run search quality benchmark against active SQLite database (Go Engine)"
	@echo "  make build-frontend       Build Vite + Lit Web Components bundle"
	@echo "  make build-app            Compile Wails Go desktop binary"
	@echo "  make build-app-universal  Compile macOS Universal (x86_64 + arm64) Wails bundle"
	@echo "  make release-macos        Build, sign, notarize, package & quarantine-check Eldamo-macOS.dmg locally"
	@echo "  make check                Run type-checking and Go compilation verifications"
	@echo "  make dev                  Launch application in Wails live development mode"
	@echo "  make clean                Clean build artifacts and temporary data"

# 0. Version Bump Tool
bump-version:
	@if [ -z "$(VERSION)" ]; then echo "Usage: make bump-version VERSION=0.x.x"; exit 1; fi
	@go run ./cmd/bumpversion -version $(VERSION)

# 1. Download XML Dataset
fetch-xml:
	@mkdir -p $(dir $(ELDAMO_XML_PATH))
	@echo "Downloading Eldamo XML from $(ELDAMO_XML_URL) -> $(ELDAMO_XML_PATH)..."
	@curl -fsSL "$(ELDAMO_XML_URL)" -o "$(ELDAMO_XML_PATH).tmp" && mv "$(ELDAMO_XML_PATH).tmp" "$(ELDAMO_XML_PATH)"
	@echo "✓ Download complete. File size: $$(du -h $(ELDAMO_XML_PATH) | cut -f1)"

# 1a. Download Prebuilt Database from GitHub Releases (no API key or rebuild required)
fetch-db:
	@mkdir -p $(dir $(ELDAMO_DB_PATH))
	@ASSET="eldamo-db.zip"; \
	if [ "$(DB_VARIANT)" = "fts" ]; then ASSET="eldamo-db-fts.zip"; fi; \
	TMP_ZIP="$(ELDAMO_DB_PATH).download.zip"; \
	PRIMARY_URL="https://github.com/$(DB_RELEASE_REPO)/releases/download/$(DB_RELEASE_TAG)/$$ASSET"; \
	FALLBACK_URL="https://github.com/$(DB_RELEASE_REPO)/releases/latest/download/$$ASSET"; \
	echo "Fetching $$ASSET (variant=$(DB_VARIANT)) -> $(ELDAMO_DB_PATH)..."; \
	if ! curl -fsSL "$$PRIMARY_URL" -o "$$TMP_ZIP" 2>/dev/null; then \
		echo "Tag $(DB_RELEASE_TAG) not found for $$ASSET, falling back to latest release..."; \
		curl -fsSL "$$FALLBACK_URL" -o "$$TMP_ZIP"; \
	fi; \
	TMP_DIR="$$(mktemp -d)"; \
	unzip -o -q "$$TMP_ZIP" -d "$$TMP_DIR"; \
	DB_FILE="$$(find "$$TMP_DIR" -maxdepth 2 -name '*.db' | head -n 1)"; \
	if [ -z "$$DB_FILE" ]; then rm -rf "$$TMP_DIR" "$$TMP_ZIP"; echo "Error: no .db file found in $$ASSET"; exit 1; fi; \
	mv "$$DB_FILE" "$(ELDAMO_DB_PATH)"; \
	rm -rf "$$TMP_DIR" "$$TMP_ZIP"; \
	echo "✓ Installed $(ELDAMO_DB_PATH) ($$(du -h $(ELDAMO_DB_PATH) | cut -f1))"

# 1b. Check for Dataset Updates
check-dataset-update:
	@ELDAMO_DB_PATH="$(ELDAMO_DB_PATH)" go run $(GO_TAGS) ./cmd/builder -check-update

# 2a. Dry-Run Diff Preview
build-db-dry-run:
	@if [ ! -f "$(ELDAMO_XML_PATH)" ]; then $(MAKE) fetch-xml; fi
	@ELDAMO_XML_PATH="$(ELDAMO_XML_PATH)" ELDAMO_DB_PATH="$(ELDAMO_DB_PATH)" go run $(GO_TAGS) ./cmd/builder -dry-run

# 2. Build SQLite DB (FTS5 / Structured only — 100% offline, non-AI)
build-db-fts:
	@if [ ! -f "$(ELDAMO_XML_PATH)" ]; then $(MAKE) fetch-xml; fi
	@echo "Building structured + FTS5 database (100% offline, non-AI)..."
	@ELDAMO_XML_PATH="$(ELDAMO_XML_PATH)" ELDAMO_DB_PATH="$(ELDAMO_DB_PATH)" go run $(GO_TAGS) ./cmd/builder

# 3. Build SQLite DB (Incremental 768-dim Gemini Vector Index seeded from prior DB)
build-db:
	@if [ ! -f "$(ELDAMO_XML_PATH)" ]; then $(MAKE) fetch-xml; fi
	@echo "Building incremental vector database with Gemini Embedding 2..."
	@ELDAMO_XML_PATH="$(ELDAMO_XML_PATH)" ELDAMO_DB_PATH="$(ELDAMO_DB_PATH)" go run $(GO_TAGS) ./cmd/builder -vectors

# 3b. Build SQLite DB using Google Cloud Vertex AI ADC (gemini-embedding-2)
build-db-vertex:
	@if [ ! -f "$(ELDAMO_XML_PATH)" ]; then $(MAKE) fetch-xml; fi
	@echo "Building incremental vector database with Vertex AI (gemini-embedding-2, ADC)..."
	@ELDAMO_XML_PATH="$(ELDAMO_XML_PATH)" ELDAMO_DB_PATH="$(ELDAMO_DB_PATH)" go run $(GO_TAGS) ./cmd/builder -vectors -vertex

# 3c. Unified Maintainer Upstream Sync (fetch XML -> FTS & Vector DBs -> eval -> zip packages)
sync-db: fetch-xml package-db-fts-release
	@if [ "$(VERTEX)" = "1" ]; then \
		$(MAKE) build-db-vertex; \
	else \
		$(MAKE) build-db; \
	fi
	@if [ -f "spike/data/annotated_queries.json" ]; then \
		$(MAKE) eval; \
	else \
		echo "Info: spike/data/annotated_queries.json not present; skipping make eval benchmark."; \
	fi
	@$(MAKE) package-db-release
	@echo ""
	@echo "✓ Upstream dataset sync complete! Packages ready:"
	@echo "  • dist/eldamo-db-fts.zip     (compact 100% offline / non-AI)"
	@echo "  • dist/eldamo-db.zip         (FTS5 + 768-dim Gemini vectors)"
	@echo "  • dist/dataset-manifest.json (metadata for in-app Check for Updates)"
	@echo ""
	@echo "To publish to the rolling dataset-latest release:"
	@echo "  gh release upload $(DB_RELEASE_TAG) dist/eldamo-db.zip dist/eldamo-db-fts.zip dist/dataset-manifest.json --clobber"

# 4. Evaluate Search Quality
eval:
	@ELDAMO_DB_PATH="$(ELDAMO_DB_PATH)" go run $(GO_TAGS) ./cmd/eval

# 5. Build Frontend
build-frontend:
	@echo "Building frontend Web Components bundle..."
	@npm run build --prefix frontend

# 6. Build App (Wails Go Backend)
build-app: build-frontend
	@echo "Compiling Wails Go application..."
	@$(WAILS) build

# 6a. Build macOS Universal App (x86_64 + arm64)
build-app-universal: build-frontend
	@echo "Compiling macOS Universal (x86_64 + arm64) Wails application..."
	@$(WAILS) build -platform darwin/universal
	@lipo -info "build/bin/Eldamo Desktop.app/Contents/MacOS/Eldamo"

# 6a2. Local macOS Signed/Notarized Release & Quarantine Verification (use MACOS_SIGN_ID=- for ad-hoc check)
release-macos:
	@WAILS="$(WAILS)" SIGN_ID="$(MACOS_SIGN_ID)" NOTARY_PROFILE="$(MACOS_NOTARY_PROFILE)" ./scripts/build_and_notarize_macos.sh

# 6b. Package Vector DB Release Asset & Dataset Manifest
package-db-release:
	@if [ ! -f "$(ELDAMO_DB_PATH)" ]; then echo "Error: $(ELDAMO_DB_PATH) not found. Run make build-db first."; exit 1; fi
	@echo "Packaging $(ELDAMO_DB_PATH) -> dist/eldamo-db.zip..."
	@rm -f dist/eldamo-db.zip
	@cd dist && zip -9 eldamo-db.zip eldamo.db
	@go run $(GO_TAGS) ./cmd/builder -db "$(ELDAMO_DB_PATH)" -write-manifest dist/dataset-manifest.json
	@echo "✓ Created dist/eldamo-db.zip ($$(du -h dist/eldamo-db.zip | cut -f1)) & dist/dataset-manifest.json"

# 6c. Build & Package Compact Non-AI FTS-Only DB Release Asset
package-db-fts-release:
	@if [ ! -f "$(ELDAMO_XML_PATH)" ]; then $(MAKE) fetch-xml; fi
	@echo "Building compact non-AI FTS5 database -> $(ELDAMO_FTS_DB_PATH)..."
	@ELDAMO_XML_PATH="$(ELDAMO_XML_PATH)" ELDAMO_DB_PATH="$(ELDAMO_FTS_DB_PATH)" go run $(GO_TAGS) ./cmd/builder
	@TMP_DIR="$$(mktemp -d)"; \
	cp "$(ELDAMO_FTS_DB_PATH)" "$$TMP_DIR/eldamo.db"; \
	rm -f dist/eldamo-db-fts.zip; \
	(cd "$$TMP_DIR" && zip -9 "$(CURDIR)/dist/eldamo-db-fts.zip" eldamo.db); \
	rm -rf "$$TMP_DIR"
	@echo "✓ Created dist/eldamo-db-fts.zip ($$(du -h dist/eldamo-db-fts.zip | cut -f1))"

# 7. Verification / Checks
check: build-frontend
	@echo "Verifying Go compilation..."
	@go build $(GO_TAGS) -o /dev/null .
	@go build $(GO_TAGS) -o /dev/null ./cmd/builder
	@go build $(GO_TAGS) -o /dev/null ./cmd/eval
	@go build -o /dev/null ./cmd/bumpversion

# 8. Dev Mode
dev:
	@echo "Starting Wails dev server..."
	@$(WAILS) dev

# 9. Clean Build Artifacts
clean:
	@rm -rf dist frontend/dist build/bin
	@echo "✓ Cleaned build artifacts."
