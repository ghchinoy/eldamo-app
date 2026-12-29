package db

import (
	"database/sql"
	"math"
	"os"
	"path/filepath"
	"testing"

	_ "modernc.org/sqlite"
	_ "modernc.org/sqlite/vec"
)

func TestGetWritableDBPath(t *testing.T) {
	path := GetWritableDBPath()
	if path == "" {
		t.Fatalf("GetWritableDBPath returned empty string")
	}

	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0755); err != nil {
		t.Fatalf("failed to create directory for writable db path %s: %v", dir, err)
	}

	// Verify path directory is writable
	testFile := filepath.Join(dir, ".test_write_perm")
	if err := os.WriteFile(testFile, []byte("ok"), 0644); err != nil {
		t.Fatalf("directory %s is not writable: %v", dir, err)
	}
	_ = os.Remove(testFile)
}

func TestResolveDBPathUserDirFallback(t *testing.T) {
	path := ResolveDBPath()
	t.Logf("ResolveDBPath() resolved to %q", path)
}

func TestNormalizeL2(t *testing.T) {
	got := NormalizeL2([]float32{3, 4})
	if len(got) != 2 {
		t.Fatalf("len(got) = %d, want 2", len(got))
	}
	if math.Abs(float64(got[0])-0.6) > 1e-6 || math.Abs(float64(got[1])-0.8) > 1e-6 {
		t.Fatalf("NormalizeL2([3,4]) = %v, want [0.6, 0.8]", got)
	}

	zero := NormalizeL2([]float32{0, 0, 0})
	for i, v := range zero {
		if math.IsNaN(float64(v)) || v != 0 {
			t.Fatalf("NormalizeL2(zero)[%d] = %v, want 0", i, v)
		}
	}

	if gotNil := NormalizeL2(nil); gotNil != nil {
		t.Fatalf("NormalizeL2(nil) = %v, want nil", gotNil)
	}
}

func TestL2DistanceToCosineSimilarity(t *testing.T) {
	cases := []struct {
		name     string
		distance float64
		want     float64
		tol      float64
	}{
		{"identical unit vectors", 0.0, 1.0, 1e-9},
		{"close semantic match (d=0.5029 -> cos=0.8735)", 0.5029, 0.873545795, 1e-6},
		{"moderate match (d=0.7071 -> cos=0.75)", math.Sqrt(0.5), 0.75, 1e-6},
		{"orthogonal unit vectors (d=sqrt(2) -> cos=0.0)", math.Sqrt2, 0.0, 1e-6},
		{"opposite unit vectors clamped to 0", 2.0, 0.0, 1e-9},
		{"NaN safely returns 0", math.NaN(), 0.0, 1e-9},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := L2DistanceToCosineSimilarity(tc.distance)
			if math.Abs(got-tc.want) > tc.tol {
				t.Fatalf("L2DistanceToCosineSimilarity(%v) = %.6f, want %.6f", tc.distance, got, tc.want)
			}
		})
	}
}

