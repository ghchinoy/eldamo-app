package main

import (
	"database/sql"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// knownWordChildTags lists every direct child tag of <word> observed in Eldamo v0.8.14.
// Any tag outside this set triggers a schema-drift warning during -dry-run.
var knownWordChildTags = map[string]bool{
	"before":        true,
	"class":         true,
	"cognate":       true,
	"combine":       true,
	"deprecated":    true,
	"deriv":         true,
	"derivatives":   true,
	"element":       true,
	"inflect-table": true,
	"notes":         true,
	"ref":           true,
	"related":       true,
	"rule":          true,
	"see":           true,
	"see-also":      true,
	"see-further":   true,
	"see-notes":     true,
	"word":          true,
}

var trackedImpactTables = []string{
	"languages",
	"categories",
	"words",
	"word_refs",
	"word_derivations",
	"word_cognates",
	"word_elements",
	"word_inflections",
	"word_relations",
	"sources",
	"phonetic_rules",
	"word_sound_changes",
}

type TableDelta struct {
	Table string
	Old   int
	New   int
	Delta int
}

type SchemaDriftReport struct {
	UnknownWordTags  map[string]int
	UnknownLanguages map[string]int
}

type SeedSnapshot struct {
	TableCounts    map[string]int
	WordLabels     map[int64]string
	DatasetVersion string
	DatasetSHA256  string
}

type DatasetManifest struct {
	DatasetVersion string `json:"dataset_version"`
	DatasetSHA256  string `json:"dataset_sha256"`
	BuiltAt        string `json:"built_at"`
	WordCount      int    `json:"word_count"`
	LanguageCount  int    `json:"language_count"`
	EmbeddingModel string `json:"embedding_model"`
}

func loadSeedSnapshot(seedDBPath string) SeedSnapshot {
	snap := SeedSnapshot{
		TableCounts: make(map[string]int),
		WordLabels:  make(map[int64]string),
	}
	if seedDBPath == "" {
		return snap
	}
	if _, err := os.Stat(seedDBPath); err != nil {
		return snap
	}

	db, err := sql.Open("sqlite", "file:"+filepath.ToSlash(seedDBPath)+"?mode=ro")
	if err != nil {
		return snap
	}
	defer func() { _ = db.Close() }()

	_ = db.QueryRow("SELECT value FROM meta WHERE key = 'dataset_version'").Scan(&snap.DatasetVersion)
	_ = db.QueryRow("SELECT value FROM meta WHERE key = 'dataset_sha256'").Scan(&snap.DatasetSHA256)

	for _, tbl := range trackedImpactTables {
		var count int
		if err := db.QueryRow("SELECT COUNT(*) FROM " + tbl).Scan(&count); err == nil {
			snap.TableCounts[tbl] = count
		}
	}

	rows, err := db.Query("SELECT page_id, v, l FROM words")
	if err == nil {
		defer func() { _ = rows.Close() }()
		for rows.Next() {
			var pid int64
			var v, l string
			if err := rows.Scan(&pid, &v, &l); err == nil {
				snap.WordLabels[pid] = fmt.Sprintf("%s (%s)", v, l)
			}
		}
	}
	return snap
}

func computeTableDeltas(oldCounts map[string]int, parsed *ParsedDataset) []TableDelta {
	newCounts := map[string]int{
		"languages":          len(parsed.Languages),
		"categories":         len(parsed.Categories),
		"words":              len(parsed.Words),
		"word_refs":          len(parsed.Refs),
		"word_derivations":   len(parsed.Derivations),
		"word_cognates":      len(parsed.Cognates),
		"word_elements":      len(parsed.Elements),
		"word_inflections":   len(parsed.Inflections),
		"word_relations":     len(parsed.Relations),
		"sources":            len(parsed.Sources),
		"phonetic_rules":     len(parsed.PhoneticRules),
		"word_sound_changes": len(parsed.SoundChanges),
	}

	deltas := make([]TableDelta, 0, len(trackedImpactTables))
	for _, tbl := range trackedImpactTables {
		oldVal := oldCounts[tbl]
		newVal := newCounts[tbl]
		deltas = append(deltas, TableDelta{
			Table: tbl,
			Old:   oldVal,
			New:   newVal,
			Delta: newVal - oldVal,
		})
	}
	return deltas
}

func detectSchemaDrift(xmlData []byte, parsed *ParsedDataset) SchemaDriftReport {
	report := SchemaDriftReport{
		UnknownWordTags:  make(map[string]int),
		UnknownLanguages: make(map[string]int),
	}

	// Check for language codes used on words that are not declared in <languages>.
	knownLangs := make(map[string]bool, len(parsed.Languages))
	for _, lang := range parsed.Languages {
		knownLangs[lang.ID] = true
	}
	for _, w := range parsed.Words {
		if w.L != "" && !knownLangs[w.L] {
			report.UnknownLanguages[w.L]++
		}
	}

	// Scan XML for unknown direct child elements of <word>.
	dec := xml.NewDecoder(strings.NewReader(string(xmlData)))
	var stack []string
	for {
		tok, err := dec.Token()
		if err != nil {
			break
		}
		switch t := tok.(type) {
		case xml.StartElement:
			parent := ""
			if len(stack) > 0 {
				parent = stack[len(stack)-1]
			}
			if parent == "word" && !knownWordChildTags[t.Name.Local] {
				report.UnknownWordTags[t.Name.Local]++
			}
			stack = append(stack, t.Name.Local)
		case xml.EndElement:
			if len(stack) > 0 {
				stack = stack[:len(stack)-1]
			}
		}
	}

	return report
}

func computeSampleWordChanges(words []Word, prevDocs map[int64]string, prevLabels map[int64]string, maxSamples int) (added, modified, removed []string) {
	if maxSamples <= 0 {
		maxSamples = 10
	}
	seen := make(map[int64]struct{}, len(words))
	for _, w := range words {
		seen[w.PageID] = struct{}{}
		label := fmt.Sprintf("%s (%s)", w.V, w.L)
		prevDoc, existed := prevDocs[w.PageID]
		if !existed {
			added = append(added, label)
		} else if prevDoc != w.SearchDocument {
			modified = append(modified, label)
		}
	}
	for pid := range prevDocs {
		if _, ok := seen[pid]; !ok {
			if lbl, has := prevLabels[pid]; has {
				removed = append(removed, lbl)
			} else {
				removed = append(removed, fmt.Sprintf("page_id=%d", pid))
			}
		}
	}

	sort.Strings(added)
	sort.Strings(modified)
	sort.Strings(removed)
	if len(added) > maxSamples {
		added = added[:maxSamples]
	}
	if len(modified) > maxSamples {
		modified = modified[:maxSamples]
	}
	if len(removed) > maxSamples {
		removed = removed[:maxSamples]
	}
	return added, modified, removed
}

func printImpactReport(w io.Writer, seedDBPath, xmlPath string, parsed *ParsedDataset, prevDocs map[int64]string) {
	snap := loadSeedSnapshot(seedDBPath)
	deltas := computeTableDeltas(snap.TableCounts, parsed)
	writef := func(format string, args ...any) {
		_, _ = fmt.Fprintf(w, format, args...)
	}

	writef("\nUpstream Impact Report:\n")
	if snap.DatasetVersion != "" {
		writef("  • Dataset Version:  v%s -> v%s\n", snap.DatasetVersion, parsed.Version)
	} else {
		writef("  • Dataset Version:  (none) -> v%s\n", parsed.Version)
	}

	writef("\n  Per-Table Row Deltas:\n")
	for _, d := range deltas {
		sign := ""
		if d.Delta > 0 {
			sign = "+"
		}
		writef("    %-20s %6d -> %6d (%s%d)\n", d.Table, d.Old, d.New, sign, d.Delta)
	}

	if len(prevDocs) > 0 {
		added, modified, removed := computeSampleWordChanges(parsed.Words, prevDocs, snap.WordLabels, 10)
		if len(added) > 0 {
			writef("\n  Sample Added Entries (%d shown):    %s\n", len(added), strings.Join(added, ", "))
		}
		if len(modified) > 0 {
			writef("  Sample Modified Entries (%d shown): %s\n", len(modified), strings.Join(modified, ", "))
		}
		if len(removed) > 0 {
			writef("  Sample Removed Entries (%d shown):  %s\n", len(removed), strings.Join(removed, ", "))
		}
	}

	if xmlBytes, err := os.ReadFile(xmlPath); err == nil {
		drift := detectSchemaDrift(xmlBytes, parsed)
		if len(drift.UnknownWordTags) == 0 && len(drift.UnknownLanguages) == 0 {
			writef("\n  Schema Drift Check: ✓ No unknown <word> child tags or undeclared language codes.\n")
		} else {
			writef("\n  ⚠ Schema Drift Warnings:\n")
			if len(drift.UnknownWordTags) > 0 {
				keys := make([]string, 0, len(drift.UnknownWordTags))
				for k := range drift.UnknownWordTags {
					keys = append(keys, k)
				}
				sort.Strings(keys)
				for _, k := range keys {
					writef("    • Unknown <word> child tag <%s> (%d occurrences)\n", k, drift.UnknownWordTags[k])
				}
			}
			if len(drift.UnknownLanguages) > 0 {
				keys := make([]string, 0, len(drift.UnknownLanguages))
				for k := range drift.UnknownLanguages {
					keys = append(keys, k)
				}
				sort.Strings(keys)
				for _, k := range keys {
					writef("    • Undeclared language code %q (%d words)\n", k, drift.UnknownLanguages[k])
				}
			}
		}
	}
}

func writeDatasetManifest(dbPath, outPath string) error {
	db, err := sql.Open("sqlite", "file:"+filepath.ToSlash(dbPath)+"?mode=ro")
	if err != nil {
		return fmt.Errorf("open database %q: %w", dbPath, err)
	}
	defer func() { _ = db.Close() }()

	var m DatasetManifest
	_ = db.QueryRow("SELECT value FROM meta WHERE key = 'dataset_version'").Scan(&m.DatasetVersion)
	_ = db.QueryRow("SELECT value FROM meta WHERE key = 'dataset_sha256'").Scan(&m.DatasetSHA256)
	_ = db.QueryRow("SELECT value FROM meta WHERE key = 'built_at'").Scan(&m.BuiltAt)
	_ = db.QueryRow("SELECT value FROM meta WHERE key = 'embedding_model'").Scan(&m.EmbeddingModel)
	_ = db.QueryRow("SELECT COUNT(*) FROM words").Scan(&m.WordCount)
	_ = db.QueryRow("SELECT COUNT(*) FROM languages").Scan(&m.LanguageCount)

	if err := os.MkdirAll(filepath.Dir(outPath), 0o755); err != nil {
		return fmt.Errorf("create manifest directory: %w", err)
	}
	data, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal dataset manifest: %w", err)
	}
	data = append(data, '\n')
	return os.WriteFile(outPath, data, 0o644)
}
