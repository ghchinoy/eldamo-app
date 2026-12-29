package main

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"io"
	"net/http"
	"path/filepath"
	"strings"
	"testing"

	_ "modernc.org/sqlite"
	_ "modernc.org/sqlite/vec"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func createTestSeedDB(t *testing.T, model string, entries map[int64]string, withVectors bool) string {
	t.Helper()
	dbPath := filepath.Join(t.TempDir(), "seed.db")
	db, err := sql.Open("sqlite", dbPath)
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

func TestVertexEmbedEndpointAndModelAlias(t *testing.T) {
	ep := vertexEmbedEndpoint("us-central1", "my-proj", "gemini-embedding-2")
	want := "https://us-central1-aiplatform.googleapis.com/v1/projects/my-proj/locations/us-central1/publishers/google/models/gemini-embedding-2-preview:embedContent"
	if ep != want {
		t.Fatalf("vertexEmbedEndpoint = %q, want %q", ep, want)
	}
	if !sameEmbeddingSpace("gemini-embedding-2", "gemini-embedding-2-preview") {
		t.Errorf("expected gemini-embedding-2 and gemini-embedding-2-preview to share canonical vector space")
	}
	if sameEmbeddingSpace("gemini-embedding-2", "gemini-embedding-001") {
		t.Errorf("gemini-embedding-001 must not alias gemini-embedding-2")
	}

	seedPath := createTestSeedDB(t, "gemini-embedding-2-preview", map[int64]string{
		1: "title: elen (q) | text: n — star.",
	}, true)
	seedVectors, _, _, err := loadSeedEmbeddings(seedPath, defaultEmbeddingModel)
	if err != nil {
		t.Fatalf("loadSeedEmbeddings failed: %v", err)
	}
	if len(seedVectors) != 1 {
		t.Fatalf("len(seedVectors) = %d, want 1 when cross-seeding gemini-embedding-2-preview -> gemini-embedding-2", len(seedVectors))
	}
}

func TestFetchVertexEmbeddingWithRetry_EmbedContentSchema(t *testing.T) {
	wantVec := make([]float32, embeddingDimensions)
	wantVec[0] = 0.42
	wantVec[embeddingDimensions-1] = -0.17

	var gotReq map[string]any
	okClient := &http.Client{
		Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
			if r.Method != http.MethodPost {
				t.Errorf("method = %s, want POST", r.Method)
			}
			if err := json.NewDecoder(r.Body).Decode(&gotReq); err != nil {
				t.Errorf("decode request: %v", err)
			}
			respBody, _ := json.Marshal(map[string]any{
				"embedding": map[string]any{
					"values": wantVec,
				},
			})
			return &http.Response{
				StatusCode: http.StatusOK,
				Header:     http.Header{"Content-Type": []string{"application/json"}},
				Body:       io.NopCloser(bytes.NewReader(respBody)),
			}, nil
		}),
	}

	got, err := fetchVertexEmbeddingWithRetry(okClient, "https://example.test/models/gemini-embedding-2-preview:embedContent", "elen star")
	if err != nil {
		t.Fatalf("fetchVertexEmbeddingWithRetry failed: %v", err)
	}
	if len(got) != embeddingDimensions || got[0] != 0.42 || got[embeddingDimensions-1] != -0.17 {
		t.Fatalf("got vector (len=%d, [0]=%v, last=%v), want 768 dims", len(got), got[0], got[len(got)-1])
	}
	if gotReq["outputDimensionality"] != float64(embeddingDimensions) {
		t.Errorf("outputDimensionality = %v, want %d", gotReq["outputDimensionality"], embeddingDimensions)
	}
	content, _ := gotReq["content"].(map[string]any)
	parts, _ := content["parts"].([]any)
	if len(parts) != 1 {
		t.Fatalf("parts = %v, want 1 part", parts)
	}
	part0, _ := parts[0].(map[string]any)
	if part0["text"] != "elen star" {
		t.Errorf("parts[0].text = %v, want 'elen star'", part0["text"])
	}

	errClient := &http.Client{
		Transport: roundTripFunc(func(_ *http.Request) (*http.Response, error) {
			return &http.Response{
				StatusCode: http.StatusBadRequest,
				Header:     make(http.Header),
				Body:       io.NopCloser(strings.NewReader("FAILED_PRECONDITION")),
			}, nil
		}),
	}
	if _, err := fetchVertexEmbeddingWithRetry(errClient, "https://example.test/bad", "bad"); err == nil || !strings.Contains(err.Error(), "400") {
		t.Fatalf("expected HTTP 400 error, got %v", err)
	}
}
