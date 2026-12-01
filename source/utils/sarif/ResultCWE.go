package sarif

import "regexp"

func ResultCWE(result Result, rule Rule) string {

	pattern := regexp.MustCompile(`(?i)cwe[-_/ ]?0*([0-9]+)`)
	tags := append([]string{}, result.Properties.Tags...)
	tags = append(tags, rule.Properties.Tags...)

	for _, tag := range tags {

		if match := pattern.FindStringSubmatch(tag); len(match) == 2 {
			return limitText("CWE-"+match[1], maxIdentifier)
		}

	}

	if match := pattern.FindStringSubmatch(result.Message.Text); len(match) == 2 {
		return limitText("CWE-"+match[1], maxIdentifier)
	} else {
		return ""
	}

}
