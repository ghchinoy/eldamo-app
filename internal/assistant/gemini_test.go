package assistant

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"

	"eldamo-app/internal/db"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

func TestGeminiProviderLazyInit(t *testing.T) {
	called := false
	provider := NewGeminiProvider(GeminiConfig{
		APIKeyFunc: func() (string, error) {
			called = true
			return "", nil
		},
	})
	if called {
		t.Fatal("NewGeminiProvider eagerly invoked APIKeyFunc; expected lazy init")
	}

	_, err := provider.Generate(context.Background(), TurnRequest{
		Model:    "gemini-helium",
		Messages: []Message{{Role: RoleUser, Text: "What is elen?"}},
	})
	if err == nil || !strings.Contains(err.Error(), "not configured") {
		t.Fatalf("Generate without API key err = %v, want 'not configured'", err)
	}
}

func TestGeminiProviderGenerateWithToolsAndSystemInstruction(t *testing.T) {
	var gotAPIKey, gotPath string
	var gotBody map[string]any

	httpClient := &http.Client{
		Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
			gotAPIKey = r.Header.Get("x-goog-api-key")
			gotPath = r.URL.Path
			raw, _ := io.ReadAll(r.Body)
			_ = json.Unmarshal(raw, &gotBody)

			respJSON := `{
				"candidates": [{
					"content": {
						"role": "model",
						"parts": [
							{"text": "Quenya elen means star."},
							{"functionCall": {"id": "call-1", "name": "local__search_fts", "args": {"query": "elen"}}}
						]
					}
				}]
			}`
			return &http.Response{
				StatusCode: http.StatusOK,
				Header:     http.Header{"Content-Type": []string{"application/json"}},
				Body:       io.NopCloser(strings.NewReader(respJSON)),
			}, nil
		}),
	}

	provider := NewGeminiProvider(GeminiConfig{
		APIKeyFunc: func() (string, error) { return "test-api-key-123", nil },
		HTTPClient: httpClient,
	})

	res, err := provider.Generate(context.Background(), TurnRequest{
		Model:             "gemini-helium",
		SystemInstruction: "You are the Eldamo Lexicon Assistant.",
		Messages:          []Message{{Role: RoleUser, Text: "What does elen mean?"}},
		Tools: []ToolDeclaration{{
			Name:        "local__search_fts",
			Description: "Search local SQLite lexicon",
			ParametersJSONSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"query": map[string]any{"type": "string"},
				},
				"required": []string{"query"},
			},
		}},
	})
	if err != nil {
		t.Fatalf("Generate failed: %v", err)
	}
	if gotAPIKey != "test-api-key-123" {
		t.Errorf("x-goog-api-key = %q, want test-api-key-123", gotAPIKey)
	}
	if !strings.Contains(gotPath, "gemini-helium:generateContent") {
		t.Errorf("request path = %q, want gemini-helium:generateContent", gotPath)
	}
	if gotBody["systemInstruction"] == nil {
		t.Errorf("expected systemInstruction in request body")
	}
	if gotBody["tools"] == nil {
		t.Errorf("expected tools in request body")
	}
	if res.Text != "Quenya elen means star." {
		t.Errorf("res.Text = %q", res.Text)
	}
	if len(res.ToolCalls) != 1 || res.ToolCalls[0].Name != "local__search_fts" {
		t.Fatalf("res.ToolCalls = %+v, want 1 local__search_fts call", res.ToolCalls)
	}
}

