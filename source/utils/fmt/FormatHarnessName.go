package fmt

import "strings"

func FormatHarnessName(input string) string {

	formatted := make([]byte, 0)

	for i := 0; i < len(input); i++ {

		chr := byte(input[i])

		if chr >= 'A' && chr <= 'Z' {
			formatted = append(formatted, byte(chr))
		} else if chr >= 'a' && chr <= 'z' {
			formatted = append(formatted, byte(chr))
		} else if chr == '-' {
			formatted = append(formatted, byte(chr))
		}

	}

	return strings.ToLower(string(formatted))

}
