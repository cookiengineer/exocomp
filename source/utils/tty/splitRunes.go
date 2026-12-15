package tty

import "strings"

func splitRunes(text string, width int) []string {

	result := make([]string, 0)
	chunk := strings.Builder{}
	used := 0

	for _, cluster := range Graphemes(text) {

		value_width := clusterWidth(cluster)

		if used+value_width > width && used > 0 {

			result = append(result, chunk.String())
			chunk.Reset()
			used = 0

		}

		chunk.WriteString(cluster)
		used += value_width

	}

	if chunk.Len() > 0 {
		result = append(result, chunk.String())
	}

	if len(result) == 0 {
		result = append(result, "")
	}

	return result

}
