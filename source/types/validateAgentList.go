package types

import "strings"

func validateAgentList(values []string) bool {

	seen := make(map[string]bool, len(values))

	for _, value := range values {

		if value == "" || value != strings.TrimSpace(value) || strings.ContainsAny(value, " \t\r\n") == true {
			return false
		} else if seen[value] == true {
			return false
		} else {
			seen[value] = true
		}

	}

	return true

}
