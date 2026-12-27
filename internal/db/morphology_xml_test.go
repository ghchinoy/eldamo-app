package db

import (
	"database/sql"
	"path/filepath"
	"strings"
	"testing"
)

func TestParseMorphologyXMLSeparatesWordAndRefScopes(t *testing.T) {
	sample := `<?xml version="1.0" encoding="UTF-8"?>
<word-data version="0.8.14">
  <word l="s" v="Aragorn" speech="masc-name" page-id="1001" gloss="Revered King">
    <element l="s" v="ar(a)-" />
    <element l="s" v="gorn¹" form="lenited" />
    <ref source="Let/426" v="Aragorn" gloss="Revered King">
      <element v="ignored-ref-element" source="Let/426" />
    </ref>
    <word l="q" v="elen" speech="n" page-id="1002" gloss="star">
      <ref source="PE17/67" v="eleni" gloss="stars">
        <inflect form="plural" />
        <inflect form="plural" />
      </ref>
      <ref source="RGEO/66" v="elenna" gloss="starwards">
        <inflect form="allative" v="elenna" variant="poetic" />
      </ref>
    </word>
  </word>
</word-data>`

	elems, infs, err := ParseMorphologyXML([]byte(sample))
	if err != nil {
		t.Fatalf("ParseMorphologyXML failed: %v", err)
	}
	if len(elems) != 2 {
		t.Fatalf("len(elems) = %d, want 2 (ignoring <ref><element>); got %+v", len(elems), elems)
	}
	if elems[0].PageID != 1001 || elems[0].ElementV != "ar(a)-" || elems[0].ElementLang != "s" || elems[0].Position != 0 {
		t.Errorf("elems[0] = %+v", elems[0])
	}
	if elems[1].PageID != 1001 || elems[1].ElementV != "gorn¹" || elems[1].Form != "lenited" || elems[1].Position != 1 {
		t.Errorf("elems[1] = %+v", elems[1])
	}

	if len(infs) != 2 {
		t.Fatalf("len(infs) = %d, want 2 (deduplicated); got %+v", len(infs), infs)
	}
	if infs[0].PageID != 1002 || infs[0].Form != "plural" || infs[0].SurfaceV != "eleni" || infs[0].RefSource != "PE17/67" || infs[0].Gloss != "stars" {
		t.Errorf("infs[0] = %+v", infs[0])
	}
	if infs[1].PageID != 1002 || infs[1].Form != "allative" || infs[1].SurfaceV != "elenna" || infs[1].Variant != "poetic" {
		t.Errorf("infs[1] = %+v", infs[1])
	}
}