func TestGeminiProviderGenerateStream(t *testing.T) {
	httpClient := &http.Client{
		Transport: roundTripFunc(func(_ *http.Request) (*http.Response, error) {
			sse := strings.Join([]string{
				`data: {"candidates":[{"content":{"role":"model","parts":[{"text":"Elen "}]}}]}`,
				``,
				`data: {"candidates":[{"content":{"role":"model","parts":[{"text":"means star."}]}}]}`,
				``,
			}, "\n")
			return &http.Response{
				StatusCode: http.StatusOK,
				Header:     http.Header{"Content-Type": []string{"text/event-stream"}},
				Body:       io.NopCloser(strings.NewReader(sse)),
			}, nil
		}),
	}

	provider := NewGeminiProvider(GeminiConfig{
		APIKeyFunc: func() (string, error) { return "test-stream-key", nil },
		HTTPClient: httpClient,
	})

	var chunks []string
	var gotDone bool
	res, err := provider.GenerateStream(context.Background(), TurnRequest{
		Model:    "gemini-helium",
		Messages: []Message{{Role: RoleUser, Text: "Explain elen"}},
	}, func(c StreamChunk) {
		if c.DeltaText != "" {
			chunks = append(chunks, c.DeltaText)
		}
		if c.Done {
			gotDone = true
		}
	})
	if err != nil {
		t.Fatalf("GenerateStream failed: %v", err)
	}
	if !gotDone {
		t.Errorf("expected Done chunk callback")
	}
	if strings.Join(chunks, "") != "Elen means star." {
		t.Errorf("chunks = %q, want 'Elen means star.'", strings.Join(chunks, ""))
	}
	if res.Text != "Elen means star." {
		t.Errorf("res.Text = %q, want 'Elen means star.'", res.Text)
	}
}

func TestGeminiProviderRebuildsClientOnAPIKeyChange(t *testing.T) {
	currentKey := "key-alpha"
	var seenKeys []string

	httpClient := &http.Client{
		Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
			seenKeys = append(seenKeys, r.Header.Get("x-goog-api-key"))
			return &http.Response{
				StatusCode: http.StatusOK,
				Header:     http.Header{"Content-Type": []string{"application/json"}},
				Body:       io.NopCloser(strings.NewReader(`{"candidates":[{"content":{"role":"model","parts":[{"text":"ok"}]}}]}`)),
			}, nil
		}),
	}

	provider := NewGeminiProvider(GeminiConfig{
		APIKeyFunc: func() (string, error) { return currentKey, nil },
		HTTPClient: httpClient,
	})

	req := TurnRequest{Model: "gemini-helium", Messages: []Message{{Role: RoleUser, Text: "hi"}}}
	if _, err := provider.Generate(context.Background(), req); err != nil {
		t.Fatalf("first Generate failed: %v", err)
	}
	currentKey = "key-beta"
	if _, err := provider.Generate(context.Background(), req); err != nil {
		t.Fatalf("second Generate failed: %v", err)
	}

	if len(seenKeys) != 2 || seenKeys[0] != "key-alpha" || seenKeys[1] != "key-beta" {
		t.Fatalf("seenKeys = %v, want [key-alpha key-beta]", seenKeys)
	}
}

