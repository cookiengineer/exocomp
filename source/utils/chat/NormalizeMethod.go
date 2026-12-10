package chat

import "strings"

// NormalizeMethod reduces a tool method name to a stable comparison key.
// It accepts the common model spellings "ReadSymbol", "read_symbol",
// "read-symbol" and "readsymbol" as the same method.
func NormalizeMethod(method string) string {

	result := make([]byte, 0, len(method))

	for _, chr := range strings.TrimSpace(method) {

		if chr >= 'A' && chr <= 'Z' {
			result = append(result, byte(chr-'A'+'a'))
		} else if chr >= 'a' && chr <= 'z' {
			result = append(result, byte(chr))
		} else if chr >= '0' && chr <= '9' {
			result = append(result, byte(chr))
		}

	}

	return string(result)

}
