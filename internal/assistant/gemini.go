package assistant

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"sync"

	"google.golang.org/genai"
)

// GeminiConfig configures the lazy Google GenAI GeminiProvider.
type GeminiConfig struct {
	// APIKeyFunc resolves the current user-configured Gemini API key on demand.
	// Returning an empty string or error keeps the provider strictly offline.
	APIKeyFunc func() (string, error)
	// HTTPClient is optional; when nil, the SDK uses its default client.
	HTTPClient *http.Client
	// BaseURL is optional; primarily useful for tests or custom endpoints.
	BaseURL string
}

// GeminiProvider implements Provider backed by google.golang.org/genai.
// Client creation is strictly lazy: no goroutines or network connections are
// created until Generate or GenerateStream is explicitly invoked.
type GeminiProvider struct {
	cfg       GeminiConfig
	mu        sync.Mutex
	client    *genai.Client
	cachedKey string
}

// NewGeminiProvider creates a lazy GeminiProvider with zero startup side effects.
func NewGeminiProvider(cfg GeminiConfig) *GeminiProvider {
	return &GeminiProvider{cfg: cfg}
}

func (p *GeminiProvider) getClient(ctx context.Context) (*genai.Client, error) {
	if p.cfg.APIKeyFunc == nil {
		return nil, fmt.Errorf("gemini API key provider not configured")
	}
	apiKey, err := p.cfg.APIKeyFunc()
	if err != nil {
		return nil, fmt.Errorf("read gemini API key: %w", err)
	}
	apiKey = strings.TrimSpace(apiKey)
	if apiKey == "" {
		return nil, fmt.Errorf("gemini API key not configured")
	}

	p.mu.Lock()
	defer p.mu.Unlock()
	if p.client != nil && p.cachedKey == apiKey {
		return p.client, nil
	}

	clientCfg := &genai.ClientConfig{
		APIKey:     apiKey,
		Backend:    genai.BackendGeminiAPI,
		HTTPClient: p.cfg.HTTPClient,
	}
	if p.cfg.BaseURL != "" {
		clientCfg.HTTPOptions = genai.HTTPOptions{BaseURL: p.cfg.BaseURL}
	}

	client, err := genai.NewClient(ctx, clientCfg)
	if err != nil {
		return nil, fmt.Errorf("initialize genai client: %w", err)
	}
	p.client = client
	p.cachedKey = apiKey
	return client, nil
}

func hasPartData(part *genai.Part) bool {
	if part == nil {
		return false
	}
	return part.Text != "" ||
		part.FunctionCall != nil ||
		part.FunctionResponse != nil ||
		part.InlineData != nil ||
		part.FileData != nil ||
		part.ExecutableCode != nil ||
		part.CodeExecutionResult != nil
}

func buildGenAIContents(messages []Message) []*genai.Content {
	contents := make([]*genai.Content, 0, len(messages))
	for _, msg := range messages {
		role := genai.RoleUser
		if msg.Role == RoleModel {
			role = genai.RoleModel
		}
		if rawParts, ok := msg.ProviderParts.([]*genai.Part); ok && len(rawParts) > 0 {
			validParts := make([]*genai.Part, 0, len(rawParts))
			for _, p := range rawParts {
				if hasPartData(p) {
					validParts = append(validParts, p)
				}
			}
			if len(validParts) > 0 {
				contents = append(contents, &genai.Content{
					Role:  role,
					Parts: validParts,
				})
				continue
			}
		}
		var parts []*genai.Part
		if msg.Text != "" {
			parts = append(parts, genai.NewPartFromText(msg.Text))
		}
		for _, tc := range msg.ToolCalls {
			parts = append(parts, &genai.Part{
				FunctionCall: &genai.FunctionCall{
					ID:   tc.ID,
					Name: tc.Name,
					Args: tc.Args,
				},
				ThoughtSignature: tc.ThoughtSignature,
			})
		}
		for _, tr := range msg.ToolResults {
			parts = append(parts, &genai.Part{
				FunctionResponse: &genai.FunctionResponse{
					ID:       tr.ID,
					Name:     tr.Name,
					Response: tr.Response,
				},
			})
		}
		if len(parts) == 0 {
			continue
		}
		contents = append(contents, &genai.Content{
			Role:  role,
			Parts: parts,
		})
	}
	return contents
}

