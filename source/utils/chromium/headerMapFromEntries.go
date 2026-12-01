package chromium

func headerMapFromEntries(entries []fetchHeaderEntry) map[string]string {

	result := make(map[string]string, len(entries))

	for _, entry := range entries {
		result[entry.Name] = entry.Value
	}

	return result

}