func TestGetFullEntryAndReverseCompoundsWithAndWithoutMorphologyTables(t *testing.T) {
	// 1. Legacy database WITHOUT word_elements / word_inflections must degrade cleanly.
	legacyPath := filepath.Join(t.TempDir(), "legacy.db")
	rawLegacy, err := sql.Open("sqlite3", legacyPath)
	if err != nil {
		t.Fatalf("open legacy db: %v", err)
	}
	_, err = rawLegacy.Exec(`
		CREATE TABLE words (
			page_id INTEGER PRIMARY KEY, v TEXT NOT NULL, l TEXT NOT NULL, speech TEXT, gloss TEXT,
			cat TEXT, mark TEXT, stem TEXT, from_v TEXT, tengwar TEXT, orthography TEXT,
			parent_page_id INTEGER, notes_raw TEXT, notes_clean TEXT, search_document TEXT
		);
		CREATE TABLE word_refs (id INTEGER PRIMARY KEY AUTOINCREMENT, page_id INTEGER NOT NULL, source TEXT NOT NULL, v TEXT, gloss TEXT);
		CREATE TABLE word_derivations (id INTEGER PRIMARY KEY AUTOINCREMENT, page_id INTEGER NOT NULL, source_v TEXT NOT NULL, source_lang TEXT, ref_source TEXT);
		CREATE TABLE word_cognates (id INTEGER PRIMARY KEY AUTOINCREMENT, page_id INTEGER NOT NULL, cognate_v TEXT NOT NULL, cognate_lang TEXT, ref_source TEXT);
		INSERT INTO words (page_id, v, l, speech, gloss) VALUES (10, 'elen', 'q', 'n', 'star');
	`)
	if err != nil {
		t.Fatalf("seed legacy db: %v", err)
	}
	_ = rawLegacy.Close()

	legacyDB, err := NewDatabase(legacyPath)
	if err != nil {
		t.Fatalf("NewDatabase legacy: %v", err)
	}
	defer func() { _ = legacyDB.Close() }()

	legacyDetail, err := legacyDB.GetFullEntry(10)
	if err != nil {
		t.Fatalf("GetFullEntry on legacy db failed: %v", err)
	}
	if legacyDetail == nil || len(legacyDetail.Elements) != 0 || len(legacyDetail.Inflections) != 0 || len(legacyDetail.UsedInCompounds) != 0 {
		t.Fatalf("unexpected legacy detail: %+v", legacyDetail)
	}
	emptyRev, err := legacyDB.GetCompoundsByElement("elen", nil, 1, 20)
	if err != nil || emptyRev.TotalCount != 0 {
		t.Fatalf("GetCompoundsByElement on legacy db = (%+v, %v), want empty nil err", emptyRev, err)
	}

	// 2. Enriched database WITH word_elements + word_inflections resolves forward & reverse lookups.
	richPath := filepath.Join(t.TempDir(), "rich.db")
	rawRich, err := sql.Open("sqlite3", richPath)
	if err != nil {
		t.Fatalf("open rich db: %v", err)
	}
	_, err = rawRich.Exec(`
		CREATE TABLE words (
			page_id INTEGER PRIMARY KEY, v TEXT NOT NULL, l TEXT NOT NULL, speech TEXT, gloss TEXT,
			cat TEXT, mark TEXT, stem TEXT, from_v TEXT, tengwar TEXT, orthography TEXT,
			parent_page_id INTEGER, notes_raw TEXT, notes_clean TEXT, search_document TEXT
		);
		CREATE TABLE word_refs (id INTEGER PRIMARY KEY AUTOINCREMENT, page_id INTEGER NOT NULL, source TEXT NOT NULL, v TEXT, gloss TEXT);
		CREATE TABLE word_derivations (id INTEGER PRIMARY KEY AUTOINCREMENT, page_id INTEGER NOT NULL, source_v TEXT NOT NULL, source_lang TEXT, ref_source TEXT);
		CREATE TABLE word_cognates (id INTEGER PRIMARY KEY AUTOINCREMENT, page_id INTEGER NOT NULL, cognate_v TEXT NOT NULL, cognate_lang TEXT, ref_source TEXT);
		CREATE TABLE word_elements (id INTEGER PRIMARY KEY AUTOINCREMENT, page_id INTEGER NOT NULL, element_v TEXT NOT NULL, element_lang TEXT NOT NULL, form TEXT, mark TEXT, position INTEGER DEFAULT 0);
		CREATE TABLE word_inflections (id INTEGER PRIMARY KEY AUTOINCREMENT, page_id INTEGER NOT NULL, form TEXT NOT NULL, surface_v TEXT NOT NULL, ref_source TEXT, gloss TEXT, variant TEXT);

		INSERT INTO words (page_id, v, l, speech, gloss) VALUES
			(1, 'ar(a)-', 's', 'pref', 'noble'),
			(2, 'gorn¹', 's', 'adj', 'revered'),
			(3, 'Aragorn', 's', 'masc-name', 'Revered King');
		INSERT INTO word_elements (page_id, element_v, element_lang, form, position) VALUES
			(3, 'ar(a)-', 's', '', 0),
			(3, 'gorn¹', 's', 'lenited', 1);
		INSERT INTO word_inflections (page_id, form, surface_v, ref_source, gloss, variant) VALUES
			(2, 'plural', 'gyrn', 'PE17/31', 'revered ones', '');
	`)
	if err != nil {
		t.Fatalf("seed rich db: %v", err)
	}
	_ = rawRich.Close()

	richDB, err := NewDatabase(richPath)
	if err != nil {
		t.Fatalf("NewDatabase rich: %v", err)
	}
	defer func() { _ = richDB.Close() }()

	aragorn, err := richDB.GetFullEntry(3)
	if err != nil {
		t.Fatalf("GetFullEntry(3) failed: %v", err)
	}
	if len(aragorn.Elements) != 2 {
		t.Fatalf("len(aragorn.Elements) = %d, want 2", len(aragorn.Elements))
	}
	if aragorn.Elements[0].ResolvedPageID == nil || *aragorn.Elements[0].ResolvedPageID != 1 || aragorn.Elements[0].ResolvedGloss != "noble" {
		t.Errorf("element 0 resolution failed: %+v", aragorn.Elements[0])
	}
	if aragorn.Elements[1].ResolvedPageID == nil || *aragorn.Elements[1].ResolvedPageID != 2 || aragorn.Elements[1].Form != "lenited" {
		t.Errorf("element 1 resolution failed: %+v", aragorn.Elements[1])
	}

	gorn, err := richDB.GetFullEntry(2)
	if err != nil {
		t.Fatalf("GetFullEntry(2) failed: %v", err)
	}
	if gorn.UsedInCount != 1 || len(gorn.UsedInCompounds) != 1 || gorn.UsedInCompounds[0].V != "Aragorn" {
		t.Errorf("reverse compound lookup on gorn failed: count=%d compounds=%+v", gorn.UsedInCount, gorn.UsedInCompounds)
	}
	if len(gorn.Inflections) != 1 || gorn.Inflections[0].Form != "plural" || gorn.Inflections[0].SurfaceV != "gyrn" {
		t.Errorf("inflections on gorn failed: %+v", gorn.Inflections)
	}

	lang := "s"
	rev, err := richDB.GetCompoundsByElement("ar(a)-", &lang, 1, 10)
	if err != nil {
		t.Fatalf("GetCompoundsByElement failed: %v", err)
	}
	if rev.TotalCount != 1 || len(rev.Entries) != 1 || rev.Entries[0].V != "Aragorn" {
		t.Errorf("GetCompoundsByElement = %+v, want Aragorn", rev)
	}
}

