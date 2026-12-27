package assistant

import (
	"context"
	"errors"
	"strings"
	"testing"

	"eldamo-app/internal/db"
)

type fakeLexiconStore struct {
	entries map[int64]db.WordEntry
}

func (f *fakeLexiconStore) SearchFTS(query string, _ *string, _ *string, _ int) ([]db.SearchResult, error) {
	var out []db.SearchResult
	for _, e := range f.entries {
		if strings.Contains(strings.ToLower(e.V), strings.ToLower(query)) ||
			strings.Contains(strings.ToLower(e.Gloss), strings.ToLower(query)) {
			out = append(out, db.SearchResult{Entry: e, Score: 1.0})
		}
	}
	return out, nil
}

func (f *fakeLexiconStore) GetFullEntry(pageID int64) (*db.FullEntryDetail, error) {
	e, ok := f.entries[pageID]
	if !ok {
		return nil, nil
	}
	return &db.FullEntryDetail{
		Entry: e,
		Refs:  []db.WordRef{{Source: "PE17/067", V: e.V, Gloss: e.Gloss}},
	}, nil
}

func (f *fakeLexiconStore) GetConcordance(root string, _, _ int) (db.BrowseResult, error) {
	var out []db.WordEntry
	for _, e := range f.entries {
		if strings.EqualFold(e.FromV, root) {
			out = append(out, e)
		}
	}
	return db.BrowseResult{Entries: out, TotalCount: int64(len(out)), Page: 1, PageSize: len(out)}, nil
}

func (f *fakeLexiconStore) GetAttestationsBySource(source string, _, _ int) (db.BrowseResult, error) {
	if source == "PE17" {
		if e, ok := f.entries[101]; ok {
			return db.BrowseResult{Entries: []db.WordEntry{e}, TotalCount: 1, Page: 1, PageSize: 1}, nil
		}
	}
	return db.BrowseResult{}, nil
}

func (f *fakeLexiconStore) GetCompoundsByElement(elementV string, _ *string, _, _ int) (db.BrowseResult, error) {
	if elementV == "elen" {
		if e, ok := f.entries[101]; ok {
			return db.BrowseResult{Entries: []db.WordEntry{e}, TotalCount: 1, Page: 1, PageSize: 1}, nil
		}
	}
	return db.BrowseResult{}, nil
}

func (f *fakeLexiconStore) GetCognateMatrix(pageID int64) (*db.CognateMatrix, error) {
	e, ok := f.entries[pageID]
	if !ok {
		return nil, nil
	}
	return &db.CognateMatrix{
		FocusEntry: e,
		SharedRoot: e.FromV,
		Rows:       []db.CognateMatrixRow{{PageID: e.PageID, V: e.V, L: e.L, Gloss: e.Gloss, RelationKind: "focus"}},
	}, nil
}

func (f *fakeLexiconStore) ListPhoneticRules(_ *string, _ *string, _ int) ([]db.PhoneticRuleSummary, error) {
	return []db.PhoneticRuleSummary{{RulePageID: 500, Lang: "q", Title: "[ae] became [ē]", RuleFrom: "ae", RuleTo: "ē", ExampleCount: 12}}, nil
}

type scriptedProvider struct {
	steps []func(ctx context.Context, req TurnRequest, onChunk func(StreamChunk)) (*TurnResponse, error)
	calls int
}

func (p *scriptedProvider) Generate(ctx context.Context, req TurnRequest) (*TurnResponse, error) {
	return p.GenerateStream(ctx, req, nil)
}

func (p *scriptedProvider) GenerateStream(ctx context.Context, req TurnRequest, onChunk func(StreamChunk)) (*TurnResponse, error) {
	idx := p.calls
	p.calls++
	if idx >= len(p.steps) {
		return &TurnResponse{Text: "fallback"}, nil
	}
	return p.steps[idx](ctx, req, onChunk)
}

