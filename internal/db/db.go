package db

import (
	"database/sql"
	"encoding/binary"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strings"

	_ "modernc.org/sqlite"
	_ "modernc.org/sqlite/vec"
)

type WordEntry struct {
	PageID       int64  `json:"page_id"`
	V            string `json:"v"`
	L            string `json:"l"`
	Speech       string `json:"speech"`
	Gloss        string `json:"gloss"`
	Cat          string `json:"cat"`
	Mark         string `json:"mark"`
	Stem         string `json:"stem"`
	FromV        string `json:"from_v"`
	Tengwar      string `json:"tengwar"`
	Orthography  string `json:"orthography"`
	ParentPageID *int64 `json:"parent_page_id,omitempty"`
	NotesClean   string `json:"notes_clean"`
	NotesRaw     string `json:"notes_raw"`
}

type SearchResult struct {
	Entry WordEntry `json:"entry"`
	Score float64   `json:"score"`
}

type BrowseResult struct {
	Entries    []WordEntry `json:"entries"`
	TotalCount int64       `json:"total_count"`
	Page       int         `json:"page"`
	PageSize   int         `json:"page_size"`
}

type WordRef struct {
	Source string `json:"source"`
	V      string `json:"v"`
	Gloss  string `json:"gloss"`
}

type WordDerivation struct {
	SourceV        string  `json:"source_v"`
	SourceLang     *string `json:"source_lang,omitempty"`
	RefSource      *string `json:"ref_source,omitempty"`
	ResolvedPageID *int64  `json:"resolved_page_id,omitempty"`
}

type WordCognate struct {
	CognateV       string  `json:"cognate_v"`
	CognateLang    *string `json:"cognate_lang,omitempty"`
	RefSource      *string `json:"ref_source,omitempty"`
	ResolvedPageID *int64  `json:"resolved_page_id,omitempty"`
}

type WordElement struct {
	ElementV       string `json:"element_v"`
	ElementLang    string `json:"element_lang"`
	Form           string `json:"form,omitempty"`
	Mark           string `json:"mark,omitempty"`
	Position       int    `json:"position"`
	ResolvedPageID *int64 `json:"resolved_page_id,omitempty"`
	ResolvedGloss  string `json:"resolved_gloss,omitempty"`
}

type WordInflection struct {
	Form      string `json:"form"`
	SurfaceV  string `json:"surface_v"`
	RefSource string `json:"ref_source,omitempty"`
	Gloss     string `json:"gloss,omitempty"`
	Variant   string `json:"variant,omitempty"`
}

type WordRelation struct {
	RelType        string `json:"rel_type"`
	TargetV        string `json:"target_v"`
	TargetLang     string `json:"target_lang"`
	Mark           string `json:"mark,omitempty"`
	ResolvedPageID *int64 `json:"resolved_page_id,omitempty"`
	ResolvedGloss  string `json:"resolved_gloss,omitempty"`
}

type WordSoundChange struct {
	DerivSourceV string `json:"deriv_source_v,omitempty"`
	StartStage   string `json:"start_stage,omitempty"`
	RuleLang     string `json:"rule_lang"`
	RuleFrom     string `json:"rule_from,omitempty"`
	RuleTo       string `json:"rule_to"`
	ResultStage  string `json:"result_stage"`
	StepOrder    int    `json:"step_order"`
	RefSource    string `json:"ref_source,omitempty"`
	RulePageID   *int64 `json:"rule_page_id,omitempty"`
	RuleTitle    string `json:"rule_title,omitempty"`
}

type PhoneticRuleSummary struct {
	RulePageID   int64  `json:"rule_page_id"`
	Lang         string `json:"lang"`
	Title        string `json:"title"`
	RuleFrom     string `json:"rule_from"`
	RuleTo       string `json:"rule_to"`
	ExampleCount int    `json:"example_count"`
}

type SoundLawExample struct {
	Entry        WordEntry `json:"entry"`
	DerivSourceV string    `json:"deriv_source_v,omitempty"`
	StartStage   string    `json:"start_stage,omitempty"`
	ResultStage  string    `json:"result_stage"`
	RuleFrom     string    `json:"rule_from,omitempty"`
	RuleTo       string    `json:"rule_to"`
	RefSource    string    `json:"ref_source,omitempty"`
}

type SoundLawExamplesResult struct {
	Rule       *PhoneticRuleSummary `json:"rule,omitempty"`
	Examples   []SoundLawExample    `json:"examples"`
	TotalCount int64                `json:"total_count"`
	Page       int                  `json:"page"`
	PageSize   int                  `json:"page_size"`
}

type CognateMatrixRow struct {
	PageID       int64  `json:"page_id"`
	V            string `json:"v"`
	L            string `json:"l"`
	LangName     string `json:"lang_name"`
	Era          string `json:"era"`
	Speech       string `json:"speech"`
	Gloss        string `json:"gloss"`
	Mark         string `json:"mark,omitempty"`
	RelationKind string `json:"relation_kind"`
}

type CognateMatrix struct {
	FocusEntry WordEntry          `json:"focus_entry"`
	SharedRoot string             `json:"shared_root,omitempty"`
	Rows       []CognateMatrixRow `json:"rows"`
}

type FullEntryDetail struct {
	Entry           WordEntry                   `json:"entry"`
	Refs            []WordRef                   `json:"refs"`
	Derivations     []WordDerivation            `json:"derivations"`
	Cognates        []WordCognate               `json:"cognates"`
	Children        []WordEntry                 `json:"children"`
	Elements        []WordElement               `json:"elements,omitempty"`
	UsedInCompounds []WordEntry                 `json:"used_in_compounds,omitempty"`
	UsedInCount     int                         `json:"used_in_count,omitempty"`
	Inflections     []WordInflection            `json:"inflections,omitempty"`
	Relations       []WordRelation              `json:"relations,omitempty"`
	SoundChanges    []WordSoundChange           `json:"sound_changes,omitempty"`
	SourceDefs      map[string]SourceDefinition `json:"source_defs,omitempty"`
	EldamoURL       string                      `json:"eldamo_url,omitempty"`
}

// CitationBundle holds ready-to-copy scholarly citations for an Eldamo lexicon entry.
type CitationBundle struct {
	PageID          int64  `json:"page_id"`
	EldamoURL       string `json:"eldamo_url"`
	CiteTolkienURL  string `json:"cite_tolkien_url,omitempty"`
	DatasetVersion  string `json:"dataset_version"`
	Markdown        string `json:"markdown"`
	Plain           string `json:"plain"`
	BibTeX          string `json:"bibtex"`
}

type LanguageMeta struct {
	ID           string `json:"id"`
	Name         string `json:"name"`
	Era          string `json:"era"`
	DisplayOrder int    `json:"display_order"`
}

type Category struct {
	ID         string `json:"id"`
	GroupID    string `json:"group_id"`
	GroupLabel string `json:"group_label"`
	Num        string `json:"num"`
	Label      string `json:"label"`
	WordCount  int    `json:"word_count"`
}

type CategoryGroup struct {
	GroupID    string     `json:"group_id"`
	GroupLabel string     `json:"group_label"`
	Categories []Category `json:"categories"`
}

type SourceMeta struct {
	Source    string `json:"source"`
	WordCount int    `json:"word_count"`
}

type DBInfo struct {
	Exists         bool   `json:"exists"`
	Path           string `json:"path"`
	WordCount      int    `json:"word_count"`
	LanguageCount  int    `json:"language_count"`
	EmbeddingModel string `json:"embedding_model"`
	SizeBytes      int64  `json:"size_bytes"`
	DatasetVersion string `json:"dataset_version"`
	DatasetSHA256  string `json:"dataset_sha256"`
	BuiltAt        string `json:"built_at"`
}

func (d *Database) GetInfo() DBInfo {
	info := DBInfo{
		Exists: true,
		Path:   d.dbPath,
	}
	if fi, err := os.Stat(d.dbPath); err == nil {
		info.SizeBytes = fi.Size()
	}
	_ = d.db.QueryRow("SELECT COUNT(*) FROM words").Scan(&info.WordCount)
	_ = d.db.QueryRow("SELECT COUNT(*) FROM languages").Scan(&info.LanguageCount)
	_ = d.db.QueryRow("SELECT value FROM meta WHERE key = 'embedding_model'").Scan(&info.EmbeddingModel)
	_ = d.db.QueryRow("SELECT value FROM meta WHERE key = 'dataset_version'").Scan(&info.DatasetVersion)
	_ = d.db.QueryRow("SELECT value FROM meta WHERE key = 'dataset_sha256'").Scan(&info.DatasetSHA256)
	_ = d.db.QueryRow("SELECT value FROM meta WHERE key = 'built_at'").Scan(&info.BuiltAt)
	return info
}

