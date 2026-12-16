package tokens

import "strings"

func EstimateTokens(text string) int {

	if text != "" {

		trimmed := strings.TrimSpace(text)
		result := int(float64(len(trimmed)) / 4.0)

		if result > 0 {
			return result
		} else {
			return 1
		}

	} else {
		return 0
	}

}
