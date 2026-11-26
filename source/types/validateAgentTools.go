package types

import "strings"

func validateAgentTools(values []string) bool {

	seen := make(map[string]bool, len(values))

	for _, value := range values {

		if value == "" || value != strings.TrimSpace(value) || isValidAgentToolName(value) == false {
			return false
		} else if seen[value] == true {
			return false
		} else {
			seen[value] = true
		}

	}

	return true

}