type Database struct {
	dbPath string
	db     *sql.DB
}

func ResolveDBPath() string {
	cwd, err := os.Getwd()
	if err == nil {
		p1 := filepath.Join(cwd, "dist", "eldamo.db")
		if _, err := os.Stat(p1); err == nil {
			return p1
		}
		p2 := filepath.Join(filepath.Dir(cwd), "dist", "eldamo.db")
		if _, err := os.Stat(p2); err == nil {
			return p2
		}
	}
	fallback := filepath.Join("dist", "eldamo.db")
	if _, err := os.Stat(fallback); err == nil {
		return fallback
	}

	if configDir, err := os.UserConfigDir(); err == nil {
		userDB := filepath.Join(configDir, "eldamo-app", "eldamo.db")
		if _, err := os.Stat(userDB); err == nil {
			return userDB
		}
	}

	return ""
}

func GetWritableDBPath() string {
	// In development / local workspace, prefer dist/eldamo.db if dist dir is writable
	cwd, err := os.Getwd()
	if err == nil {
		distDir := filepath.Join(cwd, "dist")
		if err := os.MkdirAll(distDir, 0755); err == nil {
			testFile := filepath.Join(distDir, ".write_test")
			if err := os.WriteFile(testFile, []byte("test"), 0644); err == nil {
				_ = os.Remove(testFile)
				return filepath.Join(distDir, "eldamo.db")
			}
		}
	}

	// In packaged desktop apps, write to user app data directory (~/Library/Application Support/eldamo-app/eldamo.db on macOS)
	configDir, err := os.UserConfigDir()
	if err != nil {
		return filepath.Join(".", "eldamo.db")
	}
	appDir := filepath.Join(configDir, "eldamo-app")
	_ = os.MkdirAll(appDir, 0755)
	return filepath.Join(appDir, "eldamo.db")
}

func NewDatabase(dbPath string) (*Database, error) {
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, fmt.Errorf("failed to open sqlite database: %w", err)
	}

	return &Database{
		dbPath: dbPath,
		db:     db,
	}, nil
}

func (d *Database) Close() error {
	if d.db != nil {
		return d.db.Close()
	}
	return nil
}

func (d *Database) GetLanguages() ([]LanguageMeta, error) {
	rows, err := d.db.Query("SELECT id, name, COALESCE(era, ''), COALESCE(display_order, 0) FROM languages ORDER BY display_order ASC, name ASC")
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	var langs []LanguageMeta
	for rows.Next() {
		var l LanguageMeta
		if err := rows.Scan(&l.ID, &l.Name, &l.Era, &l.DisplayOrder); err != nil {
			return nil, err
		}
		langs = append(langs, l)
	}
	return langs, nil
}

func sanitizeFTSQuery(raw string) string {
	cleaned := strings.Map(func(r rune) rune {
		if strings.ContainsRune(`"'*:-+()^~`, r) {
			return ' '
		}
		return r
	}, raw)
	trimmed := strings.TrimSpace(cleaned)
	if trimmed == "" {
		return ""
	}
	words := strings.Fields(trimmed)
	for i, w := range words {
		words[i] = w + "*"
	}
	return strings.Join(words, " ")
}

func (d *Database) SearchFTS(query string, lang *string, speech *string, limit int) ([]SearchResult, error) {
	return d.SearchFTSFiltered(query, lang, speech, nil, nil, limit)
}

func appendStratigraphySQL(where *[]string, args *[]any, era *string, reliability *string) {
	if era != nil {
		if e := strings.ToLower(strings.TrimSpace(*era)); e != "" && e != "all" {
			*where = append(*where, "COALESCE(lang_f.era, '') = ?")
			*args = append(*args, e)
		}
	}
	if reliability != nil {
		switch strings.ToLower(strings.TrimSpace(*reliability)) {
		case "attested":
			*where = append(*where, "COALESCE(lang_f.era, '') != 'neo'")
			*where = append(*where, "COALESCE(w.mark, '') NOT LIKE '%!%'")
			*where = append(*where, "COALESCE(w.mark, '') NOT LIKE '%^%'")
			*where = append(*where, "COALESCE(w.mark, '') NOT LIKE '%*%'")
			*where = append(*where, "COALESCE(w.mark, '') NOT LIKE '%-%'")
		case "no-neo":
			*where = append(*where, "COALESCE(lang_f.era, '') != 'neo'")
			*where = append(*where, "COALESCE(w.mark, '') NOT LIKE '%!%'")
		case "neo-reconstructed":
			*where = append(*where, "(COALESCE(lang_f.era, '') = 'neo' OR COALESCE(w.mark, '') LIKE '%!%' OR COALESCE(w.mark, '') LIKE '%*%' OR COALESCE(w.mark, '') LIKE '%^%')")
		}
	}
}

func (d *Database) SearchFTSFiltered(query string, lang *string, speech *string, era *string, reliability *string, limit int) ([]SearchResult, error) {
	ftsQuery := sanitizeFTSQuery(query)
	if ftsQuery == "" {
		return []SearchResult{}, nil
	}

	where := []string{"word_fts MATCH ?"}
	args := []any{ftsQuery}

	if lang != nil && *lang != "" {
		where = append(where, "w.l = ?")
		args = append(args, *lang)
	}
	if speech != nil && *speech != "" {
		where = append(where, "w.speech = ?")
		args = append(args, *speech)
	}
	useLangJoin := d.hasTable("languages")
	langJoin := ""
	if useLangJoin {
		langJoin = "LEFT JOIN languages lang_f ON lang_f.id = w.l"
		appendStratigraphySQL(&where, &args, era, reliability)
	}

	sqlStr := `SELECT w.page_id, w.v, w.l, COALESCE(w.speech, ''), COALESCE(w.gloss, ''), COALESCE(w.cat, ''), COALESCE(w.mark, ''), COALESCE(w.stem, ''), COALESCE(w.from_v, ''), COALESCE(w.tengwar, ''), COALESCE(w.orthography, ''), w.parent_page_id, COALESCE(w.notes_clean, ''), COALESCE(w.notes_raw, ''), f.rank
              FROM word_fts f
              JOIN words w ON f.rowid = w.page_id
              ` + langJoin + `
              WHERE ` + strings.Join(where, " AND ") + `
              ORDER BY rank LIMIT ?`
	args = append(args, limit)

	rows, err := d.db.Query(sqlStr, args...)
	if err != nil {
		return []SearchResult{}, nil
	}
	defer func() { _ = rows.Close() }()

	var results []SearchResult
	for rows.Next() {
		var entry WordEntry
		var parentID sql.NullInt64
		var rank float64

		err := rows.Scan(
			&entry.PageID, &entry.V, &entry.L, &entry.Speech, &entry.Gloss,
			&entry.Cat, &entry.Mark, &entry.Stem, &entry.FromV, &entry.Tengwar,
			&entry.Orthography, &parentID, &entry.NotesClean, &entry.NotesRaw, &rank,
		)
		if err != nil {
			return nil, err
		}

		if parentID.Valid {
			entry.ParentPageID = &parentID.Int64
		}

		results = append(results, SearchResult{
			Entry: entry,
			Score: -rank,
		})
	}

	return results, nil
}

// NormalizeL2 returns a unit-length L2-normalized copy of vec.
// Zero-norm or empty vectors are returned unchanged without NaNs.
func NormalizeL2(vec []float32) []float32 {
	if len(vec) == 0 {
		return nil
	}
	var sumSq float64
	for _, v := range vec {
		sumSq += float64(v) * float64(v)
	}
	out := make([]float32, len(vec))
	if sumSq == 0 {
		copy(out, vec)
		return out
	}
	invNorm := 1.0 / math.Sqrt(sumSq)
	for i, v := range vec {
		out[i] = float32(float64(v) * invNorm)
	}
	return out
}

