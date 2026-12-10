package harness

import "strings"

func sanitizeID(value string) string {

	result := make([]byte, 0, len(value))

	for _, chr := range strings.ToLower(value) {

		if (chr >= 'a' && chr <= 'z') || (chr >= '0' && chr <= '9') {
			result = append(result, byte(chr))
		} else if chr == ' ' || chr == '-' {
			result = append(result, '_')
		}

	}

	return string(result)

}
