package app

import (
	"database/sql"
	"encoding/binary"
	"math"
	"path/filepath"
	"sync/atomic"
	"testing"

	"eldamo-app/internal/db"

	_ "modernc.org/sqlite"
	_ "modernc.org/sqlite/vec"
)

func TestEmbeddingCacheLRUAndNormalization(t *testing.T) {
	c := newEmbeddingCache(2)
	c.Put("  Bright   Star ", []float32{1, 2})
	c.Put("silver light", []float32{3, 4})

	// Hit with different whitespace & casing promotes "bright star" to MRU
	got, ok := c.Get("bright star")
	if !ok || len(got) != 2 || got[0] != 1 || got[1] != 2 {
		t.Fatalf("cache.Get(bright star) = (%v, %v), want ([1 2], true)", got, ok)
	}
	// Mutating returned slice must not mutate cached copy
	got[0] = 999
	got2, _ := c.Get("bright star")
	if got2[0] != 1 {
		t.Fatalf("cached vector mutated via caller slice: got %v", got2)
	}

	// Adding 3rd entry evicts LRU ("silver light"), preserving "bright star"
	c.Put("sunset", []float32{5, 6})
	if c.Len() != 2 {
		t.Fatalf("c.Len() = %d, want 2", c.Len())
	}
	if _, ok := c.Get("silver light"); ok {
		t.Errorf("expected LRU entry 'silver light' to be evicted")
	}
	if _, ok := c.Get("bright star"); !ok {
		t.Errorf("expected promoted entry 'bright star' to remain cached")
	}
}

func TestSearchVectorQueryUsesEmbeddingCache(t *testing.T) {
	t.Setenv("ELDAMO_CONFIG_DIR", t.TempDir())

	dbPath := filepath.Join(t.TempDir(), "cache_test.db")
	raw, err := sql.Open("sqlite", dbPath)
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	_, err = raw.Exec(`
		CREATE TABLE languages (id TEXT PRIMARY KEY, name TEXT NOT NULL, era TEXT, display_order INTEGER DEFAULT 0);
		CREATE TABLE words (
			page_id INTEGER PRIMARY KEY, v TEXT NOT NULL, l TEXT NOT NULL, speech TEXT, gloss TEXT,
			cat TEXT, mark TEXT, stem TEXT, from_v TEXT, tengwar TEXT, orthography TEXT,
			parent_page_id INTEGER, notes_raw TEXT, notes_clean TEXT, search_document TEXT
		);
		CREATE VIRTUAL TABLE word_fts USING fts5(v, gloss, notes_clean, content='words', content_rowid=page_id);
		CREATE VIRTUAL TABLE word_vectors USING vec0(page_id INTEGER PRIMARY KEY, embedding float[4]);
		INSERT INTO languages (id, name, era, display_order) VALUES ('q', 'Quenya', 'late', 1);
		INSERT INTO words (page_id, v, l, speech, gloss, notes_clean) VALUES (1, 'elen', 'q', 'n', 'star', 'star');
		INSERT INTO word_fts (rowid, v, gloss, notes_clean) VALUES (1, 'elen', 'q star', 'star');
	`)
	if err != nil {
		_ = raw.Close()
		t.Fatalf("seed db: %v", err)
	}
	vecBytes := make([]byte, 16)
	binary.LittleEndian.PutUint32(vecBytes[0:4], math.Float32bits(1.0))
	if _, err := raw.Exec(`INSERT INTO word_vectors(page_id, embedding) VALUES (1, ?)`, vecBytes); err != nil {
		_ = raw.Close()
		t.Fatalf("insert vec: %v", err)
	}
	_ = raw.Close()

	database, err := db.NewDatabase(dbPath)
	if err != nil {
		t.Fatalf("NewDatabase: %v", err)
	}
	defer func() { _ = database.Close() }()

	var calls atomic.Int32
	a := &App{
		db: database,
		embedQueryFunc: func(_, _ string) ([]float32, error) {
			calls.Add(1)
			return []float32{1, 0, 0, 0}, nil
		},
	}
	if err := a.SetAPIKey("AIzaFakeTestKeyForUnitTest12345"); err != nil {
		t.Fatalf("SetAPIKey: %v", err)
	}

	res1, err := a.SearchVectorQuery("Star", ptr(5))
	if err != nil || len(res1) != 1 || res1[0].Entry.V != "elen" {
		t.Fatalf("first SearchVectorQuery = (%+v, %v), want elen", res1, err)
	}
	res2, err := a.SearchVectorQuery("  star  ", ptr(5))
	if err != nil || len(res2) != 1 || res2[0].Entry.V != "elen" {
		t.Fatalf("second SearchVectorQuery = (%+v, %v), want elen", res2, err)
	}
	if calls.Load() != 1 {
		t.Fatalf("embedQueryFunc calls = %d, want 1 (second query should hit LRU cache)", calls.Load())
	}
}