func TestSessionToolLoopAndCitationDeduplication(t *testing.T) {
	store := &fakeLexiconStore{
		entries: map[int64]db.WordEntry{
			101: {PageID: 101, V: "elen", L: "q", Gloss: "star", FromV: "EL", NotesClean: "Quenya word for star."},
			102: {PageID: 102, V: "êl", L: "s", Gloss: "star", FromV: "EL", NotesClean: "Sindarin word for star."},
		},
	}
	reg := NewToolRegistry()
	RegisterLocalLexiconTools(reg, store, func(query string, limit int) ([]db.SearchResult, error) {
		return store.SearchFTS(query, nil, nil, limit)
	})

	if len(reg.Declarations()) != 9 {
		t.Fatalf("registered tools = %d, want 9", len(reg.Declarations()))
	}

	provider := &scriptedProvider{
		steps: []func(context.Context, TurnRequest, func(StreamChunk)) (*TurnResponse, error){
			// Round 1: model invokes local__search_fts and local__get_entry (overlapping page_id 101)
			func(_ context.Context, req TurnRequest, _ func(StreamChunk)) (*TurnResponse, error) {
				if len(req.Tools) != 9 {
					t.Errorf("round 1 tool count = %d, want 9", len(req.Tools))
				}
				return &TurnResponse{
					ToolCalls: []ToolCall{
						{ID: "c1", Name: "local__search_fts", Args: map[string]any{"query": "star"}},
						{ID: "c2", Name: "local__get_entry", Args: map[string]any{"page_id": float64(101)}},
						{ID: "c3", Name: "local__get_concordance", Args: map[string]any{"root": "EL"}},
						{ID: "c4", Name: "local__get_attestations_by_source", Args: map[string]any{"source": "PE17"}},
					},
				}, nil
			},
			// Round 2: model receives tool outputs and streams final answer
			func(_ context.Context, req TurnRequest, onChunk func(StreamChunk)) (*TurnResponse, error) {
				if len(req.Messages) != 3 || req.Messages[2].Role != RoleTool || len(req.Messages[2].ToolResults) != 4 {
					t.Fatalf("unexpected tool messages: %+v", req.Messages)
				}
				onChunk(StreamChunk{DeltaText: "Quenya **elen** "})
				onChunk(StreamChunk{DeltaText: "and Sindarin **êl** mean star."})
				onChunk(StreamChunk{Done: true})
				return &TurnResponse{Text: "Quenya **elen** and Sindarin **êl** mean star."}, nil
			},
		},
	}

	sess := NewSession()
	var events []StreamEvent
	text, cits, toolsUsed, err := sess.RunTurn(
		context.Background(),
		"turn-1",
		provider,
		"gemini-helium",
		"System prompt",
		"Words for star?",
		[]db.WordEntry{{PageID: 101, V: "elen", L: "q", Gloss: "star"}},
		reg,
		func(ev StreamEvent) { events = append(events, ev) },
	)
	if err != nil {
		t.Fatalf("RunTurn failed: %v", err)
	}
	if text != "Quenya **elen** and Sindarin **êl** mean star." {
		t.Fatalf("text = %q", text)
	}
	if len(cits) != 2 {
		t.Fatalf("deduplicated citations = %d, want 2 (101 & 102)", len(cits))
	}
	if len(toolsUsed) != 4 {
		t.Fatalf("toolsUsed = %v, want 4 tools", toolsUsed)
	}
	if sess.HistoryLen() != 2 {
		t.Fatalf("HistoryLen = %d, want 2", sess.HistoryLen())
	}

	// Verify tool_start, tool_done, delta, and done events were emitted.
	var sawToolStart, sawDelta, sawDone bool
	for _, ev := range events {
		if ev.Type == EventToolStart {
			sawToolStart = true
		}
		if ev.Type == EventDelta {
			sawDelta = true
		}
		if ev.Type == EventDone {
			sawDone = true
		}
	}
	if !sawToolStart || !sawDelta || !sawDone {
		t.Fatalf("missing expected events: toolStart=%t delta=%t done=%t", sawToolStart, sawDelta, sawDone)
	}
}

func TestSessionMultiTurnAndReset(t *testing.T) {
	var seenMsgCounts []int
	provider := &scriptedProvider{
		steps: []func(context.Context, TurnRequest, func(StreamChunk)) (*TurnResponse, error){
			func(_ context.Context, req TurnRequest, onChunk func(StreamChunk)) (*TurnResponse, error) {
				seenMsgCounts = append(seenMsgCounts, len(req.Messages))
				onChunk(StreamChunk{DeltaText: "First answer"})
				return &TurnResponse{Text: "First answer"}, nil
			},
			func(_ context.Context, req TurnRequest, onChunk func(StreamChunk)) (*TurnResponse, error) {
				seenMsgCounts = append(seenMsgCounts, len(req.Messages))
				onChunk(StreamChunk{DeltaText: "Follow-up answer"})
				return &TurnResponse{Text: "Follow-up answer"}, nil
			},
		},
	}

	sess := NewSession()
	if _, _, _, err := sess.RunTurn(context.Background(), "t1", provider, "gemini-helium", "sys", "Turn 1", nil, nil, nil); err != nil {
		t.Fatalf("turn 1 failed: %v", err)
	}
	if _, _, _, err := sess.RunTurn(context.Background(), "t2", provider, "gemini-helium", "sys", "Turn 2", nil, nil, nil); err != nil {
		t.Fatalf("turn 2 failed: %v", err)
	}
	if len(seenMsgCounts) != 2 || seenMsgCounts[0] != 1 || seenMsgCounts[1] != 3 {
		t.Fatalf("seenMsgCounts = %v, want [1, 3]", seenMsgCounts)
	}

	sess.Reset()
	if sess.HistoryLen() != 0 {
		t.Fatalf("HistoryLen after Reset = %d, want 0", sess.HistoryLen())
	}
}

