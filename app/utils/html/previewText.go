package html

import "strings"

func previewText(content string) string {

	lines := strings.Split(content, "\n")
	preview := ""
	remaining := false

	for _, line := range lines {

		line = strings.Join(strings.Fields(line), " ")

		if line == "" {
			continue
		}

		if preview == "" {
			preview = line
		} else {

			remaining = true
			break

		}

	}

	if remaining == true {
		return preview + "…"
	} else {

		return preview

	}

}
