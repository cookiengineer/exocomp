package sarif

import "strings"

func NormalizeVulnClass(value string) string {

	var builder strings.Builder

	last_separator := false

	for _, chr := range strings.ToLower(strings.TrimSpace(value)) {

		if (chr >= 'a' && chr <= 'z') || (chr >= '0' && chr <= '9') {

			builder.WriteRune(chr)
			last_separator = false

		} else if last_separator == false && builder.Len() > 0 {

			builder.WriteByte('_')
			last_separator = true

		}

	}

	return strings.Trim(builder.String(), "_")

}
