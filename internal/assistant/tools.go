package assistant

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"unicode/utf8"

	"eldamo-app/internal/db"
	"eldamo-app/internal/prosody"
)

const (
	maxToolLimit          = 15
	defaultToolLimit      = 8
	maxToolNoteRunes      = 1200
	maxEntryNoteRunes     = 3500
	maxToolResponseBytes  = 16 * 1024
)

// LexiconStore abstracts the read-only local SQLite lexicon queries used by local__* tools.
// *db.Database satisfies this interface directly.
type LexiconStore interface {
	SearchFTS(query string, lang *string, speech *string, limit int) ([]db.SearchResult, error)
	GetFullEntry(pageID int64) (*db.FullEntryDetail, error)
	GetConcordance(root string, page, pageSize int) (db.BrowseResult, error)
	GetAttestationsBySource(source string, page, pageSize int) (db.BrowseResult, error)
	GetCompoundsByElement(elementV string, lang *string, page, pageSize int) (db.BrowseResult, error)
	GetCognateMatrix(pageID int64) (*db.CognateMatrix, error)
	ListPhoneticRules(lang *string, query *string, limit int) ([]db.PhoneticRuleSummary, error)
}

// ToolHandler executes a single tool call and returns structured response data plus any cited WordEntries.
type ToolHandler func(ctx context.Context, args map[string]any) (map[string]any, []db.WordEntry, error)

type registeredTool struct {
	decl    ToolDeclaration
	handler ToolHandler
}

// ToolRegistry manages local__* (and later opt-in candir__*) tools exposed to the assistant.
type ToolRegistry struct {
	order []string
	tools map[string]registeredTool
}

// NewToolRegistry constructs an empty ToolRegistry.
func NewToolRegistry() *ToolRegistry {
	return &ToolRegistry{
		tools: make(map[string]registeredTool),
	}
}

// Register adds or replaces a tool declaration and its execution handler.
func (r *ToolRegistry) Register(decl ToolDeclaration, handler ToolHandler) {
	if _, exists := r.tools[decl.Name]; !exists {
		r.order = append(r.order, decl.Name)
	}
	r.tools[decl.Name] = registeredTool{decl: decl, handler: handler}
}

// Declarations returns all registered tool declarations in registration order.
func (r *ToolRegistry) Declarations() []ToolDeclaration {
	if r == nil || len(r.order) == 0 {
		return nil
	}
	out := make([]ToolDeclaration, 0, len(r.order))
	for _, name := range r.order {
		out = append(out, r.tools[name].decl)
	}
	return out
}

// Execute runs the requested tool call and enforces the 16 KiB tool output ceiling.
func (r *ToolRegistry) Execute(ctx context.Context, call ToolCall) (map[string]any, []db.WordEntry, error) {
	if r == nil {
		return map[string]any{"error": "no tools registered"}, nil, fmt.Errorf("tool registry is nil")
	}
	entry, ok := r.tools[call.Name]
	if !ok {
		return map[string]any{"error": fmt.Sprintf("unknown tool %q", call.Name)}, nil, fmt.Errorf("unknown tool %q", call.Name)
	}
	resp, citations, err := entry.handler(ctx, call.Args)
	if err != nil {
		return map[string]any{"error": err.Error()}, citations, err
	}
	return enforceResponseBudget(resp), citations, nil
}

