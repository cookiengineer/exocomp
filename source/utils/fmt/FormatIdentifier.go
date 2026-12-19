package fmt

import "strings"

// FormatIdentifier keeps lowercase ASCII letters and hyphens. It is the shared
// formatter for agent roles, harness names and other machine identifiers.
func FormatIdentifier(input string) string {

	formatted := make([]byte, 0)

	for i := 0; i < len(input); i++ {

		chr := byte(input[i])

		if chr >= 'A' && chr <= 'Z' {
			formatted = append(formatted, byte(chr))
		} else if chr >= 'a' && chr <= 'z' {
			formatted = append(formatted, byte(chr))
		} else if chr >= '0' && chr <= '9' {
			formatted = append(formatted, byte(chr))
		} else if chr == '-' {
			formatted = append(formatted, byte(chr))
		}

	}

	return strings.ToLower(string(formatted))

}