func TestStratigraphyFiltersAndCognateMatrix(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "strat.db")
	raw, err := sql.Open("sqlite3", dbPath)
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	_, err = raw.Exec(`
		CREATE TABLE languages (id TEXT PRIMARY KEY, name TEXT NOT NULL, era TEXT, display_order INTEGER DEFAULT 0);
		CREATE TABLE words (
			page_id INTEGER PRIMARY KEY, v TEXT NOT NULL, l TEXT NOT NULL, speech TEXT, gloss TEXT,
			cat TEXT, mark TEXT, stem TEXT, from_v TEXT, tengwar TEXT, orthography TEXT,
			parent_page_id INTEGER, notes_raw TEXT, notes_clean TEXT, search_document TEXT
		);
		CREATE TABLE word_refs (id INTEGER PRIMARY KEY AUTOINCREMENT, page_id INTEGER NOT NULL, source TEXT NOT NULL, v TEXT, gloss TEXT);
		CREATE TABLE word_derivations (id INTEGER PRIMARY KEY AUTOINCREMENT, page_id INTEGER NOT NULL, source_v TEXT NOT NULL, source_lang TEXT, ref_source TEXT);
		CREATE TABLE word_cognates (id INTEGER PRIMARY KEY AUTOINCREMENT, page_id INTEGER NOT NULL, cognate_v TEXT NOT NULL, cognate_lang TEXT, ref_source TEXT);
		CREATE TABLE word_relations (id INTEGER PRIMARY KEY AUTOINCREMENT, page_id INTEGER NOT NULL, rel_type TEXT NOT NULL, target_v TEXT NOT NULL, target_lang TEXT NOT NULL, mark TEXT);
		CREATE VIRTUAL TABLE word_fts USING fts5(v, gloss, notes_clean, content='words', content_rowid=page_id);

		INSERT INTO languages (id, name, era, display_order) VALUES
			('p', 'Primitive Quendian', 'late', 1),
			('q', 'Quenya', 'late', 2),
			('s', 'Sindarin', 'late', 3),
			('n', 'Noldorin', 'middle', 10),
			('g', 'Gnomish', 'early', 20),
			('nq', 'Neo-Quenya', 'neo', 30);

		INSERT INTO words (page_id, v, l, speech, gloss, mark, from_v) VALUES
			(10, 'EL', 'p', 'root', 'star', '', ''),
			(11, 'elen', 'q', 'n', 'star', '', 'EL'),
			(12, 'êl', 's', 'n', 'star', '', 'EL'),
			(13, 'êl', 'n', 'n', 'star', '', 'EL'),
			(14, 'gil', 'g', 'n', 'star', '', 'EL'),
			(15, 'elenya', 'nq', 'adj', 'starry', '!', 'EL');

		INSERT INTO word_fts (rowid, v, gloss, notes_clean)
		SELECT page_id, v, gloss, COALESCE(notes_clean, '') FROM words;

		INSERT INTO word_cognates (page_id, cognate_v, cognate_lang) VALUES (11, 'êl', 's');
		INSERT INTO word_relations (page_id, rel_type, target_v, target_lang) VALUES (12, 'combine', 'êl', 'n');
	`)
	if err != nil {
		t.Fatalf("seed db: %v", err)
	}
	_ = raw.Close()

	d, err := NewDatabase(dbPath)
	if err != nil {
		t.Fatalf("NewDatabase: %v", err)
	}
	defer func() { _ = d.Close() }()

	lateEra := "late"
	attested := "attested"
	neoOnly := "neo-reconstructed"

	lateRes, err := d.SearchFTSFiltered("star", nil, nil, &lateEra, &attested, 20)
	if err != nil {
		t.Fatalf("SearchFTSFiltered(late, attested) failed: %v", err)
	}
	if len(lateRes) != 3 {
		t.Fatalf("late attested count = %d, want 3 (p, q, s); got %+v", len(lateRes), lateRes)
	}

	neoRes, err := d.BrowseAlphabeticalFiltered(nil, nil, nil, &neoOnly, 1, 20)
	if err != nil {
		t.Fatalf("BrowseAlphabeticalFiltered(neo) failed: %v", err)
	}
	if neoRes.TotalCount != 1 || neoRes.Entries[0].V != "elenya" {
		t.Fatalf("neo browse = %+v, want [elenya]", neoRes)
	}

	matrix, err := d.GetCognateMatrix(11)
	if err != nil || matrix == nil {
		t.Fatalf("GetCognateMatrix(11) failed: %v", err)
	}
	if matrix.SharedRoot != "EL" {
		t.Errorf("SharedRoot = %q, want EL", matrix.SharedRoot)
	}
	if len(matrix.Rows) != 6 {
		t.Fatalf("matrix rows = %d, want 6; got %+v", len(matrix.Rows), matrix.Rows)
	}
	if matrix.Rows[0].PageID != 11 || matrix.Rows[0].RelationKind != "focus" {
		t.Errorf("rows[0] = %+v, want focus page 11", matrix.Rows[0])
	}
}

