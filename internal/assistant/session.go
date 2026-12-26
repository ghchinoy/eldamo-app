package assistant

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"

	"eldamo-app/internal/db"
)

const (
	MaxToolRounds      = 5
	maxSessionMessages = 24
)

// StreamEventType identifies an assistant streaming lifecycle event.
type StreamEventType string

const (
	EventDelta     StreamEventType = "delta"
	EventToolStart StreamEventType = "tool_start"
	EventToolDone  StreamEventType = "tool_done"
	EventDone      StreamEventType = "done"
	EventCancelled StreamEventType = "cancelled"
	EventError     StreamEventType = "error"
)

// StreamEvent is emitted during a streaming assistant turn.
type StreamEvent struct {
	TurnID    string          `json:"turn_id"`
	Type      StreamEventType `json:"type"`
	Delta     string          `json:"delta,omitempty"`
	Text      string          `json:"text,omitempty"`
	ToolName  string          `json:"tool_name,omitempty"`
	ToolsUsed []string        `json:"tools_used,omitempty"`
	Citations []db.WordEntry  `json:"citations,omitempty"`
	Error     string          `json:"error,omitempty"`
}

// Session manages multi-turn conversation history and active turn cancellation.
type Session struct {
	mu           sync.Mutex
	history      []Message
	activeCancel context.CancelFunc
}

// NewSession creates an empty multi-turn assistant session.
func NewSession() *Session {
	return &Session{}
}

// HistoryLen returns the number of stored messages in the session.
func (s *Session) HistoryLen() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.history)
}

// Cancel aborts the currently streaming assistant turn, if any.
func (s *Session) Cancel() {
	s.mu.Lock()
	cancel := s.activeCancel
	s.mu.Unlock()
	if cancel != nil {
		cancel()
	}
}

// Reset cancels any active turn and clears the conversation history.
func (s *Session) Reset() {
	s.mu.Lock()
	cancel := s.activeCancel
	s.activeCancel = nil
	s.history = nil
	s.mu.Unlock()
	if cancel != nil {
		cancel()
	}
}