// L2DistanceToCosineSimilarity converts sqlite-vec's default L2 (Euclidean)
// distance between unit-normalized vectors into cosine similarity in [0, 1].
// For unit vectors u, v: ||u - v||_2^2 = 2 * (1 - cos(u, v)) => cos(u, v) = 1 - d^2 / 2.
func L2DistanceToCosineSimilarity(distance float64) float64 {
	if math.IsNaN(distance) || math.IsInf(distance, 0) {
		return 0.0
	}
	sim := 1.0 - (distance*distance)/2.0
	if sim < 0.0 {
		return 0.0
	}
	if sim > 1.0 {
		return 1.0
	}
	return sim
}

func serializeFloat32(vec []float32) []byte {
	buf := make([]byte, len(vec)*4)
	for i, v := range vec {
		u := math.Float32bits(v)
		binary.LittleEndian.PutUint32(buf[i*4:], u)
	}
	return buf
}

var nonLexicalSpeeches = map[string]bool{
	"phonetic-rule": true,
	"phonetics":     true,
	"phoneme":       true,
	"grammar":       true,
}

func isNonLexicalSpeech(speech string) bool {
	return nonLexicalSpeeches[strings.ToLower(strings.TrimSpace(speech))]
}

func eraTiebreakBoost(era string) float64 {
	switch strings.ToLower(strings.TrimSpace(era)) {
	case "late":
		return 0.03
	case "neo":
		return 0.015
	case "early":
		return -0.025
	default:
		return 0.0
	}
}

func (d *Database) SearchVector(queryVector []float32, limit int) ([]SearchResult, error) {
	return d.searchVectorInternal(queryVector, "", limit)
}

// SearchVectorHybrid performs semantic KNN vector search, excludes non-lexical
// entries (phonetic rules, phonemes, grammar notes), and applies a gentle
// era-tier and FTS5 hybrid RRF tiebreaker while preserving honest cosine
// similarity in SearchResult.Score.
func (d *Database) SearchVectorHybrid(queryVector []float32, query string, limit int) ([]SearchResult, error) {
	return d.searchVectorInternal(queryVector, query, limit)
}

func (d *Database) searchVectorInternal(queryVector []float32, query string, limit int) ([]SearchResult, error) {
	if len(queryVector) == 0 {
		return []SearchResult{}, nil
	}
	if limit <= 0 {
		limit = 25
	}

	rawBytes := serializeFloat32(NormalizeL2(queryVector))

	// Over-fetch so filtering out non-lexical entries and re-ranking still yields `limit` matches.
	fetchK := limit * 3
	if fetchK < limit+30 {
		fetchK = limit + 30
	}
	if fetchK > 400 {
		fetchK = 400
	}

	eraSelect := "''"
	langJoin := ""
	if d.hasTable("languages") {
		eraSelect = "COALESCE(l.era, '')"
		langJoin = "LEFT JOIN languages l ON l.id = w.l"
	}

	sqlStr := `SELECT w.page_id, w.v, w.l, COALESCE(w.speech, ''), COALESCE(w.gloss, ''), COALESCE(w.cat, ''), COALESCE(w.mark, ''), COALESCE(w.stem, ''), COALESCE(w.from_v, ''), COALESCE(w.tengwar, ''), COALESCE(w.orthography, ''), w.parent_page_id, COALESCE(w.notes_clean, ''), COALESCE(w.notes_raw, ''), v.distance, ` + eraSelect + `
              FROM word_vectors v
              JOIN words w ON v.page_id = w.page_id
              ` + langJoin + `
              WHERE v.embedding MATCH ? AND k = ?
              ORDER BY v.distance`

	rows, err := d.db.Query(sqlStr, rawBytes, fetchK)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	// Optional fast FTS5 lookup for hybrid RRF boost when raw text query is supplied.
	var ftsRankByID map[int64]int
	if strings.TrimSpace(query) != "" {
		ftsLimit := limit
		if ftsLimit < 30 {
			ftsLimit = 30
		}
		if ftsLimit > 50 {
			ftsLimit = 50
		}
		if ftsRes, ftsErr := d.SearchFTS(query, nil, nil, ftsLimit); ftsErr == nil && len(ftsRes) > 0 {
			ftsRankByID = make(map[int64]int, len(ftsRes))
			for idx, fr := range ftsRes {
				if _, seen := ftsRankByID[fr.Entry.PageID]; !seen {
					ftsRankByID[fr.Entry.PageID] = idx
				}
			}
		}
	}

	type rankedResult struct {
		result    SearchResult
		rankScore float64
	}
	var candidates []rankedResult

	for rows.Next() {
		var entry WordEntry
		var parentID sql.NullInt64
		var distance float64
		var era string

		err := rows.Scan(
			&entry.PageID, &entry.V, &entry.L, &entry.Speech, &entry.Gloss,
			&entry.Cat, &entry.Mark, &entry.Stem, &entry.FromV, &entry.Tengwar,
			&entry.Orthography, &parentID, &entry.NotesClean, &entry.NotesRaw, &distance, &era,
		)
		if err != nil {
			return nil, err
		}
		if isNonLexicalSpeech(entry.Speech) {
			continue
		}

		if parentID.Valid {
			entry.ParentPageID = &parentID.Int64
		}

		cosSim := L2DistanceToCosineSimilarity(distance)
		rankScore := cosSim + eraTiebreakBoost(era)
		if ftsRankByID != nil {
			if ftsRank, ok := ftsRankByID[entry.PageID]; ok {
				rankScore += 0.06 / (1.0 + float64(ftsRank)/5.0)
			}
		}

		candidates = append(candidates, rankedResult{
			result: SearchResult{
				Entry: entry,
				Score: cosSim,
			},
			rankScore: rankScore,
		})
	}

	sort.SliceStable(candidates, func(i, j int) bool {
		if math.Abs(candidates[i].rankScore-candidates[j].rankScore) > 1e-9 {
			return candidates[i].rankScore > candidates[j].rankScore
		}
		return candidates[i].result.Score > candidates[j].result.Score
	})

	if len(candidates) > limit {
		candidates = candidates[:limit]
	}

	results := make([]SearchResult, len(candidates))
	for i, c := range candidates {
		results[i] = c.result
	}
	return results, nil
}

func (d *Database) BrowseAlphabetical(letter *string, lang *string, page int, pageSize int) (BrowseResult, error) {
	return d.BrowseAlphabeticalFiltered(letter, lang, nil, nil, page, pageSize)
}

func (d *Database) BrowseAlphabeticalFiltered(letter *string, lang *string, era *string, reliability *string, page int, pageSize int) (BrowseResult, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 50
	}
	offset := (page - 1) * pageSize

	var whereClauses []string
	var params []any

	if lang != nil && *lang != "" {
		whereClauses = append(whereClauses, "w.l = ?")
		params = append(params, *lang)
	}

	if letter != nil && *letter != "" && *letter != "ALL" {
		whereClauses = append(whereClauses, "lower(w.v) LIKE ?")
		params = append(params, strings.ToLower(*letter)+"%")
	}

	langJoin := ""
	if d.hasTable("languages") {
		langJoin = "LEFT JOIN languages lang_f ON lang_f.id = w.l"
		appendStratigraphySQL(&whereClauses, &params, era, reliability)
	}

	whereSQL := ""
	if len(whereClauses) > 0 {
		whereSQL = "WHERE " + strings.Join(whereClauses, " AND ")
	}

	countSQL := fmt.Sprintf("SELECT COUNT(*) FROM words w %s %s", langJoin, whereSQL)
	var totalCount int64
	err := d.db.QueryRow(countSQL, params...).Scan(&totalCount)
	if err != nil {
		return BrowseResult{}, err
	}

	querySQL := fmt.Sprintf(`SELECT w.page_id, w.v, w.l, COALESCE(w.speech, ''), COALESCE(w.gloss, ''), COALESCE(w.cat, ''), COALESCE(w.mark, ''), COALESCE(w.stem, ''), COALESCE(w.from_v, ''), COALESCE(w.tengwar, ''), COALESCE(w.orthography, ''), w.parent_page_id, COALESCE(w.notes_clean, ''), COALESCE(w.notes_raw, '')
                           FROM words w %s %s ORDER BY lower(w.v) ASC, w.page_id ASC LIMIT ? OFFSET ?`, langJoin, whereSQL)

	queryParams := append(append([]any{}, params...), pageSize, offset)
	rows, err := d.db.Query(querySQL, queryParams...)
	if err != nil {
		return BrowseResult{}, err
	}
	defer func() { _ = rows.Close() }()

	var entries []WordEntry
	for rows.Next() {
		var entry WordEntry
		var parentID sql.NullInt64

		err := rows.Scan(
			&entry.PageID, &entry.V, &entry.L, &entry.Speech, &entry.Gloss,
			&entry.Cat, &entry.Mark, &entry.Stem, &entry.FromV, &entry.Tengwar,
			&entry.Orthography, &parentID, &entry.NotesClean, &entry.NotesRaw,
		)
		if err != nil {
			return BrowseResult{}, err
		}

		if parentID.Valid {
			entry.ParentPageID = &parentID.Int64
		}

		entries = append(entries, entry)
	}

	return BrowseResult{
		Entries:    entries,
		TotalCount: totalCount,
		Page:       page,
		PageSize:   pageSize,
	}, nil
}

