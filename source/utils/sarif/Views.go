package sarif

import "strings"

func Views(document Document, sandbox string) ([]View, int) {

	result := make([]View, 0)
	invalid := 0

	for _, run := range document.Runs {

		for _, entry := range run.Results {

			rule := RuleForResult(entry, run.Tool.Driver.Rules)

			if entry.Message.Text == "" && entry.Message.Markdown == "" && rule.ID == "" && rule.Name == "" {

				invalid++
				continue

			}

			message := strings.TrimSpace(entry.Message.Text)

			if message == "" {
				message = strings.TrimSpace(entry.Message.Markdown)
			}

			level := strings.TrimSpace(entry.Level)

			if level == "" {
				level = strings.TrimSpace(rule.DefaultConfiguration.Level)
			}

			severity, cvss := ResultSeverity(entry, rule)
			endpoint := ResultEndpoint(entry, sandbox)

			tags := append([]string{}, entry.Properties.Tags...)
			tags = append(tags, rule.Properties.Tags...)

			result = append(result, View{
				RuleID:       rule.ID,
				ToolName:     run.Tool.Driver.Name,
				Level:        level,
				Message:      message,
				Title:        ResultTitle(entry, rule),
				Severity:     severity,
				CVSS:         cvss,
				CWE:          ResultCWE(entry, rule),
				VulnClass:    ResultVulnClass(entry, rule, run.Tool.Driver.Name),
				Endpoint:     endpoint,
				Parameter:    ResultParameter(entry, rule),
				Tags:         tags,
				Fingerprint:  ResultFingerprint(entry),
				Reproduction: ResultReproduction(entry, rule, endpoint),
				Impact:       ResultImpact(entry, rule),
				Evidence:     ResultEvidence(entry, rule, run.Tool.Driver.Name, endpoint),
			})

		}

	}

	return result, invalid

}