func makeTestVectorDB(t *testing.T) *Database {
	t.Helper()
	dbPath := filepath.Join(t.TempDir(), "test_eldamo.db")
	raw, err := sql.Open("sqlite", dbPath)
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}

	schema := `
	CREATE TABLE meta (key TEXT PRIMARY KEY, value TEXT NOT NULL);
	CREATE TABLE words (
		page_id INTEGER PRIMARY KEY, v TEXT NOT NULL, l TEXT NOT NULL, speech TEXT, gloss TEXT,
		cat TEXT, mark TEXT, stem TEXT, from_v TEXT, tengwar TEXT, orthography TEXT,
		parent_page_id INTEGER, notes_raw TEXT, notes_clean TEXT, search_document TEXT
	);
	CREATE VIRTUAL TABLE word_fts USING fts5(v, gloss, notes_clean, content='words', content_rowid=page_id);
	CREATE VIRTUAL TABLE word_vectors USING vec0(page_id INTEGER PRIMARY KEY, embedding float[4]);
	`
	if _, err := raw.Exec(schema); err != nil {
		_ = raw.Close()
		t.Fatalf("exec schema: %v", err)
	}

	entries := []struct {
		id    int64
		v     string
		l     string
		gloss string
		vec   []float32
	}{
		// Angle 0° to [1,0,0,0] => cos = 1.000
		{1, "elen", "q", "star", NormalizeL2([]float32{1, 0, 0, 0})},
		// Angle 30° to [1,0,0,0] => cos = 0.8660 (d ≈ 0.5176; old buggy 1-d gave 0.4824 < 0.50!)
		{2, "Elda", "q", "Star-folk", NormalizeL2([]float32{float32(math.Cos(math.Pi / 6)), float32(math.Sin(math.Pi / 6)), 0, 0})},
		// Angle 60° to [1,0,0,0] => cos = 0.5000 (d = 1.0; old buggy 1-d gave 0.0!)
		{3, "starfish", "s", "sea star", NormalizeL2([]float32{0.5, float32(math.Sqrt(3) / 2), 0, 0})},
		// Angle 90° to [1,0,0,0] => cos = 0.0000
		{4, "alda", "q", "tree", NormalizeL2([]float32{0, 1, 0, 0})},
	}

	for _, e := range entries {
		if _, err := raw.Exec(
			`INSERT INTO words(page_id, v, l, speech, gloss, notes_clean) VALUES (?, ?, ?, 'n', ?, ?)`,
			e.id, e.v, e.l, e.gloss, e.gloss,
		); err != nil {
			_ = raw.Close()
			t.Fatalf("insert word %s: %v", e.v, err)
		}
		if _, err := raw.Exec(`INSERT INTO word_fts(rowid, v, gloss, notes_clean) VALUES (?, ?, ?, ?)`, e.id, e.v, e.gloss, e.gloss); err != nil {
			_ = raw.Close()
			t.Fatalf("insert fts %s: %v", e.v, err)
		}
		if _, err := raw.Exec(`INSERT INTO word_vectors(page_id, embedding) VALUES (?, ?)`, e.id, serializeFloat32(e.vec)); err != nil {
			_ = raw.Close()
			t.Fatalf("insert vec %s: %v", e.v, err)
		}
	}
	_ = raw.Close()

	d, err := NewDatabase(dbPath)
	if err != nil {
		t.Fatalf("NewDatabase: %v", err)
	}
	t.Cleanup(func() { _ = d.Close() })
	return d
}

func TestSearchVectorCosineScoring(t *testing.T) {
	d := makeTestVectorDB(t)

	// Pass an UNNORMALIZED query vector (scaled 3.5x) to verify SearchVector
	// normalizes queries before matching and computes exact cosine similarity 1 - d²/2.
	results, err := d.SearchVector([]float32{3.5, 0, 0, 0}, 4)
	if err != nil {
		t.Fatalf("SearchVector failed: %v", err)
	}
	if len(results) != 4 {
		t.Fatalf("len(results) = %d, want 4", len(results))
	}

	wantOrder := []struct {
		v     string
		score float64
	}{
		{"elen", 1.0},
		{"Elda", math.Cos(math.Pi / 6)}, // ~0.8660 (previously broken 0.4824 < 0.50!)
		{"starfish", 0.5},               // 0.5000 (previously broken 0.0000!)
		{"alda", 0.0},
	}

	for i, w := range wantOrder {
		got := results[i]
		if got.Entry.V != w.v {
			t.Errorf("rank %d: entry = %q, want %q", i+1, got.Entry.V, w.v)
		}
		if math.Abs(got.Score-w.score) > 1e-3 {
			t.Errorf("rank %d (%s): score = %.4f, want %.4f", i+1, got.Entry.V, got.Score, w.score)
		}
	}
}

func TestSearchFTS(t *testing.T) {
	d := makeTestVectorDB(t)

	res, err := d.SearchFTS("starfish", nil, nil, 10)
	if err != nil {
		t.Fatalf("SearchFTS failed: %v", err)
	}
	if len(res) != 1 || res[0].Entry.V != "starfish" {
		t.Fatalf("SearchFTS(starfish) = %+v, want single starfish entry", res)
	}

	langQ := "q"
	resFiltered, err := d.SearchFTS("starfish", &langQ, nil, 10)
	if err != nil {
		t.Fatalf("SearchFTS with lang failed: %v", err)
	}
	if len(resFiltered) != 0 {
		t.Fatalf("SearchFTS(starfish, lang=q) = %d results, want 0", len(resFiltered))
	}
}