func (d *Database) GetFullEntry(pageID int64) (*FullEntryDetail, error) {
	var entry WordEntry
	var parentID sql.NullInt64

	row := d.db.QueryRow(`SELECT page_id, v, l, COALESCE(speech, ''), COALESCE(gloss, ''), COALESCE(cat, ''), COALESCE(mark, ''), COALESCE(stem, ''), COALESCE(from_v, ''), COALESCE(tengwar, ''), COALESCE(orthography, ''), parent_page_id, COALESCE(notes_clean, ''), COALESCE(notes_raw, '')
                          FROM words WHERE page_id = ?`, pageID)

	err := row.Scan(
		&entry.PageID, &entry.V, &entry.L, &entry.Speech, &entry.Gloss,
		&entry.Cat, &entry.Mark, &entry.Stem, &entry.FromV, &entry.Tengwar,
		&entry.Orthography, &parentID, &entry.NotesClean, &entry.NotesRaw,
	)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	if parentID.Valid {
		entry.ParentPageID = &parentID.Int64
	}

	// Fetch refs
	refsRows, err := d.db.Query("SELECT COALESCE(source, ''), COALESCE(v, ''), COALESCE(gloss, '') FROM word_refs WHERE page_id = ?", pageID)
	if err != nil {
		return nil, err
	}
	defer func() { _ = refsRows.Close() }()

	var refs []WordRef
	for refsRows.Next() {
		var r WordRef
		if err := refsRows.Scan(&r.Source, &r.V, &r.Gloss); err != nil {
			return nil, err
		}
		refs = append(refs, r)
	}

	// Fetch derivations with cross-reference resolution
	derivRows, err := d.db.Query(`
		SELECT COALESCE(d.source_v, ''), d.source_lang, d.ref_source, w.page_id
		FROM word_derivations d
		LEFT JOIN words w ON w.v = d.source_v AND (d.source_lang IS NULL OR d.source_lang = '' OR w.l = d.source_lang)
		WHERE d.page_id = ?
		GROUP BY d.id`, pageID)
	if err != nil {
		return nil, err
	}
	defer func() { _ = derivRows.Close() }()

	var derivations []WordDerivation
	for derivRows.Next() {
		var dev WordDerivation
		var sLang, rSrc sql.NullString
		var resPID sql.NullInt64
		if err := derivRows.Scan(&dev.SourceV, &sLang, &rSrc, &resPID); err != nil {
			return nil, err
		}
		if sLang.Valid {
			dev.SourceLang = &sLang.String
		}
		if rSrc.Valid {
			dev.RefSource = &rSrc.String
		}
		if resPID.Valid {
			dev.ResolvedPageID = &resPID.Int64
		}
		derivations = append(derivations, dev)
	}

	// Fetch cognates with cross-reference resolution
	cogRows, err := d.db.Query(`
		SELECT COALESCE(c.cognate_v, ''), c.cognate_lang, c.ref_source, w.page_id
		FROM word_cognates c
		LEFT JOIN words w ON w.v = c.cognate_v AND (c.cognate_lang IS NULL OR c.cognate_lang = '' OR w.l = c.cognate_lang)
		WHERE c.page_id = ?
		GROUP BY c.id`, pageID)
	if err != nil {
		return nil, err
	}
	defer func() { _ = cogRows.Close() }()

	var cognates []WordCognate
	for cogRows.Next() {
		var cog WordCognate
		var cLang, rSrc sql.NullString
		var resPID sql.NullInt64
		if err := cogRows.Scan(&cog.CognateV, &cLang, &rSrc, &resPID); err != nil {
			return nil, err
		}
		if cLang.Valid {
			cog.CognateLang = &cLang.String
		}
		if rSrc.Valid {
			cog.RefSource = &rSrc.String
		}
		if resPID.Valid {
			cog.ResolvedPageID = &resPID.Int64
		}
		cognates = append(cognates, cog)
	}

	// Fetch children
	childRows, err := d.db.Query(`SELECT page_id, v, l, COALESCE(speech, ''), COALESCE(gloss, ''), COALESCE(cat, ''), COALESCE(mark, ''), COALESCE(stem, ''), COALESCE(from_v, ''), COALESCE(tengwar, ''), COALESCE(orthography, ''), parent_page_id, COALESCE(notes_clean, ''), COALESCE(notes_raw, '')
                                  FROM words WHERE parent_page_id = ?`, pageID)
	if err != nil {
		return nil, err
	}
	defer func() { _ = childRows.Close() }()

	var children []WordEntry
	for childRows.Next() {
		var cWord WordEntry
		var cParentID sql.NullInt64
		err := childRows.Scan(
			&cWord.PageID, &cWord.V, &cWord.L, &cWord.Speech, &cWord.Gloss,
			&cWord.Cat, &cWord.Mark, &cWord.Stem, &cWord.FromV, &cWord.Tengwar,
			&cWord.Orthography, &cParentID, &cWord.NotesClean, &cWord.NotesRaw,
		)
		if err != nil {
			return nil, err
		}
		if cParentID.Valid {
			cWord.ParentPageID = &cParentID.Int64
		}
		children = append(children, cWord)
	}

	// Optional morphology enrichment (backward-compatible with older eldamo.db files).
	var elements []WordElement
	var usedInCompounds []WordEntry
	var usedInCount int
	if d.hasTable("word_elements") {
		elRows, elErr := d.db.Query(`
			SELECT e.element_v, e.element_lang, COALESCE(e.form, ''), COALESCE(e.mark, ''), COALESCE(e.position, 0),
			       w.page_id, COALESCE(w.gloss, '')
			FROM word_elements e
			LEFT JOIN words w ON w.v = e.element_v AND (e.element_lang = '' OR w.l = e.element_lang)
			WHERE e.page_id = ?
			GROUP BY e.id
			ORDER BY e.position ASC, e.id ASC`, pageID)
		if elErr == nil {
			defer func() { _ = elRows.Close() }()
			for elRows.Next() {
				var el WordElement
				var resPID sql.NullInt64
				if scanErr := elRows.Scan(&el.ElementV, &el.ElementLang, &el.Form, &el.Mark, &el.Position, &resPID, &el.ResolvedGloss); scanErr == nil {
					if resPID.Valid {
						el.ResolvedPageID = &resPID.Int64
					}
					elements = append(elements, el)
				}
			}
		}

		revRes, revErr := d.GetCompoundsByElement(entry.V, &entry.L, 1, 12)
		if revErr == nil && revRes.TotalCount > 0 {
			usedInCount = int(revRes.TotalCount)
			for _, c := range revRes.Entries {
				if c.PageID != entry.PageID {
					usedInCompounds = append(usedInCompounds, c)
				}
			}
		}
	}

	var inflections []WordInflection
	if d.hasTable("word_inflections") {
		infRows, infErr := d.db.Query(`
			SELECT form, surface_v, COALESCE(ref_source, ''), COALESCE(gloss, ''), COALESCE(variant, '')
			FROM word_inflections
			WHERE page_id = ?
			ORDER BY lower(form) ASC, lower(surface_v) ASC, id ASC`, pageID)
		if infErr == nil {
			defer func() { _ = infRows.Close() }()
			for infRows.Next() {
				var inf WordInflection
				if scanErr := infRows.Scan(&inf.Form, &inf.SurfaceV, &inf.RefSource, &inf.Gloss, &inf.Variant); scanErr == nil {
					inflections = append(inflections, inf)
				}
			}
		}
	}

	var relations []WordRelation
	if d.hasTable("word_relations") {
		relRows, relErr := d.db.Query(`
			SELECT r.rel_type, r.target_v, r.target_lang, COALESCE(r.mark, ''), w.page_id, COALESCE(w.gloss, '')
			FROM word_relations r
			LEFT JOIN words w ON w.v = r.target_v AND (r.target_lang = '' OR w.l = r.target_lang)
			WHERE r.page_id = ?
			GROUP BY r.id
			ORDER BY r.rel_type ASC, r.id ASC`, pageID)
		if relErr == nil {
			defer func() { _ = relRows.Close() }()
			for relRows.Next() {
				var rel WordRelation
				var resPID sql.NullInt64
				if scanErr := relRows.Scan(&rel.RelType, &rel.TargetV, &rel.TargetLang, &rel.Mark, &resPID, &rel.ResolvedGloss); scanErr == nil {
					if resPID.Valid {
						rel.ResolvedPageID = &resPID.Int64
					}
					relations = append(relations, rel)
				}
			}
		}
	}

	var sourceDefs map[string]SourceDefinition
	if len(refs) > 0 && d.hasTable("sources") {
		prefixes := make(map[string]struct{})
		for _, r := range refs {
			if p := extractSourcePrefix(r.Source); p != "" {
				prefixes[p] = struct{}{}
			}
		}
		if len(prefixes) > 0 {
			sourceDefs = make(map[string]SourceDefinition, len(prefixes))
			for p := range prefixes {
				if sd, sdErr := d.GetSourceDefinition(p); sdErr == nil && sd != nil {
					sourceDefs[p] = *sd
				}
			}
		}
	}

	var soundChanges []WordSoundChange
	if d.hasTable("word_sound_changes") {
		hasRules := d.hasTable("phonetic_rules")
		var scQuery string
		if hasRules {
			scQuery = `
				SELECT COALESCE(sc.deriv_source_v, ''), COALESCE(sc.start_stage, ''), sc.rule_lang,
				       COALESCE(sc.rule_from, ''), sc.rule_to, sc.result_stage, COALESCE(sc.step_order, 0),
				       COALESCE(sc.ref_source, ''), pr.rule_page_id, COALESCE(pr.title, '')
				FROM word_sound_changes sc
				LEFT JOIN phonetic_rules pr
				  ON pr.lang = sc.rule_lang AND pr.rule_to = sc.rule_to AND (sc.rule_from = '' OR pr.rule_from = sc.rule_from)
				WHERE sc.page_id = ?
				GROUP BY sc.id
				ORDER BY sc.step_order ASC, sc.id ASC`
		} else {
			scQuery = `
				SELECT COALESCE(deriv_source_v, ''), COALESCE(start_stage, ''), rule_lang,
				       COALESCE(rule_from, ''), rule_to, result_stage, COALESCE(step_order, 0),
				       COALESCE(ref_source, ''), NULL, ''
				FROM word_sound_changes
				WHERE page_id = ?
				ORDER BY step_order ASC, id ASC`
		}
		scRows, scErr := d.db.Query(scQuery, pageID)
		if scErr == nil {
			defer func() { _ = scRows.Close() }()
			for scRows.Next() {
				var sc WordSoundChange
				var rPID sql.NullInt64
				if scanErr := scRows.Scan(&sc.DerivSourceV, &sc.StartStage, &sc.RuleLang, &sc.RuleFrom, &sc.RuleTo, &sc.ResultStage, &sc.StepOrder, &sc.RefSource, &rPID, &sc.RuleTitle); scanErr == nil {
					if rPID.Valid {
						sc.RulePageID = &rPID.Int64
					}
					soundChanges = append(soundChanges, sc)
				}
			}
		}
	}

	eldamoURL := fmt.Sprintf("https://eldamo.org/content/words/word-%d.html", entry.PageID)

	return &FullEntryDetail{
		Entry:           entry,
		Refs:            refs,
		Derivations:     derivations,
		Cognates:        cognates,
		Children:        children,
		Elements:        elements,
		UsedInCompounds: usedInCompounds,
		UsedInCount:     usedInCount,
		Inflections:     inflections,
		Relations:       relations,
		SoundChanges:    soundChanges,
		SourceDefs:      sourceDefs,
		EldamoURL:       eldamoURL,
	}, nil
}

