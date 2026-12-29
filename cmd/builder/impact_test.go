package main

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	_ "modernc.org/sqlite"
)

func TestImpactReportTableDeltasSamplesAndSchemaDrift(t *testing.T) {
	xmlSample := `<?xml version="1.0" encoding="UTF-8"?>
<word-data version="0.8.15">
  <word l="q" v="elen" speech="n" page-id="1" gloss="star">
    <ref source="LotR/80" v="elen" gloss="star" />
  </word>
  <word l="zz" v="newword" speech="n" page-id="3" gloss="mystery">
    <future-tag foo="bar" />
  </word>
</word-data>`

	parsed := &ParsedDataset{
		Version: "0.8.15",
		Languages: []Language{
			{ID: "q", Name: "Quenya", Era: "late"},
		},
		Words: []Word{
			{PageID: 1, V: "elen", L: "q", SearchDocument: "doc-elen-v2"},
			{PageID: 3, V: "newword", L: "zz", SearchDocument: "doc-new"},
		},
		Refs: []Ref{{PageID: 1, Source: "LotR/80", V: "elen"}},
	}

	drift := detectSchemaDrift([]byte(xmlSample), parsed)
	if drift.UnknownWordTags["future-tag"] != 1 {
		t.Errorf("UnknownWordTags = %+v, want future-tag=1", drift.UnknownWordTags)
	}
	if drift.UnknownLanguages["zz"] != 1 {
		t.Errorf("UnknownLanguages = %+v, want zz=1", drift.UnknownLanguages)
	}

	prevDocs := map[int64]string{
		1: "doc-elen-v1",
		2: "doc-old",
	}
	prevLabels := map[int64]string{
		1: "elen (q)",
		2: "oldword (s)",
	}
	added, modified, removed := computeSampleWordChanges(parsed.Words, prevDocs, prevLabels, 10)
	if len(added) != 1 || added[0] != "newword (zz)" {
		t.Errorf("added = %v, want [newword (zz)]", added)
	}
	if len(modified) != 1 || modified[0] != "elen (q)" {
		t.Errorf("modified = %v, want [elen (q)]", modified)
	}
	if len(removed) != 1 || removed[0] != "oldword (s)" {
		t.Errorf("removed = %v, want [oldword (s)]", removed)
	}

	deltas := computeTableDeltas(map[string]int{"words": 2, "word_refs": 0}, parsed)
	byTable := make(map[string]TableDelta, len(deltas))
	for _, d := range deltas {
		byTable[d.Table] = d
	}
	if byTable["words"].Delta != 0 || byTable["word_refs"].Delta != 1 {
		t.Errorf("unexpected deltas: words=%+v word_refs=%+v", byTable["words"], byTable["word_refs"])
	}

	xmlPath := filepath.Join(t.TempDir(), "sample.xml")
	if err := os.WriteFile(xmlPath, []byte(xmlSample), 0o644); err != nil {
		t.Fatalf("write xml: %v", err)
	}
	var buf bytes.Buffer
	printImpactReport(&buf, "", xmlPath, parsed, prevDocs)
	out := buf.String()
	if !strings.Contains(out, "Unknown <word> child tag <future-tag>") || !strings.Contains(out, `Undeclared language code "zz"`) {
		t.Errorf("impact report missing drift warnings:\n%s", out)
	}
}

func TestWriteDatasetManifest(t *testing.T) {
	dir := t.TempDir()
	dbPath := filepath.Join(dir, "eldamo.db")
	raw, err := sql.Open("sqlite", dbPath)
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	_, err = raw.Exec(`
		CREATE TABLE meta (key TEXT PRIMARY KEY, value TEXT NOT NULL);
		CREATE TABLE languages (id TEXT PRIMARY KEY, name TEXT NOT NULL);
		CREATE TABLE words (page_id INTEGER PRIMARY KEY, v TEXT NOT NULL);
		INSERT INTO meta (key, value) VALUES
			('dataset_version', '0.8.14'),
			('dataset_sha256', 'abcdef123456'),
			('built_at', '2026-12-29T00:00:00Z'),
			('embedding_model', 'gemini-embedding-2');
		INSERT INTO languages (id, name) VALUES ('q', 'Quenya'), ('s', 'Sindarin');
		INSERT INTO words (page_id, v) VALUES (1, 'elen'), (2, 'êl'), (3, 'calë');
	`)
	if err != nil {
		t.Fatalf("seed db: %v", err)
	}
	_ = raw.Close()

	manifestPath := filepath.Join(dir, "dataset-manifest.json")
	if err := writeDatasetManifest(dbPath, manifestPath); err != nil {
		t.Fatalf("writeDatasetManifest failed: %v", err)
	}

	rawJSON, err := os.ReadFile(manifestPath)
	if err != nil {
		t.Fatalf("read manifest: %v", err)
	}
	var m DatasetManifest
	if err := json.Unmarshal(rawJSON, &m); err != nil {
		t.Fatalf("unmarshal manifest: %v", err)
	}
	if m.DatasetVersion != "0.8.14" || m.DatasetSHA256 != "abcdef123456" || m.WordCount != 3 || m.LanguageCount != 2 || m.EmbeddingModel != "gemini-embedding-2" {
		t.Fatalf("unexpected manifest: %+v", m)
	}
}