func buildGenAIConfig(req TurnRequest) *genai.GenerateContentConfig {
	cfg := &genai.GenerateContentConfig{
		Temperature: req.Temperature,
	}
	if strings.TrimSpace(req.SystemInstruction) != "" {
		cfg.SystemInstruction = genai.NewContentFromText(req.SystemInstruction, genai.RoleUser)
	}
	if len(req.Tools) > 0 {
		decls := make([]*genai.FunctionDeclaration, 0, len(req.Tools))
		for _, t := range req.Tools {
			decls = append(decls, &genai.FunctionDeclaration{
				Name:                 t.Name,
				Description:          t.Description,
				ParametersJsonSchema: t.ParametersJSONSchema,
			})
		}
		cfg.Tools = []*genai.Tool{{FunctionDeclarations: decls}}
		if req.DisableToolCalling {
			cfg.ToolConfig = &genai.ToolConfig{
				FunctionCallingConfig: &genai.FunctionCallingConfig{
					Mode: genai.FunctionCallingConfigModeNone,
				},
			}
		}
	}
	return cfg
}

func extractResponseParts(resp *genai.GenerateContentResponse) (string, []ToolCall, []*genai.Part) {
	if resp == nil || len(resp.Candidates) == 0 {
		return "", nil, nil
	}
	var text strings.Builder
	var calls []ToolCall
	var rawParts []*genai.Part
	cand := resp.Candidates[0]
	if cand == nil || cand.Content == nil {
		return "", nil, nil
	}
	for _, part := range cand.Content.Parts {
		if part == nil {
			continue
		}
		if hasPartData(part) {
			rawParts = append(rawParts, part)
		}
		if part.Text != "" && !part.Thought {
			text.WriteString(part.Text)
		}
		if part.FunctionCall != nil {
			calls = append(calls, ToolCall{
				ID:               part.FunctionCall.ID,
				Name:             part.FunctionCall.Name,
				Args:             part.FunctionCall.Args,
				ThoughtSignature: part.ThoughtSignature,
			})
		}
	}
	return text.String(), calls, rawParts
}

// Generate performs a non-streaming Gemini generation call.
func (p *GeminiProvider) Generate(ctx context.Context, req TurnRequest) (*TurnResponse, error) {
	if strings.TrimSpace(req.Model) == "" {
		return nil, fmt.Errorf("gemini model is required")
	}
	client, err := p.getClient(ctx)
	if err != nil {
		return nil, err
	}

	resp, err := client.Models.GenerateContent(ctx, req.Model, buildGenAIContents(req.Messages), buildGenAIConfig(req))
	if err != nil {
		return nil, err
	}
	text, calls, rawParts := extractResponseParts(resp)
	if text == "" && len(calls) == 0 {
		return nil, fmt.Errorf("model returned empty response")
	}
	return &TurnResponse{
		Text:          text,
		ToolCalls:     calls,
		ProviderParts: rawParts,
	}, nil
}

// GenerateStream streams token deltas via onChunk and returns the aggregated TurnResponse.
func (p *GeminiProvider) GenerateStream(ctx context.Context, req TurnRequest, onChunk func(StreamChunk)) (*TurnResponse, error) {
	if strings.TrimSpace(req.Model) == "" {
		return nil, fmt.Errorf("gemini model is required")
	}
	client, err := p.getClient(ctx)
	if err != nil {
		return nil, err
	}

	var fullText strings.Builder
	var allCalls []ToolCall
	var allRawParts []*genai.Part

	for resp, err := range client.Models.GenerateContentStream(ctx, req.Model, buildGenAIContents(req.Messages), buildGenAIConfig(req)) {
		if err != nil {
			return nil, err
		}
		delta, calls, rawParts := extractResponseParts(resp)
		if len(rawParts) > 0 {
			allRawParts = append(allRawParts, rawParts...)
		}
		if delta != "" {
			fullText.WriteString(delta)
			if onChunk != nil {
				onChunk(StreamChunk{DeltaText: delta})
			}
		}
		if len(calls) > 0 {
			allCalls = append(allCalls, calls...)
		}
	}

	if onChunk != nil {
		onChunk(StreamChunk{Done: true})
	}
	if fullText.Len() == 0 && len(allCalls) == 0 {
		return nil, fmt.Errorf("model stream returned empty response")
	}
	return &TurnResponse{
		Text:          fullText.String(),
		ToolCalls:     allCalls,
		ProviderParts: allRawParts,
	}, nil
}
