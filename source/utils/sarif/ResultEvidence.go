package sarif

import "strings"

func ResultEvidence(result Result, rule Rule, tool_name string, endpoint string) string {

	rule_id := strings.TrimSpace(rule.ID)

	if rule_id == "" {
		rule_id = strings.TrimSpace(result.RuleID)
	}

	message := strings.TrimSpace(result.Message.Text)

	if message == "" {
		message = strings.TrimSpace(result.Message.Markdown)
	}

	lines := []string{
		"tool: " + strings.TrimSpace(tool_name),
		"rule: " + rule_id,
		"level: " + strings.TrimSpace(result.Level),
		"message: " + message,
		"location: " + endpoint,
	}

	tags := append([]string{}, result.Properties.Tags...)
	tags = append(tags, rule.Properties.Tags...)

	if len(tags) > 0 {
		lines = append(lines, "tags: "+strings.Join(tags, ", "))
	}

	if len(result.CodeFlows) > 0 {
		lines = append(lines, "code_flows: present")
	}

	return limitText(strings.Join(lines, "\n"), maxEvidence)

}
