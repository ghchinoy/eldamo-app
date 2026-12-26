package assistant

import "context"

// Role identifies the speaker of a conversation message.
type Role string

const (
	RoleUser  Role = "user"
	RoleModel Role = "model"
	RoleTool  Role = "tool"
)

// ToolDeclaration describes a function tool exposed to the model using JSON Schema.
type ToolDeclaration struct {
	Name                 string
	Description          string
	ParametersJSONSchema any
}

// ToolCall represents a function call requested by the model.
type ToolCall struct {
	ID               string
	Name             string
	Args             map[string]any
	ThoughtSignature []byte
}

// ToolResult carries the output of a local or MCP tool execution back to the model.
type ToolResult struct {
	ID       string
	Name     string
	Response map[string]any
}

// Message is a single turn item in a multi-turn assistant conversation.
type Message struct {
	Role          Role
	Text          string
	ToolCalls     []ToolCall
	ToolResults   []ToolResult
	ProviderParts any // Optional provider-native parts (e.g., []*genai.Part) preserved verbatim for tool/thought signatures.
}

// TurnRequest configures a single generation call against a Provider.
type TurnRequest struct {
	Model              string
	SystemInstruction  string
	Messages           []Message
	Tools              []ToolDeclaration
	DisableToolCalling bool
	Temperature        *float32
}

// StreamChunk represents an incremental token delta emitted during streaming generation.
type StreamChunk struct {
	DeltaText string
	Done      bool
}

// TurnResponse is the final aggregated output of a Provider generation call.
type TurnResponse struct {
	Text          string
	ToolCalls     []ToolCall
	ProviderParts any // Optional provider-native parts preserved verbatim for multi-round tool calls.
}

// Provider abstracts LLM text/tool generation so Eldamo Desktop can support
// Gemini today and optional local/other providers later without coupling app code.
type Provider interface {
	Generate(ctx context.Context, req TurnRequest) (*TurnResponse, error)
	GenerateStream(ctx context.Context, req TurnRequest, onChunk func(StreamChunk)) (*TurnResponse, error)
}
