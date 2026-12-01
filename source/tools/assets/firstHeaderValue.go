package assets

import "strings"

func firstHeaderValue(headers map[string][]string, name string) string {

	for key, values := range headers {

		if strings.EqualFold(key, name) == true && len(values) > 0 {
			return strings.TrimSpace(values[0])
		}

	}

	return ""

}
