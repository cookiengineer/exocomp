package sarif

import "strings"

func ResultTitle(result Result, rule Rule) string {

	title := strings.TrimSpace(rule.ShortDescription.Text)

	if title == "" {
		title = strings.TrimSpace(rule.Name)
	}

	if title == "" {
		title = strings.TrimSpace(result.Message.Text)
	}

	if title == "" {
		title = strings.TrimSpace(result.Message.Markdown)
	}

	if title == "" {
		title = strings.TrimSpace(result.RuleID)
	}

	if title == "" {
		title = "SARIF finding"
	}

	return limitText(title, maxTitle)

}
