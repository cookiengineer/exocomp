package agents

import "testing"

func TestParseSummaryOutputPrefersQuitReport(t *testing.T) {

	output := `types.ContextUsage:{"length":1,"tokens":1}
schemas.Message:{"role":"assistant","content":"intermediate answer"}
schemas.Message:{"role":"tool","content":"agents.Quit: Work Report\nFinal summary."}
types.ContextUsage:{"length":1,"tokens":2}`

	summary, err := parseSummaryOutput(output)

	if err != nil {
		t.Fatalf("Expected summary, got %s", err)
	}

	if summary != "Final summary." {
		t.Errorf("Expected %q, got %q", "Final summary.", summary)
	}

}

func TestParseSummaryOutputFallsBackToAssistant(t *testing.T) {

	output := `schemas.Message:{"role":"assistant","content":"A concise summary."}`

	summary, err := parseSummaryOutput(output)

	if err != nil {
		t.Fatalf("Expected summary, got %s", err)
	}

	if summary != "A concise summary." {
		t.Errorf("Expected %q, got %q", "A concise summary.", summary)
	}

}