func TestSearchVectorExcludesNonLexicalAndAppliesEraAndFTSBoost(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "hybrid_eldamo.db")
	raw, err := sql.Open("sqlite", dbPath)
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}

	schema := `
	CREATE TABLE languages (id TEXT PRIMARY KEY, name TEXT NOT NULL, era TEXT, display_order INTEGER DEFAULT 0);
	CREATE TABLE words (
		page_id INTEGER PRIMARY KEY, v TEXT NOT NULL, l TEXT NOT NULL, speech TEXT, gloss TEXT,
		cat TEXT, mark TEXT, stem TEXT, from_v TEXT, tengwar TEXT, orthography TEXT,
		parent_page_id INTEGER, notes_raw TEXT, notes_clean TEXT, search_document TEXT
	);
	CREATE VIRTUAL TABLE word_fts USING fts5(v, gloss, notes_clean, content='words', content_rowid=page_id);
	CREATE VIRTUAL TABLE word_vectors USING vec0(page_id INTEGER PRIMARY KEY, embedding float[4]);

	INSERT INTO languages (id, name, era, display_order) VALUES
		('q', 'Quenya', 'late', 1),
		('s', 'Sindarin', 'late', 2),
		('g', 'Gnomish', 'early', 20);
	`
	if _, err := raw.Exec(schema); err != nil {
		_ = raw.Close()
		t.Fatalf("exec schema: %v", err)
	}

	rows := []struct {
		id     int64
		v      string
		l      string
		speech string
		gloss  string
		vec    []float32
	}{
		// Non-lexical grammar/phonetic entries with 1.000 cosine MUST be excluded
		{1, "[ae] > [ē]", "q", "phonetic-rule", "vowel rule", NormalizeL2([]float32{1, 0, 0, 0})},
		{2, "syntax", "q", "grammar", "grammar note", NormalizeL2([]float32{1, 0, 0, 0})},
		// Early Gnomish slightly higher raw cosine (~0.920) than Late Quenya (~0.900)
		{3, "aith²", "g", "n", "spear-point", NormalizeL2([]float32{0.92, 0.3919, 0, 0})},
		// Late Quenya canonical "sword" (raw cosine ~0.900; era boost + FTS match should lift it #1)
		{4, "macil", "q", "n", "sword", NormalizeL2([]float32{0.90, 0.4359, 0, 0})},
	}

	for _, r := range rows {
		if _, err := raw.Exec(
			`INSERT INTO words(page_id, v, l, speech, gloss, notes_clean) VALUES (?, ?, ?, ?, ?, ?)`,
			r.id, r.v, r.l, r.speech, r.gloss, r.gloss,
		); err != nil {
			_ = raw.Close()
			t.Fatalf("insert word: %v", err)
		}
		if _, err := raw.Exec(`INSERT INTO word_fts(rowid, v, gloss, notes_clean) VALUES (?, ?, ?, ?)`, r.id, r.v, r.gloss, r.gloss); err != nil {
			_ = raw.Close()
			t.Fatalf("insert fts: %v", err)
		}
		if _, err := raw.Exec(`INSERT INTO word_vectors(page_id, embedding) VALUES (?, ?)`, r.id, serializeFloat32(r.vec)); err != nil {
			_ = raw.Close()
			t.Fatalf("insert vec: %v", err)
		}
	}
	_ = raw.Close()

	d, err := NewDatabase(dbPath)
	if err != nil {
		t.Fatalf("NewDatabase: %v", err)
	}
	defer func() { _ = d.Close() }()

	// 1. Pure SearchVector excludes phonetic-rule & grammar, and era tiebreaker lifts Late q.macil over Early g.aith²
	pure, err := d.SearchVector([]float32{1, 0, 0, 0}, 10)
	if err != nil {
		t.Fatalf("SearchVector failed: %v", err)
	}
	if len(pure) != 2 {
		t.Fatalf("len(pure) = %d, want 2 lexical entries (excluding phonetic-rule & grammar); got %+v", len(pure), pure)
	}
	if pure[0].Entry.V != "macil" {
		t.Errorf("pure[0] = %q, want macil (Late Quenya era tiebreaker over Early Gnomish)", pure[0].Entry.V)
	}
	if pure[0].Score > 0.91 || pure[0].Score < 0.89 {
		t.Errorf("pure[0].Score = %.4f, want honest cosine ~0.9000", pure[0].Score)
	}

	// 2. Hybrid SearchVectorHybrid boosts FTS match ("sword") while preserving honest cosine Score
	hyb, err := d.SearchVectorHybrid([]float32{1, 0, 0, 0}, "sword", 10)
	if err != nil {
		t.Fatalf("SearchVectorHybrid failed: %v", err)
	}
	if len(hyb) != 2 || hyb[0].Entry.V != "macil" {
		t.Fatalf("hyb = %+v, want macil first", hyb)
	}
	if hyb[0].Score > 0.91 || hyb[0].Score < 0.89 {
		t.Errorf("hyb[0].Score = %.4f, want honest cosine ~0.9000 (not distorted by boost)", hyb[0].Score)
	}
}