// ListPhoneticRules returns sound-change rules grouped by rule_page_id, ordered by attested example count.
func (d *Database) ListPhoneticRules(lang *string, query *string, limit int) ([]PhoneticRuleSummary, error) {
	if !d.hasTable("phonetic_rules") {
		return []PhoneticRuleSummary{}, nil
	}
	if limit <= 0 || limit > 300 {
		limit = 120
	}

	where := []string{"1=1"}
	var args []any
	if lang != nil && strings.TrimSpace(*lang) != "" {
		where = append(where, "pr.lang = ?")
		args = append(args, strings.TrimSpace(*lang))
	}
	if query != nil && strings.TrimSpace(*query) != "" {
		pat := "%" + strings.ToLower(strings.TrimSpace(*query)) + "%"
		where = append(where, "(lower(pr.title) LIKE ? OR lower(pr.rule_from) LIKE ? OR lower(pr.rule_to) LIKE ?)")
		args = append(args, pat, pat, pat)
	}

	hasChanges := d.hasTable("word_sound_changes")
	var sqlStr string
	if hasChanges {
		sqlStr = `
			SELECT pr.rule_page_id, pr.lang, pr.title,
			       GROUP_CONCAT(DISTINCT pr.rule_from) AS froms,
			       GROUP_CONCAT(DISTINCT pr.rule_to) AS tos,
			       COUNT(DISTINCT sc.page_id) AS ex_cnt
			FROM phonetic_rules pr
			LEFT JOIN word_sound_changes sc
			  ON sc.rule_lang = pr.lang AND sc.rule_to = pr.rule_to AND (sc.rule_from = '' OR sc.rule_from = pr.rule_from)
			WHERE ` + strings.Join(where, " AND ") + `
			GROUP BY pr.rule_page_id
			ORDER BY ex_cnt DESC, lower(pr.title) ASC
			LIMIT ?`
	} else {
		sqlStr = `
			SELECT pr.rule_page_id, pr.lang, pr.title,
			       GROUP_CONCAT(DISTINCT pr.rule_from) AS froms,
			       GROUP_CONCAT(DISTINCT pr.rule_to) AS tos,
			       0 AS ex_cnt
			FROM phonetic_rules pr
			WHERE ` + strings.Join(where, " AND ") + `
			GROUP BY pr.rule_page_id
			ORDER BY lower(pr.title) ASC
			LIMIT ?`
	}
	args = append(args, limit)

	rows, err := d.db.Query(sqlStr, args...)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	out := []PhoneticRuleSummary{}
	for rows.Next() {
		var r PhoneticRuleSummary
		var froms, tos sql.NullString
		if err := rows.Scan(&r.RulePageID, &r.Lang, &r.Title, &froms, &tos, &r.ExampleCount); err == nil {
			r.RuleFrom = froms.String
			r.RuleTo = tos.String
			out = append(out, r)
		}
	}
	return out, nil
}