// RegisterLocalLexiconTools registers the 5 read-only local__* SQLite lexicon tools.
// searchVectorFn may be nil when vector search is disabled or unavailable.
func RegisterLocalLexiconTools(
	reg *ToolRegistry,
	store LexiconStore,
	searchVectorFn func(query string, limit int) ([]db.SearchResult, error),
) {
	if reg == nil || store == nil {
		return
	}

	reg.Register(ToolDeclaration{
		Name:        "local__search_fts",
		Description: "Search the local offline Eldamo SQLite lexicon by Elvish headword, English gloss, or commentary using FTS5 full-text search.",
		ParametersJSONSchema: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"query": map[string]any{"type": "string", "description": "Keyword or phrase to search (e.g. 'elen', 'star', 'silver')."},
				"lang":  map[string]any{"type": "string", "description": "Optional Eldamo language code filter (e.g. 'q' Quenya, 's' Sindarin, 'p' Primitive Elvish, 'nq' Neo-Quenya)."},
				"limit": map[string]any{"type": "integer", "description": "Maximum results to return (1-15, default 8)."},
			},
			"required": []string{"query"},
		},
	}, func(_ context.Context, args map[string]any) (map[string]any, []db.WordEntry, error) {
		query := strings.TrimSpace(stringArg(args, "query"))
		if query == "" {
			return nil, nil, fmt.Errorf("query is required")
		}
		var langPtr *string
		if lang := strings.TrimSpace(stringArg(args, "lang")); lang != "" {
			langPtr = &lang
		}
		limit := clampLimit(intArg(args, "limit", defaultToolLimit))
		results, err := store.SearchFTS(query, langPtr, nil, limit)
		if err != nil {
			return nil, nil, err
		}
		items, cits := compactSearchResults(results)
		return map[string]any{"count": len(items), "entries": items}, cits, nil
	})

	if searchVectorFn != nil {
		reg.Register(ToolDeclaration{
			Name:        "local__search_vector",
			Description: "Perform conceptual semantic search across the local Eldamo lexicon using 768-dim embeddings (falls back to FTS5 if unavailable).",
			ParametersJSONSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"query": map[string]any{"type": "string", "description": "Conceptual or descriptive query (e.g. 'radiance of morning light')."},
					"limit": map[string]any{"type": "integer", "description": "Maximum results to return (1-15, default 8)."},
				},
				"required": []string{"query"},
			},
		}, func(_ context.Context, args map[string]any) (map[string]any, []db.WordEntry, error) {
			query := strings.TrimSpace(stringArg(args, "query"))
			if query == "" {
				return nil, nil, fmt.Errorf("query is required")
			}
			limit := clampLimit(intArg(args, "limit", defaultToolLimit))
			results, err := searchVectorFn(query, limit)
			if err != nil {
				return nil, nil, err
			}
			items, cits := compactSearchResults(results)
			return map[string]any{"count": len(items), "entries": items}, cits, nil
		})
	}

	reg.Register(ToolDeclaration{
		Name:        "local__get_entry",
		Description: "Fetch full details for a specific Eldamo lexicon entry by page_id, including notes, derivations, cognates, children, and manuscript attestations.",
		ParametersJSONSchema: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"page_id": map[string]any{"type": "integer", "description": "Numeric Eldamo page_id of the entry."},
			},
			"required": []string{"page_id"},
		},
	}, func(_ context.Context, args map[string]any) (map[string]any, []db.WordEntry, error) {
		pageID := int64Arg(args, "page_id")
		if pageID <= 0 {
			return nil, nil, fmt.Errorf("valid positive page_id is required")
		}
		detail, err := store.GetFullEntry(pageID)
		if err != nil {
			return nil, nil, err
		}
		if detail == nil {
			return map[string]any{"found": false}, nil, nil
		}

		refs := make([]map[string]string, 0, min(len(detail.Refs), 12))
		for i, r := range detail.Refs {
			if i >= 12 {
				break
			}
			refs = append(refs, map[string]string{"source": r.Source, "v": r.V, "gloss": r.Gloss})
		}
		derivs := make([]map[string]any, 0, len(detail.Derivations))
		for _, d := range detail.Derivations {
			m := map[string]any{"source_v": d.SourceV}
			if d.SourceLang != nil {
				m["source_lang"] = *d.SourceLang
			}
			if d.ResolvedPageID != nil {
				m["resolved_page_id"] = *d.ResolvedPageID
			}
			derivs = append(derivs, m)
		}
		cogs := make([]map[string]any, 0, len(detail.Cognates))
		for _, c := range detail.Cognates {
			m := map[string]any{"cognate_v": c.CognateV}
			if c.CognateLang != nil {
				m["cognate_lang"] = *c.CognateLang
			}
			if c.ResolvedPageID != nil {
				m["resolved_page_id"] = *c.ResolvedPageID
			}
			cogs = append(cogs, m)
		}
		children := make([]map[string]any, 0, min(len(detail.Children), 15))
		for i, ch := range detail.Children {
			if i >= 15 {
				break
			}
			children = append(children, map[string]any{"page_id": ch.PageID, "v": ch.V, "l": ch.L, "gloss": ch.Gloss})
		}
		elems := make([]map[string]any, 0, len(detail.Elements))
		for _, el := range detail.Elements {
			m := map[string]any{"element_v": el.ElementV, "element_lang": el.ElementLang}
			if el.Form != "" {
				m["form"] = el.Form
			}
			if el.ResolvedGloss != "" {
				m["gloss"] = el.ResolvedGloss
			}
			if el.ResolvedPageID != nil {
				m["resolved_page_id"] = *el.ResolvedPageID
			}
			elems = append(elems, m)
		}
		infs := make([]map[string]any, 0, min(len(detail.Inflections), 12))
		for i, inf := range detail.Inflections {
			if i >= 12 {
				break
			}
			m := map[string]any{"form": inf.Form, "surface_v": inf.SurfaceV}
			if inf.RefSource != "" {
				m["source"] = inf.RefSource
			}
			if inf.Gloss != "" {
				m["gloss"] = inf.Gloss
			}
			infs = append(infs, m)
		}
		usedIn := make([]map[string]any, 0, min(len(detail.UsedInCompounds), 10))
		for i, u := range detail.UsedInCompounds {
			if i >= 10 {
				break
			}
			usedIn = append(usedIn, map[string]any{"page_id": u.PageID, "v": u.V, "l": u.L, "gloss": u.Gloss})
		}

		soundChanges := make([]map[string]any, 0, min(len(detail.SoundChanges), 12))
		for i, sc := range detail.SoundChanges {
			if i >= 12 {
				break
			}
			m := map[string]any{
				"start_stage":  sc.StartStage,
				"result_stage": sc.ResultStage,
				"rule_from":    sc.RuleFrom,
				"rule_to":      sc.RuleTo,
				"rule_lang":    sc.RuleLang,
			}
			if sc.RuleTitle != "" {
				m["rule_title"] = sc.RuleTitle
			}
			if sc.RulePageID != nil {
				m["rule_page_id"] = *sc.RulePageID
			}
			soundChanges = append(soundChanges, m)
		}

		out := map[string]any{
			"found":             true,
			"page_id":           detail.Entry.PageID,
			"v":                 detail.Entry.V,
			"l":                 detail.Entry.L,
			"speech":            detail.Entry.Speech,
			"mark":              detail.Entry.Mark,
			"gloss":             detail.Entry.Gloss,
			"notes":             truncateRunes(detail.Entry.NotesClean, maxEntryNoteRunes),
			"elements":          elems,
			"used_in_compounds": usedIn,
			"used_in_count":     detail.UsedInCount,
			"inflections":       infs,
			"sound_changes":     soundChanges,
			"derivations":       derivs,
			"cognates":          cogs,
			"children":          children,
			"refs":              refs,
		}
		return out, []db.WordEntry{detail.Entry}, nil
	})

	reg.Register(ToolDeclaration{
		Name:        "local__get_concordance",
		Description: "Find Eldamo entries derived from or associated with an etymological root stem (e.g. 'EL', 'KAL', 'GAL').",
		ParametersJSONSchema: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"root":  map[string]any{"type": "string", "description": "Etymological root stem (e.g. 'EL', 'KAL')."},
				"limit": map[string]any{"type": "integer", "description": "Maximum results to return (1-15, default 8)."},
			},
			"required": []string{"root"},
		},
	}, func(_ context.Context, args map[string]any) (map[string]any, []db.WordEntry, error) {
		root := strings.TrimSpace(stringArg(args, "root"))
		if root == "" {
			return nil, nil, fmt.Errorf("root is required")
		}
		limit := clampLimit(intArg(args, "limit", defaultToolLimit))
		res, err := store.GetConcordance(root, 1, limit)
		if err != nil {
			return nil, nil, err
		}
		items, cits := compactWordEntries(res.Entries)
		return map[string]any{"root": root, "total_count": res.TotalCount, "entries": items}, cits, nil
	})

	reg.Register(ToolDeclaration{
		Name:        "local__get_attestations_by_source",
		Description: "Look up Eldamo entries attested in a specific Tolkien published work or linguistic journal (e.g. 'PE17', 'WJ', 'LotR', 'Let', 'S').",
		ParametersJSONSchema: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"source": map[string]any{"type": "string", "description": "Primary bibliographic source code (e.g. 'PE17', 'WJ', 'LotR', 'Let')."},
				"limit":  map[string]any{"type": "integer", "description": "Maximum results to return (1-15, default 8)."},
			},
			"required": []string{"source"},
		},
	}, func(_ context.Context, args map[string]any) (map[string]any, []db.WordEntry, error) {
		source := strings.TrimSpace(stringArg(args, "source"))
		if source == "" {
			return nil, nil, fmt.Errorf("source is required")
		}
		limit := clampLimit(intArg(args, "limit", defaultToolLimit))
		res, err := store.GetAttestationsBySource(source, 1, limit)
		if err != nil {
			return nil, nil, err
		}
		items, cits := compactWordEntries(res.Entries)
		return map[string]any{"source": source, "total_count": res.TotalCount, "entries": items}, cits, nil
	})

	reg.Register(ToolDeclaration{
		Name:        "local__find_compounds_by_element",
		Description: "Find Eldamo compound words or names built from a specific morphological element (reverse morpheme lookup, e.g. 'ar(a)-', 'elen', 'galad').",
		ParametersJSONSchema: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"element": map[string]any{"type": "string", "description": "Exact morphological element headword (e.g. 'ar(a)-', 'gorn¹', 'elen')."},
				"lang":    map[string]any{"type": "string", "description": "Optional Eldamo language code filter (e.g. 's', 'q')."},
				"limit":   map[string]any{"type": "integer", "description": "Maximum results to return (1-15, default 8)."},
			},
			"required": []string{"element"},
		},
	}, func(_ context.Context, args map[string]any) (map[string]any, []db.WordEntry, error) {
		el := strings.TrimSpace(stringArg(args, "element"))
		if el == "" {
			return nil, nil, fmt.Errorf("element is required")
		}
		var langPtr *string
		if lang := strings.TrimSpace(stringArg(args, "lang")); lang != "" {
			langPtr = &lang
		}
		limit := clampLimit(intArg(args, "limit", defaultToolLimit))
		res, err := store.GetCompoundsByElement(el, langPtr, 1, limit)
		if err != nil {
			return nil, nil, err
		}
		items, cits := compactWordEntries(res.Entries)
		return map[string]any{"element": el, "total_count": res.TotalCount, "entries": items}, cits, nil
	})

	reg.Register(ToolDeclaration{
		Name:        "local__analyze_prosody",
		Description: "Compute deterministic Appendix E syllabification, syllable weights (Light/Heavy/Superheavy), and primary metrical stress for Quenya, Sindarin, or Primitive Elvish words or phrases.",
		ParametersJSONSchema: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"text": map[string]any{"type": "string", "description": "Elvish word or phrase to syllabify (e.g. 'Eldamar', 'Imladris', 'Barad-dûr')."},
				"lang": map[string]any{"type": "string", "description": "Eldamo language code ('q' Quenya, 's' Sindarin, 'p' Primitive Elvish)."},
			},
			"required": []string{"text", "lang"},
		},
	}, func(_ context.Context, args map[string]any) (map[string]any, []db.WordEntry, error) {
		text := strings.TrimSpace(stringArg(args, "text"))
		lang := strings.TrimSpace(stringArg(args, "lang"))
		if text == "" || lang == "" {
			return nil, nil, fmt.Errorf("text and lang are required")
		}
		analyses := prosody.AnalyzePhrase(text, lang)
		if len(analyses) == 0 {
			return map[string]any{"supported": false, "lang": lang, "text": text}, nil, nil
		}
		return map[string]any{"supported": true, "words": analyses}, nil, nil
	})

	reg.Register(ToolDeclaration{
		Name:        "local__compare_cognates",
		Description: "Build a comparative cross-dialect and cross-period cognate matrix for an Eldamo entry by page_id (comparing Quenya, Sindarin, Telerin, Noldorin, Gnomish, etc.).",
		ParametersJSONSchema: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"page_id": map[string]any{"type": "integer", "description": "Numeric Eldamo page_id of the focus entry."},
			},
			"required": []string{"page_id"},
		},
	}, func(_ context.Context, args map[string]any) (map[string]any, []db.WordEntry, error) {
		pageID := int64Arg(args, "page_id")
		if pageID <= 0 {
			return nil, nil, fmt.Errorf("valid positive page_id is required")
		}
		matrix, err := store.GetCognateMatrix(pageID)
		if err != nil {
			return nil, nil, err
		}
		if matrix == nil {
			return map[string]any{"found": false}, nil, nil
		}
		rows := make([]map[string]any, 0, min(len(matrix.Rows), 25))
		cits := make([]db.WordEntry, 0, min(len(matrix.Rows), 10))
		for i, r := range matrix.Rows {
			if i >= 25 {
				break
			}
			rows = append(rows, map[string]any{
				"page_id":       r.PageID,
				"v":             r.V,
				"l":             r.L,
				"lang_name":     r.LangName,
				"era":           r.Era,
				"gloss":         r.Gloss,
				"mark":          r.Mark,
				"relation_kind": r.RelationKind,
			})
			if i < 10 {
				cits = append(cits, db.WordEntry{PageID: r.PageID, V: r.V, L: r.L, Gloss: r.Gloss, Speech: r.Speech, Mark: r.Mark})
			}
		}
		return map[string]any{
			"found":       true,
			"shared_root": matrix.SharedRoot,
			"count":       len(matrix.Rows),
			"rows":        rows,
		}, cits, nil
	})

	reg.Register(ToolDeclaration{
		Name:        "local__list_sound_laws",
		Description: "Search historical phonological sound-change laws in Eldamo (e.g. vowel shortening, lenition, consonant assimilation) filtered by language and keyword.",
		ParametersJSONSchema: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"lang":  map[string]any{"type": "string", "description": "Optional Eldamo language code (e.g. 'q', 's', 'p', 'ad')."},
				"query": map[string]any{"type": "string", "description": "Optional keyword or sound pattern (e.g. 'vowel', 'lenition', 'ae', 'nd')."},
				"limit": map[string]any{"type": "integer", "description": "Maximum rules to return (1-15, default 8)."},
			},
		},
	}, func(_ context.Context, args map[string]any) (map[string]any, []db.WordEntry, error) {
		var langPtr, queryPtr *string
		if lang := strings.TrimSpace(stringArg(args, "lang")); lang != "" {
			langPtr = &lang
		}
		if q := strings.TrimSpace(stringArg(args, "query")); q != "" {
			queryPtr = &q
		}
		limit := clampLimit(intArg(args, "limit", defaultToolLimit))
		rules, err := store.ListPhoneticRules(langPtr, queryPtr, limit)
		if err != nil {
			return nil, nil, err
		}
		return map[string]any{"count": len(rules), "rules": rules}, nil, nil
	})
}