func TestSessionCancellationPreservesPartialTextWithoutCorruptingHistory(t *testing.T) {
	sess := NewSession()
	provider := &scriptedProvider{
		steps: []func(context.Context, TurnRequest, func(StreamChunk)) (*TurnResponse, error){
			func(ctx context.Context, _ TurnRequest, onChunk func(StreamChunk)) (*TurnResponse, error) {
				onChunk(StreamChunk{DeltaText: "Partial response..."})
				sess.Cancel()
				<-ctx.Done()
				return nil, ctx.Err()
			},
		},
	}

	var cancelledEvent *StreamEvent
	partial, _, _, err := sess.RunTurn(context.Background(), "t-cancel", provider, "gemini-helium", "sys", "Long query", nil, nil, func(ev StreamEvent) {
		if ev.Type == EventCancelled {
			cp := ev
			cancelledEvent = &cp
		}
	})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("err = %v, want context.Canceled", err)
	}
	if partial != "Partial response..." {
		t.Fatalf("partial = %q, want 'Partial response...'", partial)
	}
	if cancelledEvent == nil || cancelledEvent.Text != "Partial response..." {
		t.Fatalf("cancelledEvent = %+v, want EventCancelled with partial text", cancelledEvent)
	}
	if sess.HistoryLen() != 0 {
		t.Fatalf("HistoryLen after cancelled turn = %d, want 0", sess.HistoryLen())
	}
}

func TestSessionFinalSynthesisRoundDisablesToolCalling(t *testing.T) {
	reg := NewToolRegistry()
	reg.Register(ToolDeclaration{Name: "local__search_fts", Description: "search"}, func(_ context.Context, _ map[string]any) (map[string]any, []db.WordEntry, error) {
		return map[string]any{"count": 1}, []db.WordEntry{{PageID: 101, V: "elen", L: "q", Gloss: "star"}}, nil
	})

	steps := make([]func(context.Context, TurnRequest, func(StreamChunk)) (*TurnResponse, error), 0, MaxToolRounds+1)
	for range MaxToolRounds {
		steps = append(steps, func(_ context.Context, req TurnRequest, _ func(StreamChunk)) (*TurnResponse, error) {
			if req.DisableToolCalling {
				t.Errorf("expected DisableToolCalling=false during tool rounds")
			}
			return &TurnResponse{
				ToolCalls: []ToolCall{{ID: "c", Name: "local__search_fts", Args: map[string]any{"query": "star"}}},
			}, nil
		})
	}
	steps = append(steps, func(_ context.Context, req TurnRequest, onChunk func(StreamChunk)) (*TurnResponse, error) {
		if !req.DisableToolCalling {
			t.Errorf("expected DisableToolCalling=true on final synthesis round")
		}
		if len(req.Tools) != 1 {
			t.Errorf("expected tool declarations preserved on final round for schema parity, got %d", len(req.Tools))
		}
		onChunk(StreamChunk{DeltaText: "Final synthesized answer."})
		return &TurnResponse{Text: "Final synthesized answer."}, nil
	})

	sess := NewSession()
	text, cits, toolsUsed, err := sess.RunTurn(context.Background(), "t-synth", &scriptedProvider{steps: steps}, "gemini-helium", "sys", "star", nil, reg, nil)
	if err != nil {
		t.Fatalf("RunTurn failed: %v", err)
	}
	if text != "Final synthesized answer." {
		t.Fatalf("text = %q, want 'Final synthesized answer.'", text)
	}
	if len(cits) != 1 || len(toolsUsed) != 1 {
		t.Fatalf("cits=%d toolsUsed=%d, want 1 and 1", len(cits), len(toolsUsed))
	}
}

func TestSessionEmptyFinalResponseReturnsErrorWithoutEmittingDone(t *testing.T) {
	reg := NewToolRegistry()
	reg.Register(ToolDeclaration{Name: "local__search_fts", Description: "search"}, func(_ context.Context, _ map[string]any) (map[string]any, []db.WordEntry, error) {
		return map[string]any{"count": 1}, []db.WordEntry{{PageID: 101, V: "elen", L: "q", Gloss: "star"}}, nil
	})

	// Simulate a model that keeps returning tool calls with empty text even on the final round.
	steps := make([]func(context.Context, TurnRequest, func(StreamChunk)) (*TurnResponse, error), MaxToolRounds+1)
	for i := range steps {
		steps[i] = func(_ context.Context, _ TurnRequest, _ func(StreamChunk)) (*TurnResponse, error) {
			return &TurnResponse{
				ToolCalls: []ToolCall{{ID: "c", Name: "local__search_fts", Args: map[string]any{"query": "star"}}},
			}, nil
		}
	}

	var sawDone bool
	sess := NewSession()
	_, cits, toolsUsed, err := sess.RunTurn(context.Background(), "t-empty", &scriptedProvider{steps: steps}, "gemini-helium", "sys", "star", nil, reg, func(ev StreamEvent) {
		if ev.Type == EventDone {
			sawDone = true
		}
	})
	if err == nil || !strings.Contains(err.Error(), "no final text") {
		t.Fatalf("err = %v, want 'no final text' error", err)
	}
	if sawDone {
		t.Fatal("EventDone should not be emitted when final text is empty")
	}
	if len(cits) != 1 || len(toolsUsed) != 1 {
		t.Fatalf("expected collected citations/tools preserved for fallback: cits=%d tools=%d", len(cits), len(toolsUsed))
	}
	if sess.HistoryLen() != 0 {
		t.Fatalf("HistoryLen = %d, want 0 (empty model turn must not pollute history)", sess.HistoryLen())
	}
}