// GetSoundLawExamples returns paginated attested words demonstrating a phonetic rule by rule_page_id.
func (d *Database) GetSoundLawExamples(rulePageID int64, page, pageSize int) (SoundLawExamplesResult, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 50
	}
	empty := SoundLawExamplesResult{Examples: []SoundLawExample{}, Page: page, PageSize: pageSize}
	if rulePageID <= 0 || !d.hasTable("phonetic_rules") || !d.hasTable("word_sound_changes") {
		return empty, nil
	}

	var rule PhoneticRuleSummary
	var froms, tos sql.NullString
	err := d.db.QueryRow(`
		SELECT rule_page_id, lang, title, GROUP_CONCAT(DISTINCT rule_from), GROUP_CONCAT(DISTINCT rule_to)
		FROM phonetic_rules
		WHERE rule_page_id = ?
		GROUP BY rule_page_id`, rulePageID).Scan(&rule.RulePageID, &rule.Lang, &rule.Title, &froms, &tos)
	if err == sql.ErrNoRows {
		return empty, nil
	}
	if err != nil {
		return empty, err
	}
	rule.RuleFrom = froms.String
	rule.RuleTo = tos.String

	var totalCount int64
	_ = d.db.QueryRow(`
		SELECT COUNT(DISTINCT w.page_id)
		FROM phonetic_rules pr
		JOIN word_sound_changes sc
		  ON sc.rule_lang = pr.lang AND sc.rule_to = pr.rule_to AND (sc.rule_from = '' OR sc.rule_from = pr.rule_from)
		JOIN words w ON w.page_id = sc.page_id
		WHERE pr.rule_page_id = ?`, rulePageID).Scan(&totalCount)
	rule.ExampleCount = int(totalCount)

	offset := (page - 1) * pageSize
	rows, err := d.db.Query(`
		SELECT w.page_id, w.v, w.l, COALESCE(w.speech, ''), COALESCE(w.gloss, ''), COALESCE(w.cat, ''),
		       COALESCE(w.mark, ''), COALESCE(w.stem, ''), COALESCE(w.from_v, ''), COALESCE(w.tengwar, ''),
		       COALESCE(w.orthography, ''), w.parent_page_id, COALESCE(w.notes_clean, ''), COALESCE(w.notes_raw, ''),
		       COALESCE(sc.deriv_source_v, ''), COALESCE(sc.start_stage, ''), sc.result_stage,
		       COALESCE(sc.rule_from, ''), sc.rule_to, COALESCE(sc.ref_source, '')
		FROM phonetic_rules pr
		JOIN word_sound_changes sc
		  ON sc.rule_lang = pr.lang AND sc.rule_to = pr.rule_to AND (sc.rule_from = '' OR sc.rule_from = pr.rule_from)
		JOIN words w ON w.page_id = sc.page_id
		WHERE pr.rule_page_id = ?
		GROUP BY w.page_id
		ORDER BY lower(w.v) ASC, w.page_id ASC
		LIMIT ? OFFSET ?`, rulePageID, pageSize, offset)
	if err != nil {
		return empty, err
	}
	defer func() { _ = rows.Close() }()

	examples := []SoundLawExample{}
	for rows.Next() {
		var ex SoundLawExample
		var parentID sql.NullInt64
		if scanErr := rows.Scan(
			&ex.Entry.PageID, &ex.Entry.V, &ex.Entry.L, &ex.Entry.Speech, &ex.Entry.Gloss, &ex.Entry.Cat,
			&ex.Entry.Mark, &ex.Entry.Stem, &ex.Entry.FromV, &ex.Entry.Tengwar,
			&ex.Entry.Orthography, &parentID, &ex.Entry.NotesClean, &ex.Entry.NotesRaw,
			&ex.DerivSourceV, &ex.StartStage, &ex.ResultStage, &ex.RuleFrom, &ex.RuleTo, &ex.RefSource,
		); scanErr != nil {
			return empty, scanErr
		}
		if parentID.Valid {
			ex.Entry.ParentPageID = &parentID.Int64
		}
		examples = append(examples, ex)
	}

	return SoundLawExamplesResult{
		Rule:       &rule,
		Examples:   examples,
		TotalCount: totalCount,
		Page:       page,
		PageSize:   pageSize,
	}, nil
}

func extractSourcePrefix(source string) string {
	trimmed := strings.TrimSpace(source)
	if trimmed == "" {
		return ""
	}
	if idx := strings.IndexAny(trimmed, "/ "); idx > 0 {
		return strings.TrimSpace(trimmed[:idx])
	}
	return trimmed
}

// GetSourceDefinition returns bibliographic metadata for a single Eldamo source prefix (e.g. "PE17", "LotR").
func (d *Database) GetSourceDefinition(prefix string) (*SourceDefinition, error) {
	p := strings.TrimSpace(prefix)
	if p == "" || !d.hasTable("sources") {
		return nil, nil
	}
	var sd SourceDefinition
	err := d.db.QueryRow(`
		SELECT prefix, name, COALESCE(source_type, ''), COALESCE(cite, ''), COALESCE(notes_clean, '')
		FROM sources WHERE prefix = ? LIMIT 1`, p).Scan(
		&sd.Prefix, &sd.Name, &sd.SourceType, &sd.Cite, &sd.NotesClean,
	)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	sd.EldamoURL = "https://eldamo.org/content/references/ref-" + sd.Prefix + ".html"
	return &sd, nil
}

// GetSourceDefinitions returns all ingested bibliographic <source> definitions sorted by prefix.
func (d *Database) GetSourceDefinitions() ([]SourceDefinition, error) {
	if !d.hasTable("sources") {
		return []SourceDefinition{}, nil
	}
	rows, err := d.db.Query(`
		SELECT prefix, name, COALESCE(source_type, ''), COALESCE(cite, ''), COALESCE(notes_clean, '')
		FROM sources ORDER BY lower(prefix) ASC`)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var out []SourceDefinition
	for rows.Next() {
		var sd SourceDefinition
		if err := rows.Scan(&sd.Prefix, &sd.Name, &sd.SourceType, &sd.Cite, &sd.NotesClean); err == nil {
			sd.EldamoURL = "https://eldamo.org/content/references/ref-" + sd.Prefix + ".html"
			out = append(out, sd)
		}
	}
	return out, nil
}

func bibtexEscape(s string) string {
	r := strings.NewReplacer("{", "\\{", "}", "\\}", "\"", "''")
	return r.Replace(strings.TrimSpace(s))
}

// GetEntryCitations builds copyable Markdown, Plain Text, and BibTeX scholarly citations
// with canonical eldamo.org permalinks and optional Cite Tolkien links.
func (d *Database) GetEntryCitations(pageID int64) (*CitationBundle, error) {
	detail, err := d.GetFullEntry(pageID)
	if err != nil || detail == nil {
		return nil, err
	}

	info := d.GetInfo()
	dsVersion := strings.TrimSpace(info.DatasetVersion)
	if dsVersion == "" {
		dsVersion = "0.8.14"
	}

	e := detail.Entry
	eldamoURL := detail.EldamoURL
	if eldamoURL == "" {
		eldamoURL = fmt.Sprintf("https://eldamo.org/content/words/word-%d.html", e.PageID)
	}

	// Collect up to 5 distinct manuscript/book attestations.
	seenRef := make(map[string]bool)
	var refList []string
	hasPrimaryWork := false
	for _, r := range detail.Refs {
		s := strings.TrimSpace(r.Source)
		if s == "" || seenRef[s] {
			continue
		}
		seenRef[s] = true
		if len(refList) < 5 {
			refList = append(refList, s)
		}
		prefix := extractSourcePrefix(s)
		if sd, ok := detail.SourceDefs[prefix]; ok && sd.SourceType == "work" {
			hasPrimaryWork = true
		} else if prefix == "LotR" || prefix == "S" || prefix == "UT" || prefix == "Let" || prefix == "WJ" || prefix == "PM" || prefix == "MR" || prefix == "LR" || prefix == "Ety" || strings.HasPrefix(prefix, "PE") || strings.HasPrefix(prefix, "VT") {
			hasPrimaryWork = true
		}
	}

	glossTrim := strings.TrimSpace(e.Gloss)
	label := fmt.Sprintf("%s (%s)", e.V, e.L)
	if glossTrim != "" {
		label = fmt.Sprintf("%s (%s, “%s”)", e.V, e.L, glossTrim)
	}

	citingClause := ""
	bibtexRefs := ""
	if len(refList) > 0 {
		joined := strings.Join(refList, ", ")
		citingClause = fmt.Sprintf(" (citing %s)", joined)
		bibtexRefs = "; Attestations: " + bibtexEscape(joined)
	}

	markdown := fmt.Sprintf("Strack, Paul. *Eldamo — An Elvish Lexicon* (v%s), [%s](%s)%s. Licensed under [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/).",
		dsVersion, label, eldamoURL, citingClause)
	plain := fmt.Sprintf("Strack, Paul. \"%s\" (%s%s). Eldamo: An Elvish Lexicon, v%s, %s%s. Licensed under CC BY 4.0.",
		e.V, e.L, func() string {
			if glossTrim != "" {
				return ", \"" + glossTrim + "\""
			}
			return ""
		}(), dsVersion, eldamoURL, citingClause)

	bibTitle := fmt.Sprintf("{%s} (%s)", bibtexEscape(e.V), bibtexEscape(e.L))
	if glossTrim != "" {
		bibTitle += fmt.Sprintf(": {%s}", bibtexEscape(glossTrim))
	}
	bibtex := fmt.Sprintf("@misc{eldamo_%d,\n  author       = {Strack, Paul},\n  title        = {%s},\n  howpublished = {Eldamo: An Elvish Lexicon (v%s)},\n  url          = {%s},\n  note         = {Licensed under CC BY 4.0%s}\n}",
		e.PageID, bibTitle, bibtexEscape(dsVersion), eldamoURL, bibtexRefs)

	citeTolkienURL := ""
	if hasPrimaryWork {
		citeTolkienURL = "https://cite.digitaltolkien.com/"
	}

	return &CitationBundle{
		PageID:         e.PageID,
		EldamoURL:      eldamoURL,
		CiteTolkienURL: citeTolkienURL,
		DatasetVersion: dsVersion,
		Markdown:       markdown,
		Plain:          plain,
		BibTeX:         bibtex,
	}, nil
}