func TestGeminiProviderPreservesThoughtSignatureAcrossToolRound(t *testing.T) {
	// "sig-bytes-123" base64-encoded is "c2lnLWJ5dGVzLTEyMw=="
	const sigB64 = "c2lnLWJ5dGVzLTEyMw=="
	var round2Body string
	callNum := 0

	httpClient := &http.Client{
		Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
			callNum++
			bodyBytes, _ := io.ReadAll(r.Body)
			if callNum == 1 {
				sse := strings.Join([]string{
					`data: {"candidates":[{"content":{"role":"model","parts":[{"text":"Internal reasoning...","thought":true}]}}]}`,
					``,
					`data: {"candidates":[{"content":{"role":"model","parts":[{"functionCall":{"id":"fc-1","name":"local__search_fts","args":{"query":"star"}},"thoughtSignature":"` + sigB64 + `"}]}}]}`,
					``,
					// Trailing empty-data part (as Gemini streaming emits on finish) must be stripped before round 2.
					`data: {"candidates":[{"content":{"role":"model","parts":[{"text":""}]}}]}`,
					``,
				}, "\n")
				return &http.Response{
					StatusCode: http.StatusOK,
					Header:     http.Header{"Content-Type": []string{"text/event-stream"}},
					Body:       io.NopCloser(strings.NewReader(sse)),
				}, nil
			}
			round2Body = string(bodyBytes)
			sse := "data: {\"candidates\":[{\"content\":{\"role\":\"model\",\"parts\":[{\"text\":\"Mae govannen!\"}]}}]}\n\n"
			return &http.Response{
				StatusCode: http.StatusOK,
				Header:     http.Header{"Content-Type": []string{"text/event-stream"}},
				Body:       io.NopCloser(strings.NewReader(sse)),
			}, nil
		}),
	}

	provider := NewGeminiProvider(GeminiConfig{
		APIKeyFunc: func() (string, error) { return "test-key", nil },
		HTTPClient: httpClient,
	})

	reg := NewToolRegistry()
	reg.Register(ToolDeclaration{Name: "local__search_fts", Description: "search"}, func(_ context.Context, _ map[string]any) (map[string]any, []db.WordEntry, error) {
		return map[string]any{"count": 0}, nil, nil
	})

	sess := NewSession()
	text, _, _, err := sess.RunTurn(context.Background(), "t-sig", provider, "gemini-helium", "sys", "what's up", nil, reg, nil)
	if err != nil {
		t.Fatalf("RunTurn failed: %v", err)
	}
	if strings.Contains(text, "Internal reasoning") {
		t.Errorf("internal thought text leaked into visible answer: %q", text)
	}
	if text != "Mae govannen!" {
		t.Errorf("text = %q, want 'Mae govannen!'", text)
	}
	if !strings.Contains(round2Body, sigB64) {
		t.Fatalf("round 2 request dropped thoughtSignature %q; body=%s", sigB64, round2Body)
	}
	var parsedRound2 struct {
		Contents []struct {
			Role  string           `json:"role"`
			Parts []map[string]any `json:"parts"`
		} `json:"contents"`
	}
	if err := json.Unmarshal([]byte(round2Body), &parsedRound2); err != nil {
		t.Fatalf("unmarshal round2Body: %v", err)
	}
	if len(parsedRound2.Contents) < 2 || len(parsedRound2.Contents[1].Parts) != 2 {
		t.Fatalf("expected 2 non-empty model parts in round 2, got %+v", parsedRound2.Contents)
	}
}

func TestGeminiProviderDisableToolCallingSetsModeNone(t *testing.T) {
	var gotBody map[string]any
	httpClient := &http.Client{
		Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
			raw, _ := io.ReadAll(r.Body)
			_ = json.Unmarshal(raw, &gotBody)
			return &http.Response{
				StatusCode: http.StatusOK,
				Header:     http.Header{"Content-Type": []string{"application/json"}},
				Body:       io.NopCloser(strings.NewReader(`{"candidates":[{"content":{"role":"model","parts":[{"text":"Done."}]}}]}`)),
			}, nil
		}),
	}

	provider := NewGeminiProvider(GeminiConfig{
		APIKeyFunc: func() (string, error) { return "test-key", nil },
		HTTPClient: httpClient,
	})

	_, err := provider.Generate(context.Background(), TurnRequest{
		Model:              "gemini-helium",
		Messages:           []Message{{Role: RoleUser, Text: "Summarize"}},
		Tools:              []ToolDeclaration{{Name: "local__search_fts", Description: "search"}},
		DisableToolCalling: true,
	})
	if err != nil {
		t.Fatalf("Generate failed: %v", err)
	}
	if gotBody["tools"] == nil {
		t.Fatalf("expected tools preserved in body when DisableToolCalling=true")
	}
	tc, _ := gotBody["toolConfig"].(map[string]any)
	fcc, _ := tc["functionCallingConfig"].(map[string]any)
	if fcc["mode"] != "NONE" {
		t.Fatalf("toolConfig.functionCallingConfig.mode = %v, want NONE (body=%v)", fcc["mode"], gotBody)
	}
}
