package browser

import "sort"

func sortedHeaderKeys(headers map[string]string) []string {

	keys := make([]string, 0, len(headers))

	for key := range headers {
		keys = append(keys, key)
	}

	sort.Strings(keys)

	return keys

}