// GetCognateMatrix constructs a side-by-side cross-dialect & cross-period comparative
// matrix for the given entry, combining direct cognates, shared-root siblings, and
// cross-period relations (combine/deprecated/related).
func (d *Database) GetCognateMatrix(pageID int64) (*CognateMatrix, error) {
	detail, err := d.GetFullEntry(pageID)
	if err != nil || detail == nil {
		return nil, err
	}

	sharedRoot := strings.TrimSpace(detail.Entry.FromV)
	if sharedRoot == "" && len(detail.Derivations) > 0 {
		sharedRoot = strings.TrimSpace(detail.Derivations[0].SourceV)
	}
	if sharedRoot == "" && detail.Entry.Speech == "root" {
		sharedRoot = strings.TrimSpace(detail.Entry.V)
	}

	type scoredRow struct {
		row          CognateMatrixRow
		displayOrder int
	}
	seen := make(map[int64]bool)
	var rows []scoredRow

	fetchRow := func(pid int64, kind string) {
		if pid <= 0 || seen[pid] {
			return
		}
		var r CognateMatrixRow
		var dispOrder int
		err := d.db.QueryRow(`
			SELECT w.page_id, w.v, w.l, COALESCE(l.name, w.l), COALESCE(l.era, ''), COALESCE(w.speech, ''), COALESCE(w.gloss, ''), COALESCE(w.mark, ''), COALESCE(l.display_order, 999)
			FROM words w
			LEFT JOIN languages l ON l.id = w.l
			WHERE w.page_id = ?`, pid).Scan(
			&r.PageID, &r.V, &r.L, &r.LangName, &r.Era, &r.Speech, &r.Gloss, &r.Mark, &dispOrder,
		)
		if err != nil {
			return
		}
		r.RelationKind = kind
		seen[pid] = true
		rows = append(rows, scoredRow{row: r, displayOrder: dispOrder})
	}

	fetchRow(detail.Entry.PageID, "focus")

	for _, c := range detail.Cognates {
		if c.ResolvedPageID != nil {
			fetchRow(*c.ResolvedPageID, "cognate")
		}
	}

	for _, rel := range detail.Relations {
		if rel.ResolvedPageID != nil && (rel.RelType == "combine" || rel.RelType == "deprecated" || rel.RelType == "related") {
			fetchRow(*rel.ResolvedPageID, rel.RelType)
		}
	}

	if sharedRoot != "" {
		sibRows, sibErr := d.db.Query(`
			SELECT DISTINCT w.page_id
			FROM words w
			LEFT JOIN word_derivations d ON d.page_id = w.page_id
			LEFT JOIN languages l ON l.id = w.l
			WHERE w.from_v = ? OR d.source_v = ? OR (w.speech = 'root' AND w.v = ?)
			ORDER BY COALESCE(l.display_order, 999) ASC, lower(w.v) ASC
			LIMIT 45`, sharedRoot, sharedRoot, sharedRoot)
		if sibErr == nil {
			var sibIDs []int64
			for sibRows.Next() {
				var pid int64
				if scanErr := sibRows.Scan(&pid); scanErr == nil {
					sibIDs = append(sibIDs, pid)
				}
			}
			_ = sibRows.Close()
			for _, pid := range sibIDs {
				fetchRow(pid, "shared-root")
			}
		}
	}

	eraRank := func(era string) int {
		switch era {
		case "late":
			return 0
		case "middle":
			return 1
		case "early":
			return 2
		case "neo":
			return 3
		default:
			return 4
		}
	}
	// Stable sort: focus first, then by era (Late -> Middle -> Early -> Neo) and language display_order.
	for i := 1; i < len(rows); i++ {
		cur := rows[i]
		j := i - 1
		for j >= 1 {
			prev := rows[j]
			pe, ce := eraRank(prev.row.Era), eraRank(cur.row.Era)
			if pe > ce || (pe == ce && prev.displayOrder > cur.displayOrder) || (pe == ce && prev.displayOrder == cur.displayOrder && strings.ToLower(prev.row.V) > strings.ToLower(cur.row.V)) {
				rows[j+1] = rows[j]
				j--
			} else {
				break
			}
		}
		rows[j+1] = cur
	}

	out := make([]CognateMatrixRow, len(rows))
	for i, sr := range rows {
		out[i] = sr.row
	}

	return &CognateMatrix{
		FocusEntry: detail.Entry,
		SharedRoot: sharedRoot,
		Rows:       out,
	}, nil
}

func (d *Database) hasTable(tableName string) bool {
	if d == nil || d.db == nil {
		return false
	}
	var exists int
	err := d.db.QueryRow("SELECT 1 FROM sqlite_master WHERE type = 'table' AND name = ? LIMIT 1", tableName).Scan(&exists)
	return err == nil && exists == 1
}

// GetCompoundsByElement returns paginated entries whose <element> breakdown references elementV (and optional lang).
func (d *Database) GetCompoundsByElement(elementV string, lang *string, page, pageSize int) (BrowseResult, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 50
	}
	trimmed := strings.TrimSpace(elementV)
	if trimmed == "" || !d.hasTable("word_elements") {
		return BrowseResult{Entries: []WordEntry{}, Page: page, PageSize: pageSize}, nil
	}

	offset := (page - 1) * pageSize
	where := "e.element_v = ?"
	args := []any{trimmed}
	if lang != nil && strings.TrimSpace(*lang) != "" {
		where += " AND e.element_lang = ?"
		args = append(args, strings.TrimSpace(*lang))
	}

	var totalCount int64
	countSQL := "SELECT COUNT(DISTINCT w.page_id) FROM word_elements e JOIN words w ON w.page_id = e.page_id WHERE " + where
	_ = d.db.QueryRow(countSQL, args...).Scan(&totalCount)

	querySQL := `SELECT DISTINCT w.page_id, w.v, w.l, COALESCE(w.speech, ''), COALESCE(w.gloss, ''), COALESCE(w.cat, ''), COALESCE(w.mark, ''), COALESCE(w.stem, ''), COALESCE(w.from_v, ''), COALESCE(w.tengwar, ''), COALESCE(w.orthography, ''), w.parent_page_id, COALESCE(w.notes_clean, ''), COALESCE(w.notes_raw, '')
                 FROM word_elements e
                 JOIN words w ON w.page_id = e.page_id
                 WHERE ` + where + `
                 ORDER BY lower(w.v) ASC, w.page_id ASC LIMIT ? OFFSET ?`
	queryArgs := append(append([]any{}, args...), pageSize, offset)

	rows, err := d.db.Query(querySQL, queryArgs...)
	if err != nil {
		return BrowseResult{}, err
	}
	defer func() { _ = rows.Close() }()

	entries := []WordEntry{}
	for rows.Next() {
		var entry WordEntry
		var parentID sql.NullInt64
		err := rows.Scan(
			&entry.PageID, &entry.V, &entry.L, &entry.Speech, &entry.Gloss,
			&entry.Cat, &entry.Mark, &entry.Stem, &entry.FromV, &entry.Tengwar,
			&entry.Orthography, &parentID, &entry.NotesClean, &entry.NotesRaw,
		)
		if err != nil {
			return BrowseResult{}, err
		}
		if parentID.Valid {
			entry.ParentPageID = &parentID.Int64
		}
		entries = append(entries, entry)
	}

	return BrowseResult{
		Entries:    entries,
		TotalCount: totalCount,
		Page:       page,
		PageSize:   pageSize,
	}, nil
}