// RunTurn executes a multi-turn streaming assistant turn with optional tool calling.
// It returns the final text, deduplicated citations, list of tools invoked, and any error.
func (s *Session) RunTurn(
	parentCtx context.Context,
	turnID string,
	provider Provider,
	model string,
	systemInstruction string,
	userPrompt string,
	initialCitations []db.WordEntry,
	registry *ToolRegistry,
	onEvent func(StreamEvent),
) (string, []db.WordEntry, []string, error) {
	if provider == nil {
		return "", initialCitations, nil, fmt.Errorf("assistant provider not configured")
	}

	turnCtx, cancel := context.WithCancel(parentCtx)

	s.mu.Lock()
	if s.activeCancel != nil {
		s.activeCancel()
	}
	s.activeCancel = cancel
	workingHistory := make([]Message, len(s.history), len(s.history)+6)
	copy(workingHistory, s.history)
	s.mu.Unlock()

	defer func() {
		cancel()
		s.mu.Lock()
		s.activeCancel = nil
		s.mu.Unlock()
	}()

	workingHistory = append(workingHistory, Message{
		Role: RoleUser,
		Text: userPrompt,
	})

	citations := make([]db.WordEntry, 0, len(initialCitations)+8)
	seenCitations := make(map[int64]bool, len(initialCitations)+8)
	addCitations := func(entries []db.WordEntry) {
		for _, e := range entries {
			if e.PageID == 0 || seenCitations[e.PageID] {
				continue
			}
			seenCitations[e.PageID] = true
			citations = append(citations, e)
		}
	}
	addCitations(initialCitations)

	var toolsUsed []string
	seenTools := make(map[string]bool)
	recordTool := func(name string) {
		if !seenTools[name] {
			seenTools[name] = true
			toolsUsed = append(toolsUsed, name)
		}
	}

	var accumulatedText strings.Builder
	var toolDecls []ToolDeclaration
	if registry != nil {
		toolDecls = registry.Declarations()
	}

	for round := 0; round <= MaxToolRounds; round++ {
		if err := turnCtx.Err(); err != nil {
			partial := accumulatedText.String()
			if onEvent != nil {
				onEvent(StreamEvent{
					TurnID:    turnID,
					Type:      EventCancelled,
					Text:      partial,
					ToolsUsed: toolsUsed,
					Citations: citations,
				})
			}
			return partial, citations, toolsUsed, err
		}

		// On the final safety round after MaxToolRounds, keep tool schemas declared
		// for prior functionCall/functionResponse turns in history, but explicitly
		// forbid further tool calls (FunctionCallingConfigModeNone) so the model
		// synthesizes a grounded natural-language answer.
		disableTools := round == MaxToolRounds

		var roundText strings.Builder
		resp, err := provider.GenerateStream(turnCtx, TurnRequest{
			Model:              model,
			SystemInstruction:  systemInstruction,
			Messages:           workingHistory,
			Tools:              toolDecls,
			DisableToolCalling: disableTools,
		}, func(chunk StreamChunk) {
			if chunk.DeltaText != "" {
				roundText.WriteString(chunk.DeltaText)
				accumulatedText.WriteString(chunk.DeltaText)
				if onEvent != nil {
					onEvent(StreamEvent{
						TurnID: turnID,
						Type:   EventDelta,
						Delta:  chunk.DeltaText,
					})
				}
			}
		})
		if err != nil {
			if errors.Is(err, context.Canceled) || turnCtx.Err() == context.Canceled {
				partial := accumulatedText.String()
				if onEvent != nil {
					onEvent(StreamEvent{
						TurnID:    turnID,
						Type:      EventCancelled,
						Text:      partial,
						ToolsUsed: toolsUsed,
						Citations: citations,
					})
				}
				return partial, citations, toolsUsed, context.Canceled
			}
			return accumulatedText.String(), citations, toolsUsed, err
		}

		// If the model requested tool calls and we have rounds remaining, execute them.
		if len(resp.ToolCalls) > 0 && registry != nil && round < MaxToolRounds {
			workingHistory = append(workingHistory, Message{
				Role:          RoleModel,
				Text:          resp.Text,
				ToolCalls:     resp.ToolCalls,
				ProviderParts: resp.ProviderParts,
			})

			results := make([]ToolResult, 0, len(resp.ToolCalls))
			for _, tc := range resp.ToolCalls {
				if err := turnCtx.Err(); err != nil {
					partial := accumulatedText.String()
					if onEvent != nil {
						onEvent(StreamEvent{
							TurnID:    turnID,
							Type:      EventCancelled,
							Text:      partial,
							ToolsUsed: toolsUsed,
							Citations: citations,
						})
					}
					return partial, citations, toolsUsed, err
				}

				recordTool(tc.Name)
				if onEvent != nil {
					onEvent(StreamEvent{
						TurnID:   turnID,
						Type:     EventToolStart,
						ToolName: tc.Name,
					})
				}

				toolOut, toolCits, _ := registry.Execute(turnCtx, tc)
				addCitations(toolCits)
				results = append(results, ToolResult{
					ID:       tc.ID,
					Name:     tc.Name,
					Response: toolOut,
				})

				if onEvent != nil {
					onEvent(StreamEvent{
						TurnID:   turnID,
						Type:     EventToolDone,
						ToolName: tc.Name,
					})
				}
			}

			workingHistory = append(workingHistory, Message{
				Role:        RoleTool,
				ToolResults: results,
			})
			continue
		}

		finalText := accumulatedText.String()
		if finalText == "" {
			finalText = resp.Text
		}
		if strings.TrimSpace(finalText) == "" {
			return "", citations, toolsUsed, fmt.Errorf("model returned no final text after %d tool rounds", round)
		}

		// Commit only the clean user/model pair into persisted multi-turn history
		// (keeping context concise and bounded across long sessions).
		s.mu.Lock()
		s.history = append(s.history,
			Message{Role: RoleUser, Text: userPrompt},
			Message{Role: RoleModel, Text: finalText},
		)
		if len(s.history) > maxSessionMessages {
			s.history = s.history[len(s.history)-maxSessionMessages:]
		}
		s.mu.Unlock()

		if onEvent != nil {
			onEvent(StreamEvent{
				TurnID:    turnID,
				Type:      EventDone,
				Text:      finalText,
				ToolsUsed: toolsUsed,
				Citations: citations,
			})
		}
		return finalText, citations, toolsUsed, nil
	}

	return accumulatedText.String(), citations, toolsUsed, fmt.Errorf("exceeded maximum tool rounds (%d)", MaxToolRounds)
}
