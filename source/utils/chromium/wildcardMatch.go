package chromium

import "regexp"
import "strings"

// wildcardMatch matches a URL pattern where * matches any sequence, including
// slashes, and ? matches exactly one character.
func wildcardMatch(pattern string, value string) bool {

	var builder strings.Builder
	builder.WriteString("^")

	for _, chr := range pattern {

		if chr == '*' {
			builder.WriteString(".*")
		} else if chr == '?' {
			builder.WriteString(".")
		} else {
			builder.WriteString(regexp.QuoteMeta(string(chr)))
		}

	}

	builder.WriteString("$")

	compiled, err0 := regexp.Compile(builder.String())

	if err0 == nil {
		return compiled.MatchString(value)
	} else {
		return false
	}

}
