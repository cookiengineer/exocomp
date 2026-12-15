package interaction

import "strings"

// parseAssigned extracts key names from the supported key=value syntax. It
// only needs to know which keys are present; value parsing is a tool concern.
func parseAssigned(raw string) map[string]string {

	result := make(map[string]string)
	index := 0
	runes := []rune(raw)

	for index < len(runes) {

		for index < len(runes) && (runes[index] == ' ' || runes[index] == '\t' || runes[index] == '\n') {
			index++
		}

		if index >= len(runes) {
			break
		}

		start := index

		for index < len(runes) && runes[index] != '=' && runes[index] != ' ' && runes[index] != '\t' && runes[index] != '\n' {
			index++
		}

		key := strings.ToLower(strings.TrimSpace(string(runes[start:index])))

		if index >= len(runes) || runes[index] != '=' {
			break
		}

		index++
		result[key] = ""

		if index < len(runes) && (runes[index] == '"' || runes[index] == '\'') {

			quote := runes[index]
			index++

			for index < len(runes) {

				if runes[index] == '\\' && index+1 < len(runes) {
					index += 2
				} else if runes[index] == quote {

					index++
					break

				} else {
					index++
				}

			}

		} else {

			for index < len(runes) && runes[index] != ' ' && runes[index] != '\t' && runes[index] != '\n' {
				index++
			}

		}

	}

	return result

}
