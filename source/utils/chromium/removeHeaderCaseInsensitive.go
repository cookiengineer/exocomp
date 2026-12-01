package chromium

import "strings"

func removeHeaderCaseInsensitive(headers map[string]string, names []string) {

	for name := range headers {

		for _, candidate := range names {

			if strings.EqualFold(name, candidate) == true {

				delete(headers, name)
				break

			}

		}

	}

}
