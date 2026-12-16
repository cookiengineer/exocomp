package compaction

import "exocomp/schemas"
import "strings"
import "testing"

func TestSplitCompactionBoundaryKeepsRecentTail(t *testing.T) {

	messages := []*schemas.Message{
		{Role: "user", Content: strings.Repeat("a", 400)},
		{Role: "assistant", Content: strings.Repeat("b", 400)},
		{Role: "user", Content: "latest"},
	}

	cut := SplitCompactionBoundary(messages, 10)

	if cut != 2 {
		t.Errorf("Expected two older messages compacted, got cut %d", cut)
	}

}

func TestSplitCompactionBoundaryDoesNotOrphanToolResult(t *testing.T) {

	messages := []*schemas.Message{
		{Role: "user", Content: "task"},
		{
			Role:    "assistant",
			Content: strings.Repeat("x", 100),
			ToolCalls: []schemas.ToolCall{{
				ID:   "call_1",
				Type: "function",
				Function: schemas.ToolCallFunction{
					Name: "files.Read",
				},
			}},
		},
		{Role: "tool", ToolCallID: "call_1", Content: strings.Repeat("y", 400)},
	}

	cut := SplitCompactionBoundary(messages, 5)

	if cut > 1 {
		t.Errorf("Expected assistant tool call included with its tool result, got cut %d", cut)
	}

	if cut == 2 {
		t.Errorf("Tail must not start with an orphan tool result")
	}

}

func TestSplitCompactionBoundarySummarizesAllWhenKeepZero(t *testing.T) {

	messages := []*schemas.Message{{Role: "user", Content: "hello"}}

	if cut := SplitCompactionBoundary(messages, 0); cut != 1 {
		t.Errorf("Expected cut 1, got %d", cut)
	}

}
