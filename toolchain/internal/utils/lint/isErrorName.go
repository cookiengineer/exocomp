package lint

import "strings"

func isErrorName(name string) bool {

	lower := strings.ToLower(name)

	if lower == "err" || strings.HasPrefix(lower, "err") {
		return true
	} else if strings.HasSuffix(name, "Err") || strings.HasSuffix(lower, "_err") {
		return true
	} else {
		return false
	}

}
