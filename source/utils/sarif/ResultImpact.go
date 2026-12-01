package sarif

import "strings"

func ResultImpact(result Result, rule Rule) string {

	impact := strings.TrimSpace(rule.FullDescription.Text)

	if impact == "" {
		impact = strings.TrimSpace(rule.Help.Text)
	}

	if impact == "" {
		impact = strings.TrimSpace(result.Message.Text)
	}

	return limitText(impact, maxText)

}
