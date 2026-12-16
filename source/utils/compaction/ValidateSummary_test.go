package compaction

import "strings"
import "testing"

const validSummary = `## Objective
- Finish the migration.

## Requirements
- Preserve compatibility.

## Decisions
- Use the existing config path.

## Work State
### Completed
- Added checkpoint state.
### Active
- Wire compaction into the request loop.
### Blocked
- (none)

## Next Move
1. Add tests.

## Relevant Files
- ` + "`source/engine/Session.go`" + `: request loop.

## Important Context
- (none)`

func TestValidateSummaryAcceptsTemplate(t *testing.T) {

	if err := ValidateSummary(validSummary); err != nil {
		t.Errorf("Expected valid summary, got %v", err)
	}

}

func TestValidateSummaryRejectsMissingHeadings(t *testing.T) {

	if err := ValidateSummary("## Objective\n- work"); err == nil {
		t.Errorf("Expected missing heading error")
	}

}

func TestValidateSummaryRejectsEmptyObjective(t *testing.T) {

	invalid := strings.Replace(validSummary, "- Finish the migration.", "-", 1)

	if err := ValidateSummary(invalid); err == nil {
		t.Errorf("Expected empty objective error")
	}

}

func TestNormalizeSummaryStripsMarkdownFence(t *testing.T) {

	normalized := NormalizeSummary("```markdown\n" + validSummary + "\n```")

	if normalized != validSummary {
		t.Errorf("Expected normalized summary, got %q", normalized)
	}

}
