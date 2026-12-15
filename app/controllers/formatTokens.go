//go:build wasm

package controllers

import "strconv"
import "strings"

// formatTokens renders a token count in a compact human readable form, e.g.
// 123 -> "123", 123456 -> "123k", 1234567 -> "1.2M".
func formatTokens(tokens int) string {

	if tokens < 0 {
		tokens = 0
	}

	if tokens >= 1000000 {

		value := strconv.FormatFloat(float64(tokens)/1000000, 'f', 1, 64)
		value = strings.TrimRight(value, "0")
		value = strings.TrimRight(value, ".")

		return value + "M"

	} else if tokens >= 1000 {

		return strconv.Itoa(tokens/1000) + "k"

	}

	return strconv.Itoa(tokens)

}
