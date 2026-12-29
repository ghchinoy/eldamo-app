package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"math"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"eldamo-app/internal/db"

	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"
	_ "modernc.org/sqlite"
	_ "modernc.org/sqlite/vec"
)

const (
	defaultEmbeddingModel = "gemini-embedding-2"
	embeddingDimensions   = 768
	upstreamXMLURL        = "https://raw.githubusercontent.com/pfstrack/eldamo/master/src/data/eldamo-data.xml"
)

type DatasetDiff struct {
	TotalWords     int
	Added          int
	Modified       int
	Removed        int
	Unchanged      int
	CachedVectors  int
	NeedsEmbedding int
}

func computeDatasetDiff(words []Word, prevDocs map[int64]string, seedVectors map[string][]float32) DatasetDiff {
	diff := DatasetDiff{TotalWords: len(words)}
	seen := make(map[int64]struct{}, len(words))

	for _, w := range words {
		seen[w.PageID] = struct{}{}
		prevDoc, existed := prevDocs[w.PageID]
		if !existed {
			diff.Added++
		} else if prevDoc != w.SearchDocument {
			diff.Modified++
		} else {
			diff.Unchanged++
		}

		if _, ok := seedVectors[w.SearchDocument]; ok {
			diff.CachedVectors++
		} else {
			diff.NeedsEmbedding++
		}
	}

	for pid := range prevDocs {
		if _, stillPresent := seen[pid]; !stillPresent {
			diff.Removed++
		}
	}

	return diff
}

func deserializeFloat32(raw []byte) ([]float32, bool) {
	if len(raw) != embeddingDimensions*4 {
		return nil, false
	}
	vec := make([]float32, embeddingDimensions)
	for i := range embeddingDimensions {
		bits := binary.LittleEndian.Uint32(raw[i*4 : (i+1)*4])
		vec[i] = math.Float32frombits(bits)
	}
	return vec, true
}

func canonicalEmbeddingSpace(model string) string {
	trimmed := strings.ToLower(strings.TrimSpace(model))
	if trimmed == "gemini-embedding-2-preview" {
		return defaultEmbeddingModel
	}
	return trimmed
}

func sameEmbeddingSpace(a, b string) bool {
	ca, cb := canonicalEmbeddingSpace(a), canonicalEmbeddingSpace(b)
	return ca != "" && ca == cb
}

func vertexEmbeddingModel(model string) string {
	trimmed := strings.TrimSpace(model)
	if trimmed == "" || trimmed == defaultEmbeddingModel {
		return "gemini-embedding-2-preview"
	}
	return trimmed
}

func vertexEmbedEndpoint(location, project, model string) string {
	return fmt.Sprintf(
		"https://%s-aiplatform.googleapis.com/v1/projects/%s/locations/%s/publishers/google/models/%s:embedContent",
		location, project, location, vertexEmbeddingModel(model),
	)
}

func loadSeedEmbeddings(seedDBPath, wantModel string) (map[string][]float32, map[int64]string, string, error) {
	seedVectors := make(map[string][]float32)
	prevDocs := make(map[int64]string)

	if seedDBPath == "" {
		return seedVectors, prevDocs, "", nil
	}
	if _, err := os.Stat(seedDBPath); os.IsNotExist(err) {
		return seedVectors, prevDocs, "", nil
	}

	seedDB, err := sql.Open("sqlite", "file:"+filepath.ToSlash(seedDBPath)+"?mode=ro")
	if err != nil {
		return nil, nil, "", fmt.Errorf("open seed database %q: %w", seedDBPath, err)
	}
	defer func() { _ = seedDB.Close() }()

	var seedModel string
	_ = seedDB.QueryRow("SELECT value FROM meta WHERE key = 'embedding_model'").Scan(&seedModel)

	rows, err := seedDB.Query(`
		SELECT w.page_id, COALESCE(w.search_document, ''), v.embedding
		FROM words w
		LEFT JOIN word_vectors v ON w.page_id = v.page_id
	`)
	if err != nil {
		// Fall back if seed DB has no word_vectors table
		rows, err = seedDB.Query("SELECT page_id, COALESCE(search_document, ''), NULL FROM words")
		if err != nil {
			return nil, nil, seedModel, fmt.Errorf("query seed database %q: %w", seedDBPath, err)
		}
	}
	defer func() { _ = rows.Close() }()

	modelMatches := seedModel == "" || sameEmbeddingSpace(seedModel, wantModel)
	for rows.Next() {
		var pid int64
		var doc string
		var raw []byte
		if err := rows.Scan(&pid, &doc, &raw); err != nil {
			return nil, nil, seedModel, fmt.Errorf("scan seed row: %w", err)
		}
		prevDocs[pid] = doc
		if modelMatches && doc != "" && len(raw) > 0 {
			if vec, ok := deserializeFloat32(raw); ok {
				seedVectors[doc] = vec
			}
		}
	}
	if err := rows.Err(); err != nil {
		return nil, nil, seedModel, fmt.Errorf("iterate seed rows: %w", err)
	}

	return seedVectors, prevDocs, seedModel, nil
}

type Language struct {
	ID    string
	Name  string
	Era   string
	Order int
}

type Word struct {
	PageID         int64
	V              string
	L              string
	Speech         string
	Gloss          string
	Cat            string
	Mark           string
	Stem           string
	FromV          string
	Tengwar        string
	Orthography    string
	ParentPageID   *int64
	NotesRaw       string
	NotesClean     string
	SearchDocument string
}

type Ref struct {
	PageID int64
	Source string
	V      string
	Gloss  string
}

type Derivation struct {
	PageID     int64
	SourceV    string
	SourceLang string
	RefSource  string
}

type Cognate struct {
	PageID      int64
	CognateV    string
	CognateLang string
	RefSource   string
}

type CategoryDef struct {
	ID         string
	GroupID    string
	GroupLabel string
	Num        string
	Label      string
}

type ParsedDataset struct {
	Version     string
	SHA256      string
	Languages   []Language
	Categories  []CategoryDef
	Words       []Word
	Refs        []Ref
	Derivations []Derivation
	Cognates    []Cognate
	Elements    []db.WordElementRecord
	Inflections []db.WordInflectionRecord
	Relations     []db.WordRelationRecord
	Sources       []db.SourceDefinition
	PhoneticRules []db.PhoneticRuleRecord
	SoundChanges  []db.SoundChangeStepRecord
}

var htmlRegex = regexp.MustCompile(`<[^>]+>`)

func cleanHTML(raw string) string {
	if raw == "" {
		return ""
	}
	clean := htmlRegex.ReplaceAllString(raw, " ")
	fields := strings.Fields(clean)
	return strings.Join(fields, " ")
}