func TestParseSourcesXMLAndEntryCitations(t *testing.T) {
	xmlSample := `<?xml version="1.0" encoding="UTF-8"?>
<word-data version="0.8.14">
  <source name="Parma Eldalamberon #17" prefix="PE17" type="work">
    <cite>J.R.R. Tolkien, (editor) Christopher Gilson; 2007</cite>
    <notes>&lt;p&gt;The seventeenth issue of &lt;i&gt;Parma Eldalamberon&lt;/i&gt;.&lt;/p&gt;</notes>
  </source>
</word-data>`

	sources, err := ParseSourcesXML([]byte(xmlSample))
	if err != nil {
		t.Fatalf("ParseSourcesXML failed: %v", err)
	}
	if len(sources) != 1 || sources[0].Prefix != "PE17" || sources[0].SourceType != "work" {
		t.Fatalf("sources = %+v", sources)
	}
	if !strings.Contains(sources[0].Cite, "Christopher Gilson") || strings.Contains(sources[0].NotesClean, "<p>") {
		t.Errorf("unexpected cite/notes cleaning: %+v", sources[0])
	}

	dbPath := filepath.Join(t.TempDir(), "cite.db")
	raw, err := sql.Open("sqlite3", dbPath)
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	_, err = raw.Exec(`
		CREATE TABLE meta (key TEXT PRIMARY KEY, value TEXT NOT NULL);
		CREATE TABLE languages (id TEXT PRIMARY KEY, name TEXT NOT NULL, era TEXT, display_order INTEGER DEFAULT 0);
		CREATE TABLE words (
			page_id INTEGER PRIMARY KEY, v TEXT NOT NULL, l TEXT NOT NULL, speech TEXT, gloss TEXT,
			cat TEXT, mark TEXT, stem TEXT, from_v TEXT, tengwar TEXT, orthography TEXT,
			parent_page_id INTEGER, notes_raw TEXT, notes_clean TEXT, search_document TEXT
		);
		CREATE TABLE word_refs (id INTEGER PRIMARY KEY AUTOINCREMENT, page_id INTEGER NOT NULL, source TEXT NOT NULL, v TEXT, gloss TEXT);
		CREATE TABLE word_derivations (id INTEGER PRIMARY KEY AUTOINCREMENT, page_id INTEGER NOT NULL, source_v TEXT NOT NULL, source_lang TEXT, ref_source TEXT);
		CREATE TABLE word_cognates (id INTEGER PRIMARY KEY AUTOINCREMENT, page_id INTEGER NOT NULL, cognate_v TEXT NOT NULL, cognate_lang TEXT, ref_source TEXT);
		CREATE TABLE sources (prefix TEXT PRIMARY KEY, name TEXT NOT NULL, source_type TEXT, cite TEXT, notes_clean TEXT);

		INSERT INTO meta (key, value) VALUES ('dataset_version', '0.8.14');
		INSERT INTO words (page_id, v, l, speech, gloss) VALUES (3925225673, 'elen', 'q', 'n', 'star');
		INSERT INTO word_refs (page_id, source, v, gloss) VALUES (3925225673, 'PE17/67', 'elen', 'star');
		INSERT INTO sources (prefix, name, source_type, cite, notes_clean)
		VALUES ('PE17', 'Parma Eldalamberon #17', 'work', 'J.R.R. Tolkien, (editor) Christopher Gilson; 2007', 'The seventeenth issue of Parma Eldalamberon.');
	`)
	if err != nil {
		t.Fatalf("seed db: %v", err)
	}
	_ = raw.Close()

	d, err := NewDatabase(dbPath)
	if err != nil {
		t.Fatalf("NewDatabase: %v", err)
	}
	defer func() { _ = d.Close() }()

	detail, err := d.GetFullEntry(3925225673)
	if err != nil || detail == nil {
		t.Fatalf("GetFullEntry failed: %v", err)
	}
	if detail.EldamoURL != "https://eldamo.org/content/words/word-3925225673.html" {
		t.Errorf("EldamoURL = %q", detail.EldamoURL)
	}
	if detail.SourceDefs["PE17"].Name != "Parma Eldalamberon #17" {
		t.Errorf("SourceDefs = %+v", detail.SourceDefs)
	}

	cites, err := d.GetEntryCitations(3925225673)
	if err != nil || cites == nil {
		t.Fatalf("GetEntryCitations failed: %v", err)
	}
	if !strings.Contains(cites.Markdown, "word-3925225673.html") || !strings.Contains(cites.Markdown, "PE17/67") {
		t.Errorf("Markdown citation = %q", cites.Markdown)
	}
	if !strings.Contains(cites.BibTeX, "@misc{eldamo_3925225673") {
		t.Errorf("BibTeX citation = %q", cites.BibTeX)
	}
	if cites.CiteTolkienURL != "https://cite.digitaltolkien.com/" {
		t.Errorf("CiteTolkienURL = %q, want cite.digitaltolkien.com", cites.CiteTolkienURL)
	}
}

