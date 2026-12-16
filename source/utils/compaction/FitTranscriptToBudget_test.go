package compaction

import "exocomp/schemas"
import "strings"
import "testing"

func TestFitTranscriptToBudgetIncludesPreviousSummaryAndOmitsOldMessages(t *testing.T) {

	messages := make([]*schemas.Message, 0)

	for index := 0; index < 10; index++ {
		messages = append(messages, &schemas.Message{
			Role:    "user",
			Content: strings.Repeat("old", 300),
		})
	}

	messages = append(messages, &schemas.Message{Role: "user", Content: "latest request"})

	prompt := FitTranscriptToBudget("previous summary", messages, 600)

	if strings.Contains(prompt, "previous summary") == false {
		t.Errorf("Expected previous summary in prompt")
	}

	if strings.Contains(prompt, "latest request") == false {
		t.Errorf("Expected newest message in prompt")
	}

	if strings.Contains(prompt, "[older messages omitted:") == false {
		t.Errorf("Expected omission marker, got %s", prompt)
	}

}

func TestFitTranscriptToBudgetKeepsShortTranscript(t *testing.T) {

	prompt := FitTranscriptToBudget("", []*schemas.Message{
		{Role: "user", Content: "short"},
		{Role: "assistant", Content: "answer"},
	}, 4000)

	if strings.Contains(prompt, "short") == false || strings.Contains(prompt, "answer") == false {
		t.Errorf("Expected transcript content, got %s", prompt)
	}

}
