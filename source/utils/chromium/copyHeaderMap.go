package chromium

func copyHeaderMap(headers map[string]string) map[string]string {

	result := make(map[string]string, len(headers))

	for name, value := range headers {
		result[name] = value
	}

	return result

}