func TestParsePhonologyXMLAndSoundLawQueries(t *testing.T) {
	xmlSample := `<?xml version="1.0" encoding="UTF-8"?>
<word-data version="0.8.14">
  <word l="q" v="[ae], [ao] generally became [ē], [ō]" speech="phonetic-rule" page-id="9001">
    <rule l="q" rule="ē" from="ae" />
    <rule l="q" rule="ō" from="ao" />
  </word>
  <word l="q" v="mēna" speech="n" page-id="9002" gloss="region">
    <ref source="PE17/99" v="mēna" gloss="region">
      <deriv v="maenā" source="PE17/99">
        <rule-start stage="maena" />
        <rule-example l="q" from="ae" rule="ē" stage="mēna" />
      </deriv>
    </ref>
  </word>
</word-data>`

	rules, changes, err := ParsePhonologyXML([]byte(xmlSample))
	if err != nil {
		t.Fatalf("ParsePhonologyXML failed: %v", err)
	}
	if len(rules) != 2 || len(changes) != 1 {
		t.Fatalf("got %d rules, %d changes; want 2 and 1", len(rules), len(changes))
	}
	if changes[0].StartStage != "maena" || changes[0].ResultStage != "mēna" || changes[0].RuleFrom != "ae" || changes[0].RuleTo != "ē" {
		t.Errorf("unexpected sound change: %+v", changes[0])
	}

	dbPath := filepath.Join(t.TempDir(), "phon.db")
	raw, err := sql.Open("sqlite3", dbPath)
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	_, err = raw.Exec(`
		CREATE TABLE words (
			page_id INTEGER PRIMARY KEY, v TEXT NOT NULL, l TEXT NOT NULL, speech TEXT, gloss TEXT,
			cat TEXT, mark TEXT, stem TEXT, from_v TEXT, tengwar TEXT, orthography TEXT,
			parent_page_id INTEGER, notes_raw TEXT, notes_clean TEXT, search_document TEXT
		);
		CREATE TABLE word_refs (id INTEGER PRIMARY KEY AUTOINCREMENT, page_id INTEGER NOT NULL, source TEXT NOT NULL, v TEXT, gloss TEXT);
		CREATE TABLE word_derivations (id INTEGER PRIMARY KEY AUTOINCREMENT, page_id INTEGER NOT NULL, source_v TEXT NOT NULL, source_lang TEXT, ref_source TEXT);
		CREATE TABLE word_cognates (id INTEGER PRIMARY KEY AUTOINCREMENT, page_id INTEGER NOT NULL, cognate_v TEXT NOT NULL, cognate_lang TEXT, ref_source TEXT);
		CREATE TABLE phonetic_rules (id INTEGER PRIMARY KEY AUTOINCREMENT, rule_page_id INTEGER NOT NULL, lang TEXT NOT NULL, rule_from TEXT NOT NULL, rule_to TEXT NOT NULL, title TEXT NOT NULL);
		CREATE TABLE word_sound_changes (id INTEGER PRIMARY KEY AUTOINCREMENT, page_id INTEGER NOT NULL, deriv_source_v TEXT, start_stage TEXT, rule_lang TEXT NOT NULL, rule_from TEXT, rule_to TEXT NOT NULL, result_stage TEXT NOT NULL, step_order INTEGER DEFAULT 0, ref_source TEXT);

		INSERT INTO words (page_id, v, l, speech, gloss) VALUES
			(9001, '[ae], [ao] generally became [ē], [ō]', 'q', 'phonetic-rule', ''),
			(9002, 'mēna', 'q', 'n', 'region');
		INSERT INTO phonetic_rules (rule_page_id, lang, rule_from, rule_to, title) VALUES
			(9001, 'q', 'ae', 'ē', '[ae], [ao] generally became [ē], [ō]');
		INSERT INTO word_sound_changes (page_id, deriv_source_v, start_stage, rule_lang, rule_from, rule_to, result_stage, step_order, ref_source) VALUES
			(9002, 'maenā', 'maena', 'q', 'ae', 'ē', 'mēna', 0, 'PE17/99');
	`)
	if err != nil {
		t.Fatalf("seed db: %v", err)
	}
	_ = raw.Close()

	d, err := NewDatabase(dbPath)
	if err != nil {
		t.Fatalf("NewDatabase: %v", err)
	}
	defer func() { _ = d.Close() }()

	detail, err := d.GetFullEntry(9002)
	if err != nil || detail == nil || len(detail.SoundChanges) != 1 {
		t.Fatalf("GetFullEntry sound changes = %+v, err=%v", detail, err)
	}
	if detail.SoundChanges[0].RulePageID == nil || *detail.SoundChanges[0].RulePageID != 9001 {
		t.Errorf("sound change rule link failed: %+v", detail.SoundChanges[0])
	}

	langQ := "q"
	listed, err := d.ListPhoneticRules(&langQ, nil, 20)
	if err != nil || len(listed) != 1 || listed[0].ExampleCount != 1 {
		t.Fatalf("ListPhoneticRules = (%+v, %v), want 1 rule with 1 example", listed, err)
	}

	exs, err := d.GetSoundLawExamples(9001, 1, 20)
	if err != nil || exs.TotalCount != 1 || len(exs.Examples) != 1 || exs.Examples[0].Entry.V != "mēna" {
		t.Fatalf("GetSoundLawExamples = (%+v, %v), want mēna", exs, err)
	}
}
