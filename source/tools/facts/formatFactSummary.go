package facts

import "exocomp/types"
import "fmt"
import "strings"

func formatFactSummary(fact types.Fact) string {

	flags := []string{string(fact.Kind), string(fact.Confidence)}

	if fact.ConfirmedAt.IsZero() == false {
		flags = append(flags, "confirmed")
	}

	if len(fact.AssetIDs) > 0 {
		flags = append(flags, "assets: "+strings.Join(fact.AssetIDs, ","))
	}

	if len(fact.FindingIDs) > 0 {
		flags = append(flags, "findings: "+strings.Join(fact.FindingIDs, ","))
	}

	line := fmt.Sprintf("- \"%s\" [%s] %s", fact.ID, strings.Join(flags, ", "), fact.Summary)

	if fact.Source != "" {
		line = line + fmt.Sprintf(" (source: %s)", fact.Source)
	}

	return line

}
