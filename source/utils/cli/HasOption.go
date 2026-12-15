package cli

import "strings"

// HasOption reports whether an explicit --name=value style option was supplied.
func HasOption(arguments []string, name string) bool {

	prefix := "--" + name + "="

	for _, argument := range arguments {
		if strings.HasPrefix(strings.TrimSpace(argument), prefix) == true {
			return true
		}
	}

	return false

}