func (d *Database) GetCategoryTree() ([]CategoryGroup, error) {
	sqlStr := `
		SELECT c.id, c.group_id, c.group_label, COALESCE(c.num, ''), c.label, COUNT(w.page_id) as cnt
		FROM categories c
		LEFT JOIN words w ON w.cat = c.id
		GROUP BY c.id
		ORDER BY c.group_id ASC, c.num ASC, c.label ASC`

	rows, err := d.db.Query(sqlStr)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	groupMap := make(map[string]*CategoryGroup)
	var groupOrder []string

	for rows.Next() {
		var cat Category
		err := rows.Scan(&cat.ID, &cat.GroupID, &cat.GroupLabel, &cat.Num, &cat.Label, &cat.WordCount)
		if err != nil {
			return nil, err
		}

		group, exists := groupMap[cat.GroupID]
		if !exists {
			group = &CategoryGroup{
				GroupID:    cat.GroupID,
				GroupLabel: cat.GroupLabel,
				Categories: []Category{},
			}
			groupMap[cat.GroupID] = group
			groupOrder = append(groupOrder, cat.GroupID)
		}
		group.Categories = append(group.Categories, cat)
	}

	var result []CategoryGroup
	for _, gid := range groupOrder {
		result = append(result, *groupMap[gid])
	}
	return result, nil
}

func (d *Database) BrowseByCategory(catID string, page, pageSize int) (BrowseResult, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 50
	}
	offset := (page - 1) * pageSize

	var totalCount int64
	err := d.db.QueryRow("SELECT COUNT(*) FROM words WHERE cat = ?", catID).Scan(&totalCount)
	if err != nil {
		return BrowseResult{}, err
	}

	querySQL := `SELECT page_id, v, l, COALESCE(speech, ''), COALESCE(gloss, ''), COALESCE(cat, ''), COALESCE(mark, ''), COALESCE(stem, ''), COALESCE(from_v, ''), COALESCE(tengwar, ''), COALESCE(orthography, ''), parent_page_id, COALESCE(notes_clean, ''), COALESCE(notes_raw, '')
                 FROM words WHERE cat = ? ORDER BY lower(v) ASC, page_id ASC LIMIT ? OFFSET ?`

	rows, err := d.db.Query(querySQL, catID, pageSize, offset)
	if err != nil {
		return BrowseResult{}, err
	}
	defer func() { _ = rows.Close() }()

	var entries []WordEntry
	for rows.Next() {
		var entry WordEntry
		var parentID sql.NullInt64

		err := rows.Scan(
			&entry.PageID, &entry.V, &entry.L, &entry.Speech, &entry.Gloss,
			&entry.Cat, &entry.Mark, &entry.Stem, &entry.FromV, &entry.Tengwar,
			&entry.Orthography, &parentID, &entry.NotesClean, &entry.NotesRaw,
		)
		if err != nil {
			return BrowseResult{}, err
		}

		if parentID.Valid {
			entry.ParentPageID = &parentID.Int64
		}

		entries = append(entries, entry)
	}

	return BrowseResult{
		Entries:    entries,
		TotalCount: totalCount,
		Page:       page,
		PageSize:   pageSize,
	}, nil
}

func (d *Database) GetSourcesList() ([]SourceMeta, error) {
	rows, err := d.db.Query(`
		SELECT r.source, COUNT(DISTINCT r.page_id) as cnt
		FROM word_refs r
		GROUP BY r.source
		ORDER BY cnt DESC
		LIMIT 100`)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	var sources []SourceMeta
	for rows.Next() {
		var s SourceMeta
		if err := rows.Scan(&s.Source, &s.WordCount); err == nil {
			sources = append(sources, s)
		}
	}
	return sources, nil
}

func (d *Database) GetConcordance(root string, page, pageSize int) (BrowseResult, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 50
	}
	offset := (page - 1) * pageSize

	matchPattern := "%" + root + "%"

	var totalCount int64
	countSQL := `SELECT COUNT(DISTINCT w.page_id)
                 FROM words w
                 LEFT JOIN word_derivations d ON d.page_id = w.page_id
                 WHERE w.from_v LIKE ? OR d.source_v LIKE ? OR w.stem LIKE ?`
	_ = d.db.QueryRow(countSQL, matchPattern, matchPattern, matchPattern).Scan(&totalCount)

	querySQL := `SELECT DISTINCT w.page_id, w.v, w.l, COALESCE(w.speech, ''), COALESCE(w.gloss, ''), COALESCE(w.cat, ''), COALESCE(w.mark, ''), COALESCE(w.stem, ''), COALESCE(w.from_v, ''), COALESCE(w.tengwar, ''), COALESCE(w.orthography, ''), w.parent_page_id, COALESCE(w.notes_clean, ''), COALESCE(w.notes_raw, '')
                 FROM words w
                 LEFT JOIN word_derivations d ON d.page_id = w.page_id
                 WHERE w.from_v LIKE ? OR d.source_v LIKE ? OR w.stem LIKE ?
                 ORDER BY lower(w.v) ASC LIMIT ? OFFSET ?`

	rows, err := d.db.Query(querySQL, matchPattern, matchPattern, matchPattern, pageSize, offset)
	if err != nil {
		return BrowseResult{}, err
	}
	defer func() { _ = rows.Close() }()

	var entries []WordEntry
	for rows.Next() {
		var entry WordEntry
		var parentID sql.NullInt64

		err := rows.Scan(
			&entry.PageID, &entry.V, &entry.L, &entry.Speech, &entry.Gloss,
			&entry.Cat, &entry.Mark, &entry.Stem, &entry.FromV, &entry.Tengwar,
			&entry.Orthography, &parentID, &entry.NotesClean, &entry.NotesRaw,
		)
		if err != nil {
			return BrowseResult{}, err
		}

		if parentID.Valid {
			entry.ParentPageID = &parentID.Int64
		}

		entries = append(entries, entry)
	}

	return BrowseResult{
		Entries:    entries,
		TotalCount: totalCount,
		Page:       page,
		PageSize:   pageSize,
	}, nil
}

func (d *Database) GetAttestationsBySource(source string, page, pageSize int) (BrowseResult, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 50
	}
	offset := (page - 1) * pageSize

	matchPattern := source + "%"

	var totalCount int64
	countSQL := `SELECT COUNT(DISTINCT w.page_id)
                 FROM words w
                 JOIN word_refs r ON r.page_id = w.page_id
                 WHERE r.source LIKE ?`
	_ = d.db.QueryRow(countSQL, matchPattern).Scan(&totalCount)

	querySQL := `SELECT DISTINCT w.page_id, w.v, w.l, COALESCE(w.speech, ''), COALESCE(w.gloss, ''), COALESCE(w.cat, ''), COALESCE(w.mark, ''), COALESCE(w.stem, ''), COALESCE(w.from_v, ''), COALESCE(w.tengwar, ''), COALESCE(w.orthography, ''), w.parent_page_id, COALESCE(w.notes_clean, ''), COALESCE(w.notes_raw, '')
                 FROM words w
                 JOIN word_refs r ON r.page_id = w.page_id
                 WHERE r.source LIKE ?
                 ORDER BY lower(w.v) ASC LIMIT ? OFFSET ?`

	rows, err := d.db.Query(querySQL, matchPattern, pageSize, offset)
	if err != nil {
		return BrowseResult{}, err
	}
	defer func() { _ = rows.Close() }()

	var entries []WordEntry
	for rows.Next() {
		var entry WordEntry
		var parentID sql.NullInt64

		err := rows.Scan(
			&entry.PageID, &entry.V, &entry.L, &entry.Speech, &entry.Gloss,
			&entry.Cat, &entry.Mark, &entry.Stem, &entry.FromV, &entry.Tengwar,
			&entry.Orthography, &parentID, &entry.NotesClean, &entry.NotesRaw,
		)
		if err != nil {
			return BrowseResult{}, err
		}

		if parentID.Valid {
			entry.ParentPageID = &parentID.Int64
		}

		entries = append(entries, entry)
	}

	return BrowseResult{
		Entries:    entries,
		TotalCount: totalCount,
		Page:       page,
		PageSize:   pageSize,
	}, nil
}
