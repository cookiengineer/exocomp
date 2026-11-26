package fmt

import "strings"

// FormatAgentModel keeps the characters that are commonly used by local and
// hosted model names, such as namespace separators, version dots, tags and
// provider aliases.
func FormatAgentModel(input string) string {

	input = strings.TrimSpace(input)

	formatted := strings.Builder{}

	for _, chr := range input {

		if chr >= 'a' && chr <= 'z' {
			formatted.WriteRune(chr)
		} else if chr >= 'A' && chr <= 'Z' {
			formatted.WriteRune(chr)
		} else if chr >= '0' && chr <= '9' {
			formatted.WriteRune(chr)
		} else if chr == '-' || chr == '_' || chr == '.' || chr == '/' || chr == ':' {
			formatted.WriteRune(chr)
		}

	}

	return formatted.String()

}
