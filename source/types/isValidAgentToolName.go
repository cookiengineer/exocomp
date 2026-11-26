package types

import "strings"

func isValidAgentToolName(value string) bool {

	if strings.Count(value, ".") == 1 {

		parts := strings.Split(value, ".")

		if len(parts) == 2 && parts[0] != "" && len(parts[1]) >= 2 {

			namespace_valid := true

			for _, chr := range parts[0] {

				if (chr >= 'a' && chr <= 'z') == false && (chr >= '0' && chr <= '9') == false && chr != '_' {
					namespace_valid = false
				}

			}

			method_valid := parts[1][0] >= 'A' && parts[1][0] <= 'Z'

			for _, chr := range parts[1][1:] {

				if (chr >= 'a' && chr <= 'z') == false &&
					(chr >= 'A' && chr <= 'Z') == false &&
					(chr >= '0' && chr <= '9') == false {
					method_valid = false
				}

			}

			return namespace_valid && method_valid

		} else {
			return false
		}

	} else {
		return false
	}

}
