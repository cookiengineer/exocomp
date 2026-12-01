package sarif

import "strconv"
import "strings"

func ResultSeverity(result Result, rule Rule) (string, float64) {

	if score, err := strconv.ParseFloat(strings.TrimSpace(result.Properties.SecuritySeverity), 64); err == nil && score > 0 && score <= 10 {
		return severityForScore(score), score
	} else if score, err := strconv.ParseFloat(strings.TrimSpace(rule.Properties.SecuritySeverity), 64); err == nil && score > 0 && score <= 10 {
		return severityForScore(score), score
	}

	level := strings.ToLower(strings.TrimSpace(result.Level))

	if level == "" {
		level = strings.ToLower(strings.TrimSpace(rule.DefaultConfiguration.Level))
	}

	switch level {

	case "error":
		return "high", 0

	case "warning":
		return "medium", 0

	case "note":
		return "low", 0

	case "none":
		return "info", 0

	default:
		return "medium", 0

	}

}