func calculateSHA256(filePath string) (string, error) {
	f, err := os.Open(filePath)
	if err != nil {
		return "", err
	}
	defer func() { _ = f.Close() }()

	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

func parseXML(xmlPath string) (*ParsedDataset, error) {
	data, err := os.ReadFile(xmlPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read xml file: %w", err)
	}

	hashStr, err := calculateSHA256(xmlPath)
	if err != nil {
		return nil, err
	}

	dataset := &ParsedDataset{
		Version: "1.0.0",
		SHA256:  hashStr,
	}

	content := string(data)

	if idx := strings.Index(content, "<word-data"); idx != -1 {
		endIdx := strings.Index(content[idx:], ">")
		if endIdx != -1 {
			tag := content[idx : idx+endIdx]
			if vIdx := strings.Index(tag, "version=\""); vIdx != -1 {
				vStr := tag[vIdx+9:]
				if vEnd := strings.Index(vStr, "\""); vEnd != -1 {
					dataset.Version = vStr[:vEnd]
				}
			}
		}
	} else if idx := strings.Index(content, "<eldamo"); idx != -1 {
		endIdx := strings.Index(content[idx:], ">")
		if endIdx != -1 {
			tag := content[idx : idx+endIdx]
			if vIdx := strings.Index(tag, "version=\""); vIdx != -1 {
				vStr := tag[vIdx+9:]
				if vEnd := strings.Index(vStr, "\""); vEnd != -1 {
					dataset.Version = vStr[:vEnd]
				}
			}
		}
	}

	fmt.Printf("Parsing Eldamo XML v%s from %s...\n", dataset.Version, xmlPath)

	lines := strings.Split(content, "\n")
	var currentLangCat string

	for _, line := range lines {
		lineTrim := strings.TrimSpace(line)
		if strings.HasPrefix(lineTrim, "<language-cat") {
			if idIdx := strings.Index(lineTrim, "id=\""); idIdx != -1 {
				catStr := lineTrim[idIdx+4:]
				if end := strings.Index(catStr, "\""); end != -1 {
					currentLangCat = catStr[:end]
				}
			}
		} else if strings.HasPrefix(lineTrim, "<language ") {
			l := Language{
				Era: currentLangCat,
			}
			if idIdx := strings.Index(lineTrim, "id=\""); idIdx != -1 {
				val := lineTrim[idIdx+4:]
				if end := strings.Index(val, "\""); end != -1 {
					l.ID = val[:end]
				}
			}
			if nameIdx := strings.Index(lineTrim, "name=\""); nameIdx != -1 {
				val := lineTrim[nameIdx+6:]
				if end := strings.Index(val, "\""); end != -1 {
					l.Name = val[:end]
				}
			}
			if ordIdx := strings.Index(lineTrim, "order=\""); ordIdx != -1 {
				val := lineTrim[ordIdx+7:]
				if end := strings.Index(val, "\""); end != -1 {
					l.Order, _ = strconv.Atoi(val[:end])
				}
			}
			if l.ID != "" {
				dataset.Languages = append(dataset.Languages, l)
			}
		}
	}

	fmt.Printf("Extracted %d language definitions.\n", len(dataset.Languages))

	if catsStart := strings.Index(content, "<cats>"); catsStart != -1 {
		if catsEnd := strings.Index(content[catsStart:], "</cats>"); catsEnd != -1 {
			catsBlock := content[catsStart : catsStart+catsEnd]
			groupBlocks := strings.Split(catsBlock, "<cat-group ")
			for _, gBlock := range groupBlocks[1:] {
				gid := getAttr("<cat-group "+gBlock, "id")
				gLabel := getAttr("<cat-group "+gBlock, "label")
				catLines := strings.Split(gBlock, "<cat ")
				for _, cLine := range catLines[1:] {
					fullCat := "<cat " + cLine
					cid := getAttr(fullCat, "id")
					num := getAttr(fullCat, "num")
					label := getAttr(fullCat, "label")
					if cid != "" && label != "" {
						dataset.Categories = append(dataset.Categories, CategoryDef{
							ID:         cid,
							GroupID:    gid,
							GroupLabel: gLabel,
							Num:        num,
							Label:      label,
						})
					}
				}
			}
		}
	}
	fmt.Printf("Extracted %d taxonomy categories.\n", len(dataset.Categories))

	wordBlocks := strings.Split(content, "<word ")
	var parentStack []int64

	for i, block := range wordBlocks {
		if i == 0 {
			continue
		}
		fullBlock := "<word " + block
		pidStr := getAttr(fullBlock, "page-id")
		v := getAttr(fullBlock, "v")
		l := getAttr(fullBlock, "l")

		if pidStr == "" || v == "" || l == "" {
			continue
		}

		pid, err := strconv.ParseInt(pidStr, 10, 64)
		if err != nil {
			continue
		}

		speech := getAttr(fullBlock, "speech")
		gloss := getAttr(fullBlock, "gloss")
		cat := getAttr(fullBlock, "cat")
		mark := getAttr(fullBlock, "mark")
		stem := getAttr(fullBlock, "stem")
		fromV := getAttr(fullBlock, "from")
		tengwar := getAttr(fullBlock, "tengwar")
		orthography := getAttr(fullBlock, "orthography")

		notesRaw := ""
		if nStart := strings.Index(fullBlock, "<notes>"); nStart != -1 {
			if nEnd := strings.Index(fullBlock[nStart:], "</notes>"); nEnd != -1 {
				notesRaw = fullBlock[nStart+7 : nStart+nEnd]
			}
		}
		notesClean := cleanHTML(notesRaw)

		searchDoc := strings.TrimSpace(fmt.Sprintf("title: %s (%s) | text: %s — %s. %s", v, l, speech, gloss, notesClean))

		var parentID *int64
		if len(parentStack) > 0 {
			parentID = &parentStack[len(parentStack)-1]
		}

		word := Word{
			PageID:         pid,
			V:              v,
			L:              l,
			Speech:         speech,
			Gloss:          gloss,
			Cat:            cat,
			Mark:           mark,
			Stem:           stem,
			FromV:          fromV,
			Tengwar:        tengwar,
			Orthography:    orthography,
			ParentPageID:   parentID,
			NotesRaw:       notesRaw,
			NotesClean:     notesClean,
			SearchDocument: searchDoc,
		}
		dataset.Words = append(dataset.Words, word)

		subRefRegex := regexp.MustCompile(`<ref\s+[^>]*source="([^"]+)"[^>]*>`)
		for _, match := range subRefRegex.FindAllStringSubmatch(fullBlock, -1) {
			if len(match) > 1 {
				dataset.Refs = append(dataset.Refs, Ref{
					PageID: pid,
					Source: match[1],
					V:      v,
					Gloss:  gloss,
				})
			}
		}

		subDerivRegex := regexp.MustCompile(`<deriv\s+[^>]*v="([^"]+)"[^>]*>`)
		for _, match := range subDerivRegex.FindAllStringSubmatch(fullBlock, -1) {
			if len(match) > 1 {
				dataset.Derivations = append(dataset.Derivations, Derivation{
					PageID:  pid,
					SourceV: match[1],
				})
			}
		}

		subCogRegex := regexp.MustCompile(`<cognate\s+[^>]*v="([^"]+)"[^>]*>`)
		for _, match := range subCogRegex.FindAllStringSubmatch(fullBlock, -1) {
			if len(match) > 1 {
				dataset.Cognates = append(dataset.Cognates, Cognate{
					PageID:   pid,
					CognateV: match[1],
				})
			}
		}
	}

	elements, inflections, relations, parsedCognates, morphErr := db.ParseLinguisticRelationsXML(data)
	if morphErr != nil {
		return nil, fmt.Errorf("parse linguistic relations xml: %w", morphErr)
	}
	dataset.Elements = elements
	dataset.Inflections = inflections
	dataset.Relations = relations
	if len(parsedCognates) > 0 {
		dataset.Cognates = make([]Cognate, 0, len(parsedCognates))
		for _, c := range parsedCognates {
			dataset.Cognates = append(dataset.Cognates, Cognate{
				PageID:      c.PageID,
				CognateV:    c.CognateV,
				CognateLang: c.CognateLang,
				RefSource:   c.RefSource,
			})
		}
	}

	sources, srcErr := db.ParseSourcesXML(data)
	if srcErr != nil {
		return nil, fmt.Errorf("parse sources xml: %w", srcErr)
	}
	dataset.Sources = sources

	phonRules, soundChanges, phonErr := db.ParsePhonologyXML(data)
	if phonErr != nil {
		return nil, fmt.Errorf("parse phonology xml: %w", phonErr)
	}
	dataset.PhoneticRules = phonRules
	dataset.SoundChanges = soundChanges

	fmt.Printf("Extracted %d words, %d attestations, %d derivations, %d cognates, %d compound elements, %d inflections, %d relations, %d sources, %d phonetic rules, %d sound-change steps.\n",
		len(dataset.Words), len(dataset.Refs), len(dataset.Derivations), len(dataset.Cognates), len(dataset.Elements), len(dataset.Inflections), len(dataset.Relations), len(dataset.Sources), len(dataset.PhoneticRules), len(dataset.SoundChanges))

	return dataset, nil
}

func getAttr(tag, name string) string {
	pattern := name + "=\""
	idx := strings.Index(tag, pattern)
	if idx == -1 {
		return ""
	}
	start := idx + len(pattern)
	end := strings.Index(tag[start:], "\"")
	if end == -1 {
		return ""
	}
	return tag[start : start+end]
}

func fetchEmbeddingWithRetry(client *http.Client, endpoint, model, apiKey, text string) ([]float32, error) {
	reqBody := map[string]any{
		"model": "models/" + model,
		"content": map[string]any{
			"parts": []map[string]string{{"text": text}},
		},
		"outputDimensionality": embeddingDimensions,
	}
	bodyBytes, err := json.Marshal(reqBody)
	if err != nil {
		return nil, fmt.Errorf("marshal embedding request: %w", err)
	}

	backoff := 1 * time.Second
	maxRetries := 5

	for attempt := 1; attempt <= maxRetries; attempt++ {
		req, err := http.NewRequest(http.MethodPost, endpoint, bytes.NewReader(bodyBytes))
		if err != nil {
			return nil, fmt.Errorf("create embedding request: %w", err)
		}
		req.Header.Set("Content-Type", "application/json")
		if apiKey != "" {
			req.Header.Set("x-goog-api-key", apiKey)
		}

		resp, err := client.Do(req)
		if err == nil {
			respBytes, _ := io.ReadAll(resp.Body)
			_ = resp.Body.Close()

			if resp.StatusCode == http.StatusOK {
				var geminiResp struct {
					Embedding struct {
						Values []float32 `json:"values"`
					} `json:"embedding"`
				}
				if err := json.Unmarshal(respBytes, &geminiResp); err == nil && len(geminiResp.Embedding.Values) == embeddingDimensions {
					return geminiResp.Embedding.Values, nil
				}
			}

			if resp.StatusCode == 429 || resp.StatusCode == 503 || resp.StatusCode >= 500 {
				time.Sleep(backoff)
				backoff *= 2
				continue
			}

			return nil, fmt.Errorf("HTTP status %d: %s", resp.StatusCode, string(respBytes))
		}

		time.Sleep(backoff)
		backoff *= 2
	}

	return nil, fmt.Errorf("failed after %d attempts", maxRetries)
}

func generateEmbeddingsGemini(apiKey, model string, words []Word, seedVectors map[string][]float32, cachePath string, numWorkers int) (map[int64][]float32, error) {
	cache := make(map[string][]float32, len(seedVectors))
	for doc, vec := range seedVectors {
		cache[doc] = vec
	}
	var cacheMu sync.RWMutex

	if cachePath != "" {
		if data, err := os.ReadFile(cachePath); err == nil {
			var fileCache map[string][]float32
			if err := json.Unmarshal(data, &fileCache); err == nil {
				for doc, vec := range fileCache {
					if _, exists := cache[doc]; !exists && len(vec) == embeddingDimensions {
						cache[doc] = vec
					}
				}
			}
		}
	}

	fmt.Printf("\nGenerating Gemini Embeddings (%s, %d-dim) across %d concurrent workers for %d entries (%d pre-seeded)...\n",
		model, embeddingDimensions, numWorkers, len(words), len(cache))

	endpoint := fmt.Sprintf("https://generativelanguage.googleapis.com/v1beta/models/%s:embedContent", model)
	result := make(map[int64][]float32, len(words))
	var resultMu sync.Mutex

	type job struct {
		word Word
	}
	type res struct {
		pageID int64
		emb    []float32
		cached bool
		err    error
	}

	jobs := make(chan job, len(words))
	results := make(chan res, len(words))

	client := &http.Client{Timeout: 30 * time.Second}

	for workerID := 0; workerID < numWorkers; workerID++ {
		go func() {
			for j := range jobs {
				cacheMu.RLock()
				emb, cached := cache[j.word.SearchDocument]
				cacheMu.RUnlock()

				if cached {
					results <- res{pageID: j.word.PageID, emb: emb, cached: true}
					continue
				}

				emb, err := fetchEmbeddingWithRetry(client, endpoint, model, apiKey, j.word.SearchDocument)
				if err != nil {
					results <- res{pageID: j.word.PageID, err: err}
					continue
				}

				cacheMu.Lock()
				cache[j.word.SearchDocument] = emb
				cacheMu.Unlock()

				results <- res{pageID: j.word.PageID, emb: emb, cached: false}
			}
		}()
	}

	for _, w := range words {
		jobs <- job{word: w}
	}
	close(jobs)

	hits := 0
	fresh := 0
	completed := 0
	total := len(words)
	t0 := time.Now()

	var firstError error

	for i := 0; i < total; i++ {
		r := <-results
		if r.err != nil {
			if firstError == nil {
				firstError = r.err
			}
		} else {
			if r.cached {
				hits++
			} else {
				fresh++
			}
			resultMu.Lock()
			result[r.pageID] = r.emb
			resultMu.Unlock()
		}

		completed++
		if completed%200 == 0 || completed == total {
			if cachePath != "" && fresh > 0 {
				cacheMu.RLock()
				_ = os.MkdirAll(filepath.Dir(cachePath), 0755)
				if cacheData, err := json.Marshal(cache); err == nil {
					_ = os.WriteFile(cachePath, cacheData, 0644)
				}
				cacheMu.RUnlock()
			}

			elapsed := time.Since(t0).Seconds()
			rate := 0.0
			if elapsed > 0 {
				rate = float64(completed) / elapsed
			}
			fmt.Printf("  Progress: %d/%d (%d reused, %d embedded) — %.1f entry/s\n", completed, total, hits, fresh, rate)
		}
	}

	if len(result) == 0 && firstError != nil {
		return nil, firstError
	}

	fmt.Printf("Successfully compiled %d/%d vector embeddings (%d reused, %d newly generated).\n", len(result), total, hits, fresh)
	return result, firstError
}

func fetchVertexEmbeddingWithRetry(client *http.Client, endpoint, text string) ([]float32, error) {
	reqBody := map[string]any{
		"content": map[string]any{
			"parts": []map[string]string{{"text": text}},
		},
		"outputDimensionality": embeddingDimensions,
	}
	bodyBytes, err := json.Marshal(reqBody)
	if err != nil {
		return nil, fmt.Errorf("marshal vertex embedContent request: %w", err)
	}

	backoff := 1 * time.Second
	maxRetries := 5

	for attempt := 1; attempt <= maxRetries; attempt++ {
		resp, err := client.Post(endpoint, "application/json", bytes.NewReader(bodyBytes))
		if err == nil {
			respBytes, _ := io.ReadAll(resp.Body)
			_ = resp.Body.Close()

			if resp.StatusCode == http.StatusOK {
				var vertexResp struct {
					Embedding struct {
						Values []float32 `json:"values"`
					} `json:"embedding"`
				}
				if err := json.Unmarshal(respBytes, &vertexResp); err != nil {
					return nil, fmt.Errorf("unmarshal vertex embedContent response: %w", err)
				}
				if len(vertexResp.Embedding.Values) != embeddingDimensions {
					return nil, fmt.Errorf("vertex embedContent returned %d dimensions, want %d", len(vertexResp.Embedding.Values), embeddingDimensions)
				}
				return vertexResp.Embedding.Values, nil
			}

			if resp.StatusCode == 429 || resp.StatusCode == 503 || resp.StatusCode >= 500 {
				time.Sleep(backoff)
				backoff *= 2
				continue
			}

			return nil, fmt.Errorf("HTTP status %d: %s", resp.StatusCode, string(respBytes))
		}

		time.Sleep(backoff)
		backoff *= 2
	}

	return nil, fmt.Errorf("failed after %d attempts", maxRetries)
}

func generateEmbeddingsVertex(project, location, model string, words []Word, seedVectors map[string][]float32, cachePath string, numWorkers int) (map[int64][]float32, error) {
	ctx := context.Background()
	creds, err := google.FindDefaultCredentials(ctx, "https://www.googleapis.com/auth/cloud-platform")
	if err != nil {
		return nil, fmt.Errorf("failed to find Application Default Credentials (ADC): %w. Run 'gcloud auth application-default login' first", err)
	}

	if project == "" {
		if envProject := os.Getenv("GOOGLE_CLOUD_PROJECT"); envProject != "" {
			project = envProject
		} else if creds.ProjectID != "" {
			project = creds.ProjectID
		}
	}
	if project == "" {
		return nil, fmt.Errorf("google cloud project ID not found: specify via -vertex-project or GOOGLE_CLOUD_PROJECT env var")
	}

	client := oauth2.NewClient(ctx, creds.TokenSource)
	client.Timeout = 30 * time.Second

	vertexModel := vertexEmbeddingModel(model)
	endpoint := vertexEmbedEndpoint(location, project, model)

	cache := make(map[string][]float32, len(seedVectors))
	for doc, vec := range seedVectors {
		cache[doc] = vec
	}
	var cacheMu sync.RWMutex

	if cachePath != "" {
		if data, err := os.ReadFile(cachePath); err == nil {
			var fileCache map[string][]float32
			if err := json.Unmarshal(data, &fileCache); err == nil {
				for doc, vec := range fileCache {
					if _, exists := cache[doc]; !exists && len(vec) == embeddingDimensions {
						cache[doc] = vec
					}
				}
			}
		}
	}

	fmt.Printf("\nGenerating Vertex AI Embeddings (%s -> %s, %d-dim, project=%s) across %d workers (%d pre-seeded)...\n",
		model, vertexModel, embeddingDimensions, project, numWorkers, len(cache))

	result := make(map[int64][]float32, len(words))
	var resultMu sync.Mutex

	type job struct {
		word Word
	}
	type res struct {
		pageID int64
		emb    []float32
		cached bool
		err    error
	}

	jobs := make(chan job, len(words))
	results := make(chan res, len(words))

	for workerID := 0; workerID < numWorkers; workerID++ {
		go func() {
			for j := range jobs {
				cacheMu.RLock()
				emb, cached := cache[j.word.SearchDocument]
				cacheMu.RUnlock()

				if cached {
					results <- res{pageID: j.word.PageID, emb: emb, cached: true}
					continue
				}

				emb, err := fetchVertexEmbeddingWithRetry(client, endpoint, j.word.SearchDocument)
				if err != nil {
					results <- res{pageID: j.word.PageID, err: err}
					continue
				}

				cacheMu.Lock()
				cache[j.word.SearchDocument] = emb
				cacheMu.Unlock()

				results <- res{pageID: j.word.PageID, emb: emb, cached: false}
			}
		}()
	}

	for _, w := range words {
		jobs <- job{word: w}
	}
	close(jobs)

	hits := 0
	fresh := 0
	completed := 0
	total := len(words)
	t0 := time.Now()

	var firstError error

	for i := 0; i < total; i++ {
		r := <-results
		if r.err != nil {
			if firstError == nil {
				firstError = r.err
			}
		} else {
			if r.cached {
				hits++
			} else {
				fresh++
			}
			resultMu.Lock()
			result[r.pageID] = r.emb
			resultMu.Unlock()
		}

		completed++
		if completed%200 == 0 || completed == total {
			if cachePath != "" && fresh > 0 {
				cacheMu.RLock()
				_ = os.MkdirAll(filepath.Dir(cachePath), 0755)
				if cacheData, err := json.Marshal(cache); err == nil {
					_ = os.WriteFile(cachePath, cacheData, 0644)
				}
				cacheMu.RUnlock()
			}

			elapsed := time.Since(t0).Seconds()
			rate := 0.0
			if elapsed > 0 {
				rate = float64(completed) / elapsed
			}
			fmt.Printf("  Progress: %d/%d (%d reused, %d embedded) — %.1f entry/s\n", completed, total, hits, fresh, rate)
		}
	}

	if len(result) == 0 && firstError != nil {
		return nil, firstError
	}

	fmt.Printf("Successfully compiled %d/%d vector embeddings via Vertex AI (%d reused, %d newly generated).\n", len(result), total, hits, fresh)
	return result, firstError
}

func checkDatasetUpdate(dbPath, upstreamURL string) (bool, error) {
	fmt.Println("=== Eldamo Dataset Update Check ===")
	var dbVersion, dbSHA, builtAt string
	dbExists := false

	if _, err := os.Stat(dbPath); err == nil {
		dbExists = true
		db, err := sql.Open("sqlite", "file:"+filepath.ToSlash(dbPath)+"?mode=ro")
		if err != nil {
			return false, fmt.Errorf("open active database %q: %w", dbPath, err)
		}
		_ = db.QueryRow("SELECT value FROM meta WHERE key = 'dataset_version'").Scan(&dbVersion)
		_ = db.QueryRow("SELECT value FROM meta WHERE key = 'dataset_sha256'").Scan(&dbSHA)
		_ = db.QueryRow("SELECT value FROM meta WHERE key = 'built_at'").Scan(&builtAt)
		_ = db.Close()

		fmt.Printf("Active Database (%s):\n", dbPath)
		fmt.Printf("  • Shipped Version:  v%s (built %s)\n", dbVersion, builtAt)
		if len(dbSHA) >= 16 {
			fmt.Printf("  • Shipped SHA256:   %s...\n", dbSHA[:16])
		} else {
			fmt.Printf("  • Shipped SHA256:   %s\n", dbSHA)
		}
	} else {
		fmt.Printf("Active database not found at %s (treating as update needed).\n", dbPath)
	}

	fmt.Printf("\nFetching upstream dataset header from %s...\n", upstreamURL)

	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Get(upstreamURL)
	if err != nil {
		return false, fmt.Errorf("fetch upstream dataset: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusOK {
		return false, fmt.Errorf("upstream dataset returned HTTP %s", resp.Status)
	}

	upstreamData, err := io.ReadAll(resp.Body)
	if err != nil {
		return false, fmt.Errorf("read upstream dataset: %w", err)
	}

	h := sha256.New()
	h.Write(upstreamData)
	upstreamSHA := hex.EncodeToString(h.Sum(nil))

	upstreamVersion := "unknown"
	content := string(upstreamData)
	if idx := strings.Index(content, "<word-data"); idx != -1 {
		endIdx := strings.Index(content[idx:], ">")
		if endIdx != -1 {
			tag := content[idx : idx+endIdx]
			if vIdx := strings.Index(tag, "version=\""); vIdx != -1 {
				vStr := tag[vIdx+9:]
				if vEnd := strings.Index(vStr, "\""); vEnd != -1 {
					upstreamVersion = vStr[:vEnd]
				}
			}
		}
	}

	fmt.Printf("Upstream Master (pfstrack/eldamo):\n")
	fmt.Printf("  • Upstream Version: v%s\n", upstreamVersion)
	if len(upstreamSHA) >= 16 {
		fmt.Printf("  • Upstream SHA256:  %s...\n", upstreamSHA[:16])
	} else {
		fmt.Printf("  • Upstream SHA256:  %s\n", upstreamSHA)
	}

	fmt.Println("\nResult:")
	if dbExists && upstreamSHA == dbSHA {
		fmt.Println("✓ Active database is 100% UP-TO-DATE with upstream master.")
		return false, nil
	}

	fmt.Printf("⚡ UPDATE AVAILABLE! Upstream dataset has changed (v%s vs v%s).\n", upstreamVersion, dbVersion)
	fmt.Println("  Run 'make sync-db' (or 'make fetch-xml && make build-db-fts' for offline FTS-only) to rebuild.")
	return true, nil
}

func main() {
	xmlPathFlag := flag.String("xml", "data/eldamo-data.xml", "Path to input eldamo-data.xml")
	dbPathFlag := flag.String("db", "dist/eldamo.db", "Path to output eldamo.db")
	seedDBFlag := flag.String("seed-db", "", "Path to prior eldamo.db to seed incremental vector reuse (defaults to -db when it exists)")
	vectorFlag := flag.Bool("vectors", false, "Generate vector embeddings using Gemini or Vertex AI")
	vertexFlag := flag.Bool("vertex", false, "Use Google Cloud Vertex AI with Application Default Credentials (ADC) instead of GEMINI_API_KEY")
	vertexProjectFlag := flag.String("vertex-project", "", "Google Cloud project ID for Vertex AI")
	vertexLocationFlag := flag.String("vertex-location", "us-central1", "Google Cloud location for Vertex AI")
	embeddingModelFlag := flag.String("embedding-model", defaultEmbeddingModel, "Embedding model identifier (shared across Gemini API and Vertex AI)")
	cachePathFlag := flag.String("cache", "", "Optional legacy JSON embedding cache path (DB seeding via -seed-db is preferred)")
	checkUpdateFlag := flag.Bool("check-update", false, "Check upstream pfstrack/eldamo master dataset for updates against active SQLite database")
	exitCodeFlag := flag.Bool("exit-code", false, "With -check-update, exit with code 2 when an upstream update is available")
	dryRunFlag := flag.Bool("dry-run", false, "Parse XML and print diff + embedding workload against seed DB without writing output or calling APIs")
	writeManifestFlag := flag.String("write-manifest", "", "Write dataset-manifest.json metadata from -db to the given path and exit")
	minCoverageFlag := flag.Float64("min-coverage", 99.5, "Minimum vector coverage percentage required when -vectors is active (fails build before overwriting DB)")
	workersFlag := flag.Int("workers", 8, "Number of concurrent embedding workers")
	flag.Parse()

	dbPath := *dbPathFlag
	if envDb := os.Getenv("ELDAMO_DB_PATH"); envDb != "" {
		dbPath = envDb
	}

	if *writeManifestFlag != "" {
		if err := writeDatasetManifest(dbPath, *writeManifestFlag); err != nil {
			fmt.Printf("Error writing dataset manifest: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("✓ Wrote dataset manifest -> %s\n", *writeManifestFlag)
		return
	}

	if *checkUpdateFlag {
		url := upstreamXMLURL
		if envURL := os.Getenv("ELDAMO_XML_URL"); envURL != "" {
			url = envURL
		}
		updateAvail, err := checkDatasetUpdate(dbPath, url)
		if err != nil {
			fmt.Printf("Error checking dataset updates: %v\n", err)
			os.Exit(1)
		}
		if updateAvail && *exitCodeFlag {
			os.Exit(2)
		}
		return
	}

	xmlPath := *xmlPathFlag
	if envXml := os.Getenv("ELDAMO_XML_PATH"); envXml != "" {
		xmlPath = envXml
	}

	seedDBPath := *seedDBFlag
	if seedDBPath == "" {
		if _, err := os.Stat(dbPath); err == nil {
			seedDBPath = dbPath
		}
	}

	embeddingModel := strings.TrimSpace(*embeddingModelFlag)
	if embeddingModel == "" {
		embeddingModel = defaultEmbeddingModel
	}

	apiKey := os.Getenv("GEMINI_API_KEY")
	generateVectors := *vectorFlag

	fmt.Printf("\n==========================================\n")
	fmt.Printf("Building Eldamo SQLite Database: %s\n", dbPath)
	fmt.Printf("==========================================\n")

	parsed, err := parseXML(xmlPath)
	if err != nil {
		fmt.Printf("Error parsing XML: %v\n", err)
		os.Exit(1)
	}

	seedVectors, prevDocs, seedModel, err := loadSeedEmbeddings(seedDBPath, embeddingModel)
	if err != nil {
		fmt.Printf("Warning: could not load seed DB %s (%v); proceeding without DB seed.\n", seedDBPath, err)
		seedVectors = make(map[string][]float32)
		prevDocs = make(map[int64]string)
	} else if seedDBPath != "" {
		if seedModel != "" && seedModel != "none" && !sameEmbeddingSpace(seedModel, embeddingModel) {
			fmt.Printf("Notice: seed DB %s used embedding model %q (target: %q); skipping vector reuse to avoid mixing vector spaces.\n",
				seedDBPath, seedModel, embeddingModel)
		} else if len(seedVectors) > 0 {
			fmt.Printf("Loaded %d reusable %s embeddings from seed DB %s.\n", len(seedVectors), embeddingModel, seedDBPath)
		}
	}

	diff := computeDatasetDiff(parsed.Words, prevDocs, seedVectors)
	fmt.Printf("\nDataset Diff Summary:\n")
	fmt.Printf("  • Total entries:    %d\n", diff.TotalWords)
	fmt.Printf("  • Added:            %d\n", diff.Added)
	fmt.Printf("  • Modified:         %d\n", diff.Modified)
	fmt.Printf("  • Removed:          %d\n", diff.Removed)
	fmt.Printf("  • Unchanged:        %d\n", diff.Unchanged)
	if generateVectors || *dryRunFlag {
		fmt.Printf("  • Reusable vectors: %d (model: %s)\n", diff.CachedVectors, embeddingModel)
		fmt.Printf("  • API calls needed: %d\n", diff.NeedsEmbedding)
	}

	if *dryRunFlag {
		printImpactReport(os.Stdout, seedDBPath, xmlPath, parsed, prevDocs)
		fmt.Println("\n[dry-run] No database written and no embedding API requests issued.")
		return
	}

	// Build into atomic temp database path first
	tmpDBPath := dbPath + ".building"
	_ = os.MkdirAll(filepath.Dir(dbPath), 0755)
	_ = os.Remove(tmpDBPath)

	db, err := sql.Open("sqlite", tmpDBPath)
	if err != nil {
		fmt.Printf("Failed to open SQLite database: %v\n", err)
		os.Exit(1)
	}

	schemaSQL := `
	CREATE TABLE IF NOT EXISTS meta (key TEXT PRIMARY KEY, value TEXT NOT NULL);
	CREATE TABLE IF NOT EXISTS languages (id TEXT PRIMARY KEY, name TEXT NOT NULL, era TEXT, display_order INTEGER DEFAULT 0);
	CREATE TABLE IF NOT EXISTS categories (id TEXT PRIMARY KEY, group_id TEXT NOT NULL, group_label TEXT NOT NULL, num TEXT, label TEXT NOT NULL);
	CREATE TABLE IF NOT EXISTS words (
		page_id INTEGER PRIMARY KEY, v TEXT NOT NULL, l TEXT NOT NULL, speech TEXT, gloss TEXT,
		cat TEXT, mark TEXT, stem TEXT, from_v TEXT, tengwar TEXT, orthography TEXT,
		parent_page_id INTEGER, notes_raw TEXT, notes_clean TEXT, search_document TEXT
	);
	CREATE TABLE IF NOT EXISTS word_refs (id INTEGER PRIMARY KEY AUTOINCREMENT, page_id INTEGER NOT NULL, source TEXT NOT NULL, v TEXT, gloss TEXT);
	CREATE TABLE IF NOT EXISTS word_derivations (id INTEGER PRIMARY KEY AUTOINCREMENT, page_id INTEGER NOT NULL, source_v TEXT NOT NULL, source_lang TEXT, ref_source TEXT);
	CREATE TABLE IF NOT EXISTS word_cognates (id INTEGER PRIMARY KEY AUTOINCREMENT, page_id INTEGER NOT NULL, cognate_v TEXT NOT NULL, cognate_lang TEXT, ref_source TEXT);
	CREATE TABLE IF NOT EXISTS word_elements (id INTEGER PRIMARY KEY AUTOINCREMENT, page_id INTEGER NOT NULL, element_v TEXT NOT NULL, element_lang TEXT NOT NULL, form TEXT, mark TEXT, position INTEGER DEFAULT 0);
	CREATE INDEX IF NOT EXISTS idx_word_elements_page ON word_elements(page_id);
	CREATE INDEX IF NOT EXISTS idx_word_elements_lookup ON word_elements(element_v, element_lang);
	CREATE TABLE IF NOT EXISTS word_inflections (id INTEGER PRIMARY KEY AUTOINCREMENT, page_id INTEGER NOT NULL, form TEXT NOT NULL, surface_v TEXT NOT NULL, ref_source TEXT, gloss TEXT, variant TEXT);
	CREATE INDEX IF NOT EXISTS idx_word_inflections_page ON word_inflections(page_id);
	CREATE TABLE IF NOT EXISTS word_relations (id INTEGER PRIMARY KEY AUTOINCREMENT, page_id INTEGER NOT NULL, rel_type TEXT NOT NULL, target_v TEXT NOT NULL, target_lang TEXT NOT NULL, mark TEXT);
	CREATE INDEX IF NOT EXISTS idx_word_relations_page ON word_relations(page_id);
	CREATE TABLE IF NOT EXISTS sources (prefix TEXT PRIMARY KEY, name TEXT NOT NULL, source_type TEXT, cite TEXT, notes_clean TEXT);
	CREATE TABLE IF NOT EXISTS phonetic_rules (id INTEGER PRIMARY KEY AUTOINCREMENT, rule_page_id INTEGER NOT NULL, lang TEXT NOT NULL, rule_from TEXT NOT NULL, rule_to TEXT NOT NULL, title TEXT NOT NULL);
	CREATE INDEX IF NOT EXISTS idx_phonetic_rules_lookup ON phonetic_rules(lang, rule_to, rule_from);
	CREATE INDEX IF NOT EXISTS idx_phonetic_rules_page ON phonetic_rules(rule_page_id);
	CREATE TABLE IF NOT EXISTS word_sound_changes (id INTEGER PRIMARY KEY AUTOINCREMENT, page_id INTEGER NOT NULL, deriv_source_v TEXT, start_stage TEXT, rule_lang TEXT NOT NULL, rule_from TEXT, rule_to TEXT NOT NULL, result_stage TEXT NOT NULL, step_order INTEGER DEFAULT 0, ref_source TEXT);
	CREATE INDEX IF NOT EXISTS idx_word_sound_changes_page ON word_sound_changes(page_id);
	CREATE INDEX IF NOT EXISTS idx_word_sound_changes_rule ON word_sound_changes(rule_lang, rule_to, rule_from);
	CREATE VIRTUAL TABLE IF NOT EXISTS word_fts USING fts5(v, gloss, notes_clean, content='words', content_rowid=page_id);
	CREATE VIRTUAL TABLE IF NOT EXISTS word_vectors USING vec0(page_id INTEGER PRIMARY KEY, embedding float[768]);
	`

	failBuild := func(msg string, err error) {
		_ = db.Close()
		_ = os.Remove(tmpDBPath)
		fmt.Printf("%s: %v\n", msg, err)
		os.Exit(1)
	}

	if _, err := db.Exec(schemaSQL); err != nil {
		failBuild("Error executing schema", err)
	}

	tx, err := db.Begin()
	if err != nil {
		failBuild("Failed to start transaction", err)
	}

	mustExec := func(stmt *sql.Stmt, args ...any) {
		if _, err := stmt.Exec(args...); err != nil {
			_ = tx.Rollback()
			failBuild("Failed to insert dataset row", err)
		}
	}

	mustPrepare := func(query string) *sql.Stmt {
		stmt, err := tx.Prepare(query)
		if err != nil {
			_ = tx.Rollback()
			failBuild("Failed to prepare SQL statement", err)
		}
		return stmt
	}

	// Insert meta placeholder
	builtAt := time.Now().UTC().Format(time.RFC3339)
	metaStmt := mustPrepare("INSERT INTO meta(key, value) VALUES (?, ?)")
	mustExec(metaStmt, "dataset_version", parsed.Version)
	mustExec(metaStmt, "dataset_sha256", parsed.SHA256)
	mustExec(metaStmt, "built_at", builtAt)
	mustExec(metaStmt, "word_count", strconv.Itoa(len(parsed.Words)))
	mustExec(metaStmt, "language_count", strconv.Itoa(len(parsed.Languages)))
	_ = metaStmt.Close()

	// Insert languages
	langStmt := mustPrepare("INSERT INTO languages(id, name, era, display_order) VALUES (?, ?, ?, ?)")
	for _, l := range parsed.Languages {
		mustExec(langStmt, l.ID, l.Name, l.Era, l.Order)
	}
	_ = langStmt.Close()

	// Insert categories
	catStmt := mustPrepare("INSERT INTO categories(id, group_id, group_label, num, label) VALUES (?, ?, ?, ?, ?)")
	for _, c := range parsed.Categories {
		mustExec(catStmt, c.ID, c.GroupID, c.GroupLabel, c.Num, c.Label)
	}
	_ = catStmt.Close()

	// Insert words
	wordStmt := mustPrepare(`INSERT INTO words(
		page_id, v, l, speech, gloss, cat, mark, stem, from_v, tengwar,
		orthography, parent_page_id, notes_raw, notes_clean, search_document
	) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`)

	ftsStmt := mustPrepare("INSERT INTO word_fts(rowid, v, gloss, notes_clean) VALUES (?, ?, ?, ?)")

	for _, w := range parsed.Words {
		mustExec(wordStmt, w.PageID, w.V, w.L, w.Speech, w.Gloss, w.Cat, w.Mark, w.Stem, w.FromV, w.Tengwar, w.Orthography, w.ParentPageID, w.NotesRaw, w.NotesClean, w.SearchDocument)
		mustExec(ftsStmt, w.PageID, w.V, w.Gloss, w.NotesClean)
	}
	_ = wordStmt.Close()
	_ = ftsStmt.Close()

	// Insert refs
	refStmt := mustPrepare("INSERT INTO word_refs(page_id, source, v, gloss) VALUES (?, ?, ?, ?)")
	for _, r := range parsed.Refs {
		mustExec(refStmt, r.PageID, r.Source, r.V, r.Gloss)
	}
	_ = refStmt.Close()

	// Insert derivations
	derivStmt := mustPrepare("INSERT INTO word_derivations(page_id, source_v, source_lang, ref_source) VALUES (?, ?, ?, ?)")
	for _, d := range parsed.Derivations {
		mustExec(derivStmt, d.PageID, d.SourceV, d.SourceLang, d.RefSource)
	}
	_ = derivStmt.Close()

	// Insert cognates
	cogStmt := mustPrepare("INSERT INTO word_cognates(page_id, cognate_v, cognate_lang, ref_source) VALUES (?, ?, ?, ?)")
	for _, c := range parsed.Cognates {
		mustExec(cogStmt, c.PageID, c.CognateV, c.CognateLang, c.RefSource)
	}
	_ = cogStmt.Close()

	// Insert compound elements
	elStmt := mustPrepare("INSERT INTO word_elements(page_id, element_v, element_lang, form, mark, position) VALUES (?, ?, ?, ?, ?, ?)")
	for _, el := range parsed.Elements {
		mustExec(elStmt, el.PageID, el.ElementV, el.ElementLang, el.Form, el.Mark, el.Position)
	}
	_ = elStmt.Close()

	// Insert attested inflections
	infStmt := mustPrepare("INSERT INTO word_inflections(page_id, form, surface_v, ref_source, gloss, variant) VALUES (?, ?, ?, ?, ?, ?)")
	for _, inf := range parsed.Inflections {
		mustExec(infStmt, inf.PageID, inf.Form, inf.SurfaceV, inf.RefSource, inf.Gloss, inf.Variant)
	}
	_ = infStmt.Close()

	// Insert comparative/stratigraphic cross-links
	relStmt := mustPrepare("INSERT INTO word_relations(page_id, rel_type, target_v, target_lang, mark) VALUES (?, ?, ?, ?, ?)")
	for _, rel := range parsed.Relations {
		mustExec(relStmt, rel.PageID, rel.RelType, rel.TargetV, rel.TargetLang, rel.Mark)
	}
	_ = relStmt.Close()

	// Insert bibliographic <source> definitions
	srcStmt := mustPrepare("INSERT OR REPLACE INTO sources(prefix, name, source_type, cite, notes_clean) VALUES (?, ?, ?, ?, ?)")
	for _, src := range parsed.Sources {
		mustExec(srcStmt, src.Prefix, src.Name, src.SourceType, src.Cite, src.NotesClean)
	}
	_ = srcStmt.Close()

	// Insert phonetic rules & attested sound-change steps
	prStmt := mustPrepare("INSERT INTO phonetic_rules(rule_page_id, lang, rule_from, rule_to, title) VALUES (?, ?, ?, ?, ?)")
	for _, pr := range parsed.PhoneticRules {
		mustExec(prStmt, pr.RulePageID, pr.Lang, pr.RuleFrom, pr.RuleTo, pr.Title)
	}
	_ = prStmt.Close()

	scStmt := mustPrepare("INSERT INTO word_sound_changes(page_id, deriv_source_v, start_stage, rule_lang, rule_from, rule_to, result_stage, step_order, ref_source) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)")
	for _, sc := range parsed.SoundChanges {
		mustExec(scStmt, sc.PageID, sc.DerivSourceV, sc.StartStage, sc.RuleLang, sc.RuleFrom, sc.RuleTo, sc.ResultStage, sc.StepOrder, sc.RefSource)
	}
	_ = scStmt.Close()

	if err := tx.Commit(); err != nil {
		failBuild("Failed to commit dataset transaction", err)
	}

	fmt.Println("Structured dictionary data inserted successfully.")

	vecInserted := 0
	vectorsAttempted := false
	if generateVectors {
		var embeddings map[int64][]float32
		var err error

		if *vertexFlag {
			vectorsAttempted = true
			embeddings, err = generateEmbeddingsVertex(*vertexProjectFlag, *vertexLocationFlag, embeddingModel, parsed.Words, seedVectors, *cachePathFlag, *workersFlag)
		} else if apiKey != "" {
			vectorsAttempted = true
			embeddings, err = generateEmbeddingsGemini(apiKey, embeddingModel, parsed.Words, seedVectors, *cachePathFlag, *workersFlag)
		} else if diff.NeedsEmbedding == 0 && len(seedVectors) > 0 {
			// All vectors already covered by seed DB — no API credentials needed!
			vectorsAttempted = true
			embeddings = make(map[int64][]float32, len(parsed.Words))
			for _, w := range parsed.Words {
				if vec, ok := seedVectors[w.SearchDocument]; ok {
					embeddings[w.PageID] = vec
				}
			}
			fmt.Printf("Reused all %d embeddings from seed DB with zero API calls.\n", len(embeddings))
		} else {
			failBuild("Vector build requested but neither -vertex nor GEMINI_API_KEY is set",
				fmt.Errorf("%d entries still require embedding", diff.NeedsEmbedding))
		}

		if err != nil {
			fmt.Printf("Warning: embedding worker reported errors: %v\n", err)
		}
		if len(embeddings) > 0 {
			fmt.Printf("Inserting %d vector embeddings into word_vectors table...\n", len(embeddings))
			vecTx, err := db.Begin()
			if err != nil {
				failBuild("Failed to begin vector transaction", err)
			}
			vecStmt, err := vecTx.Prepare("INSERT INTO word_vectors(page_id, embedding) VALUES (?, ?)")
			if err != nil {
				_ = vecTx.Rollback()
				failBuild("Failed to prepare vector statement", err)
			}

			for pid, emb := range embeddings {
				rawBytes := serializeFloat32(emb)
				if _, err := vecStmt.Exec(pid, rawBytes); err != nil {
					_ = vecStmt.Close()
					_ = vecTx.Rollback()
					failBuild("Failed to insert vector embedding", err)
				}
				vecInserted++
			}
			_ = vecStmt.Close()
			if err := vecTx.Commit(); err != nil {
				failBuild("Failed to commit vector transaction", err)
			}
			fmt.Println("Vector embeddings inserted successfully.")
		}
	}

	// Enforce minimum vector coverage gate before replacing the active database
	if vectorsAttempted && len(parsed.Words) > 0 {
		coveragePct := (float64(vecInserted) / float64(len(parsed.Words))) * 100.0
		if coveragePct < *minCoverageFlag {
			failBuild("Vector coverage gate failed (existing database preserved)",
				fmt.Errorf("coverage %.2f%% (%d/%d) is below -min-coverage %.2f%%",
					coveragePct, vecInserted, len(parsed.Words), *minCoverageFlag))
		}
	}

	// Update meta with actual embedding status and coverage
	if vecInserted > 0 {
		_, _ = db.Exec("INSERT OR REPLACE INTO meta(key, value) VALUES ('embedding_model', ?)", embeddingModel)
		_, _ = db.Exec("INSERT OR REPLACE INTO meta(key, value) VALUES ('embedding_dimensions', ?)", strconv.Itoa(embeddingDimensions))
		coveragePct := (float64(vecInserted) / float64(len(parsed.Words))) * 100.0
		_, _ = db.Exec("INSERT OR REPLACE INTO meta(key, value) VALUES ('vector_coverage', ?)", fmt.Sprintf("%.1f%%", coveragePct))
	} else {
		_, _ = db.Exec("INSERT OR REPLACE INTO meta(key, value) VALUES ('embedding_model', 'none')")
		_, _ = db.Exec("INSERT OR REPLACE INTO meta(key, value) VALUES ('embedding_dimensions', '0')")
		_, _ = db.Exec("INSERT OR REPLACE INTO meta(key, value) VALUES ('vector_coverage', '0%')")
	}

	fmt.Println("Optimizing SQLite database...")
	_, _ = db.Exec("ANALYZE")
	_, _ = db.Exec("VACUUM")
	_ = db.Close()

	// Atomic replacement with .bak rollback protection
	bakPath := dbPath + ".bak"
	if _, err := os.Stat(dbPath); err == nil {
		_ = os.Remove(bakPath)
		_ = os.Rename(dbPath, bakPath)
	}

	if err := os.Rename(tmpDBPath, dbPath); err != nil {
		fmt.Printf("Error replacing database file: %v\n", err)
		if _, err := os.Stat(bakPath); err == nil {
			_ = os.Rename(bakPath, dbPath)
		}
		os.Exit(1)
	}

	if fi, err := os.Stat(dbPath); err == nil {
		fmt.Printf("\n✓ Database build complete! Final file size: %.2f MB at %s\n", float64(fi.Size())/(1024*1024), dbPath)
	}
}

func serializeFloat32(vec []float32) []byte {
	buf := make([]byte, len(vec)*4)
	for i, v := range vec {
		u := math.Float32bits(v)
		binary.LittleEndian.PutUint32(buf[i*4:], u)
	}
	return buf
}