func compactSearchResults(results []db.SearchResult) ([]map[string]any, []db.WordEntry) {
	items := make([]map[string]any, 0, len(results))
	cits := make([]db.WordEntry, 0, len(results))
	for _, r := range results {
		cits = append(cits, r.Entry)
		items = append(items, map[string]any{
			"page_id": r.Entry.PageID,
			"v":       r.Entry.V,
			"l":       r.Entry.L,
			"speech":  r.Entry.Speech,
			"mark":    r.Entry.Mark,
			"gloss":   r.Entry.Gloss,
			"notes":   truncateRunes(r.Entry.NotesClean, maxToolNoteRunes),
			"score":   r.Score,
		})
	}
	return items, cits
}

func compactWordEntries(entries []db.WordEntry) ([]map[string]any, []db.WordEntry) {
	items := make([]map[string]any, 0, len(entries))
	cits := make([]db.WordEntry, 0, len(entries))
	for _, e := range entries {
		cits = append(cits, e)
		items = append(items, map[string]any{
			"page_id": e.PageID,
			"v":       e.V,
			"l":       e.L,
			"speech":  e.Speech,
			"mark":    e.Mark,
			"gloss":   e.Gloss,
			"notes":   truncateRunes(e.NotesClean, maxToolNoteRunes),
		})
	}
	return items, cits
}

