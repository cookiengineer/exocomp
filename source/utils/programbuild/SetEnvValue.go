package programbuild

import "strings"

func SetEnvValue(environment []string, key string, value string) []string {

	prefix := key + "="
	result := make([]string, 0, len(environment)+1)

	for _, entry := range environment {

		if strings.HasPrefix(entry, prefix) == false {
			result = append(result, entry)
		}

	}

	return append(result, prefix+value)

}
