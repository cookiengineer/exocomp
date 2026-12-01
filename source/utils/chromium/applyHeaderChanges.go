package chromium

import "strings"

func applyHeaderChanges(headers map[string]string, set_headers map[string]string, remove_headers []string) map[string]string {

	result := make(map[string]string, len(headers)+len(set_headers))

	for name, value := range headers {
		result[name] = value
	}

	for _, remove := range remove_headers {

		for name := range result {

			if strings.EqualFold(name, remove) == true {
				delete(result, name)
			}

		}

	}

	for name, value := range set_headers {

		for existing := range result {

			if strings.EqualFold(existing, name) == true {
				delete(result, existing)
			}

		}

		result[name] = value

	}

	return result

}
