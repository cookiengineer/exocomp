package chromium

import "sort"

func headerEntriesFromMap(headers map[string]string) []fetchHeaderEntry {

	names := make([]string, 0, len(headers))

	for name := range headers {
		names = append(names, name)
	}

	sort.Strings(names)

	result := make([]fetchHeaderEntry, 0, len(names))

	for _, name := range names {
		result = append(result, fetchHeaderEntry{Name: name, Value: headers[name]})
	}

	return result

}