func enforceResponseBudget(resp map[string]any) map[string]any {
	raw, err := json.Marshal(resp)
	if err != nil || len(raw) <= maxToolResponseBytes {
		return resp
	}
	truncated := string(raw[:maxToolResponseBytes])
	return map[string]any{
		"truncated": true,
		"preview":   truncated,
	}
}

func truncateRunes(s string, maxRunes int) string {
	if maxRunes <= 0 || utf8.RuneCountInString(s) <= maxRunes {
		return s
	}
	runes := []rune(s)
	return string(runes[:maxRunes]) + "..."
}

func clampLimit(n int) int {
	if n <= 0 {
		return defaultToolLimit
	}
	if n > maxToolLimit {
		return maxToolLimit
	}
	return n
}

func stringArg(args map[string]any, key string) string {
	if args == nil {
		return ""
	}
	if v, ok := args[key].(string); ok {
		return v
	}
	return ""
}

func intArg(args map[string]any, key string, fallback int) int {
	if args == nil {
		return fallback
	}
	switch v := args[key].(type) {
	case float64:
		return int(v)
	case int:
		return v
	case int64:
		return int(v)
	default:
		return fallback
	}
}

func int64Arg(args map[string]any, key string) int64 {
	if args == nil {
		return 0
	}
	switch v := args[key].(type) {
	case float64:
		return int64(v)
	case int64:
		return v
	case int:
		return int64(v)
	default:
		return 0
	}
}
