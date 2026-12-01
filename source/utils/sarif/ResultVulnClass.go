package sarif

import "regexp"
import "strings"

func ResultVulnClass(result Result, rule Rule, tool_name string) string {

	pattern := regexp.MustCompile(`(?i)cwe[-_/ ]?0*([0-9]+)`)
	tags := append([]string{}, result.Properties.Tags...)
	tags = append(tags, rule.Properties.Tags...)

	for _, tag := range tags {

		match := pattern.FindStringSubmatch(tag)

		if len(match) == 2 {

			switch match[1] {

			case "79":
				return "xss"

			case "89":
				return "sqli"

			case "78":
				return "command_injection"

			case "918":
				return "ssrf"

			case "611":
				return "xxe"

			case "502":
				return "deserialization"

			case "639":
				return "idor"

			case "352":
				return "csrf"

			case "798":
				return "hardcoded_secret"

			}

		}

	}

	rule_id := strings.TrimSpace(rule.ID)

	if rule_id == "" {
		rule_id = strings.TrimSpace(result.RuleID)
	}

	if rule_id == "" {
		rule_id = strings.TrimSpace(tool_name)
	}

	return limitText(NormalizeVulnClass(rule_id), maxIdentifier)

}
