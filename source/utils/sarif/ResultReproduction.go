package sarif

import "fmt"
import "strings"

func ResultReproduction(result Result, rule Rule, endpoint string) string {

	rule_id := strings.TrimSpace(rule.ID)

	if rule_id == "" {
		rule_id = strings.TrimSpace(result.RuleID)
	}

	if rule_id == "" {
		rule_id = "unknown-rule"
	}

	return limitText(fmt.Sprintf("Review SARIF result %s at %s and re-run the scanner to reproduce.", rule_id, endpoint), maxText)

}
