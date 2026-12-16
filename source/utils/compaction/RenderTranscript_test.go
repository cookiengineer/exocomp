package compaction

import "exocomp/schemas"
import "encoding/json"
import "strings"
import "testing"

func TestRenderTranscriptPreservesToolCallsAndMultilineResults(t *testing.T) {

	messages := []*schemas.Message{
		{Role: "system", Content: "system prompt must not be summarized"},
		{Role: "user", Content: "inspect the package"},
		{
			Role:    "assistant",
			Content: "reading files",
			ToolCalls: []schemas.ToolCall{{
				ID:   "call_1",
				Type: "function",
				Function: schemas.ToolCallFunction{
					Name:         "files.Read",
					ArgumentsRaw: json.RawMessage(`{"path":"./main.go"}`),
				},
			}},
		},
		{Role: "tool", ToolName: "files.Read", ToolCallID: "call_1", Content: "line one\nline two\nline three"},
	}

	rendered := RenderTranscript(messages, 0)

	if strings.Contains(rendered, "system prompt must not be summarized") == true {
		t.Errorf("Expected system prompt to be excluded")
	}

	if strings.Contains(rendered, "files.Read {\"path\":\"./main.go\"}") == false {
		t.Errorf("Expected tool name and arguments, got %s", rendered)
	}

	if strings.Contains(rendered, "line one\nline two\nline three") == false {
		t.Errorf("Expected multiline tool output to be preserved, got %s", rendered)
	}

}

func TestRenderTranscriptTruncatesLongMessages(t *testing.T) {

	messages := []*schemas.Message{{
		Role:     "tool",
		ToolName: "files.Read",
		Content:  strings.Repeat("a", 100),
	}}

	rendered := RenderTranscript(messages, 20)

	if strings.Contains(rendered, "[truncated]") == false {
		t.Errorf("Expected truncation marker, got %s", rendered)
	}

	if len(rendered) > 120 {
		t.Errorf("Expected short truncated output, got %d chars", len(rendered))
	}

}
