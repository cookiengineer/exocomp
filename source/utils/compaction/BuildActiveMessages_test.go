package compaction

import "exocomp/schemas"
import "exocomp/types"
import "strings"
import "testing"

func TestBuildActiveMessagesKeepsSystemAndRecentTail(t *testing.T) {

	messages := []*schemas.Message{
		{Role: "system", Content: "system prompt"},
		{Role: "user", Content: "old request"},
		{Role: "assistant", Content: "old answer"},
		{Role: "user", Content: "recent request"},
	}

	state := &types.CompactionState{
		Summary:         "## Objective\n- old work",
		SummarizedCount: 2,
	}

	active := BuildActiveMessages(messages, state)

	if len(active) != 3 {
		t.Fatalf("Expected system, checkpoint and tail, got %d", len(active))
	}

	if active[0].Content != "system prompt" {
		t.Errorf("Expected system prompt first")
	}

	if active[1].Role != "system" || strings.Contains(active[1].Content, "old work") == false {
		t.Errorf("Expected synthetic checkpoint, got %#v", active[1])
	}

	if active[2].Content != "recent request" {
		t.Errorf("Expected recent tail, got %s", active[2].Content)
	}

}

func TestBuildActiveMessagesClampsSummarizedCount(t *testing.T) {

	messages := []*schemas.Message{
		{Role: "system", Content: "system"},
		{Role: "user", Content: "only message"},
	}

	state := &types.CompactionState{Summary: "summary", SummarizedCount: 99}
	active := BuildActiveMessages(messages, state)

	if len(active) != 2 {
		t.Fatalf("Expected system and checkpoint only, got %d", len(active))
	}

}
