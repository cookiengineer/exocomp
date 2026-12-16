package compaction

import "strings"

func NormalizeSummary(input string) string {

	result := strings.TrimSpace(input)

	if strings.HasPrefix(result, "```") == true {

		if newline := strings.Index(result, "\n"); newline >= 0 {
			result = result[newline+1:]
		}

		if strings.HasSuffix(strings.TrimSpace(result), "```") == true {

			result = strings.TrimSpace(result)
			result = strings.TrimSuffix(result, "```")

		}

	}

	return strings.TrimSpace(result)

}
