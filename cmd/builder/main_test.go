package main

import (
	"database/sql"
	"path/filepath"
	"testing"

	sqlite_vec "github.com/asg017/sqlite-vec-go-bindings/cgo"
	_ "github.com/mattn/go-sqlite3"
)

func createTestSeedDB(t *testing.T, model string, entries map[int64]string, withVectors bool) string {
	t.Helper()
	dbPath := filepath.Join(t.TempDir(), "seed.db")
	sqlite_vec.Auto()
	db, err := sql.Open("sqlite3", dbPath)
	if err != nil {
		t.Fatalf("sql.Open(%q) failed: %v", dbPath, err)
	}
	defer func() { _ = db.Close() }()

	schema := `
		CREATE TABLE meta (key TEXT PRIMARY KEY, value TEXT NOT NULL);
		CREATE TABLE words (page_id INTEGER PRIMARY KEY, search_document TEXT);
		CREATE VIRTUAL TABLE word_vectors USING vec0(page_id INTEGER PRIMARY KEY, embedding float[768]);
	`
	if _, err := db.Exec(schema); err != nil {
		t.Fatalf("db.Exec(schema) failed: %v", err)
	}
	if model != "" {
		if _, err := db.Exec("INSERT INTO meta(key, value) VALUES ('embedding_model', ?)", model); err != nil {
			t.Fatalf("insert meta failed: %v", err)
		}
	}

	vec := make([]float32, embeddingDimensions)
	vec[0] = 0.25
	vec[embeddingDimensions-1] = 0.75
	raw := serializeFloat32(vec)

	for pid, doc := range entries {
		if _, err := db.Exec("INSERT INTO words(page_id, search_document) VALUES (?, ?)", pid, doc); err != nil {
			t.Fatalf("insert word %d failed: %v", pid, err)
		}
		if withVectors {
			if _, err := db.Exec("INSERT INTO word_vectors(page_id, embedding) VALUES (?, ?)", pid, raw); err != nil {
				t.Fatalf("insert vector %d failed: %v", pid, err)
			}
		}
	}
	return dbPath
}

func TestLoadSeedEmbeddings_MatchingModel(t *testing.T) {
	seedPath := createTestSeedDB(t, defaultEmbeddingModel, map[int64]string{
		1: "title: elen (q) | text: n — star.",
		2: "title: calë (q) | text: n — light.",
	}, true)

	seedVectors, prevDocs, seedModel, err := loadSeedEmbeddings(seedPath, defaultEmbeddingModel)
	if err != nil {
		t.Fatalf("loadSeedEmbeddings(%q, %q) returned error: %v", seedPath, defaultEmbeddingModel, err)
	}
	if seedModel != defaultEmbeddingModel {
		t.Errorf("loadSeedEmbeddings(%q, %q) seedModel = %q, want %q", seedPath, defaultEmbeddingModel, seedModel, defaultEmbeddingModel)
	}
	if len(prevDocs) != 2 {
		t.Errorf("loadSeedEmbeddings(%q, %q) len(prevDocs) = %d, want 2", seedPath, defaultEmbeddingModel, len(prevDocs))
	}
	if len(seedVectors) != 2 {
		t.Fatalf("loadSeedEmbeddings(%q, %q) len(seedVectors) = %d, want 2", seedPath, defaultEmbeddingModel, len(seedVectors))
	}
	vec := seedVectors["title: elen (q) | text: n — star."]
	if len(vec) != embeddingDimensions || vec[0] != 0.25 || vec[embeddingDimensions-1] != 0.75 {
		t.Errorf("deserialized vector = (len=%d, first=%v, last=%v), want (len=%d, 0.25, 0.75)",
			len(vec), vec[0], vec[len(vec)-1], embeddingDimensions)
	}
}

func TestLoadSeedEmbeddings_ModelMismatchSkipsVectors(t *testing.T) {
	seedPath := createTestSeedDB(t, "text-embedding-004", map[int64]string{
		1: "title: elen (q) | text: n — star.",
	}, true)

	seedVectors, prevDocs, seedModel, err := loadSeedEmbeddings(seedPath, defaultEmbeddingModel)
	if err != nil {
		t.Fatalf("loadSeedEmbeddings(%q, %q) returned error: %v", seedPath, defaultEmbeddingModel, err)
	}
	if seedModel != "text-embedding-004" {
		t.Errorf("seedModel = %q, want %q", seedModel, "text-embedding-004")
	}
	if len(prevDocs) != 1 {
		t.Errorf("len(prevDocs) = %d, want 1 (diff still works across model switches)", len(prevDocs))
	}
	if len(seedVectors) != 0 {
		t.Errorf("len(seedVectors) = %d, want 0 when embedding model differs", len(seedVectors))
	}
}

func TestComputeDatasetDiff(t *testing.T) {
	prevDocs := map[int64]string{
		1: "doc-unchanged",
		2: "doc-old",
		3: "doc-removed",
	}
	seedVectors := map[string][]float32{
		"doc-unchanged": make([]float32, embeddingDimensions),
	}
	words := []Word{
		{PageID: 1, SearchDocument: "doc-unchanged"},
		{PageID: 2, SearchDocument: "doc-updated"},
		{PageID: 4, SearchDocument: "doc-new"},
	}

	got := computeDatasetDiff(words, prevDocs, seedVectors)
	if got.TotalWords != 3 || got.Added != 1 || got.Modified != 1 || got.Removed != 1 || got.Unchanged != 1 || got.CachedVectors != 1 || got.NeedsEmbedding != 2 {
		t.Errorf("computeDatasetDiff(...) = %+v, want {TotalWords:3 Added:1 Modified:1 Removed:1 Unchanged:1 CachedVectors:1 NeedsEmbedding:2}", got)
	}
}
