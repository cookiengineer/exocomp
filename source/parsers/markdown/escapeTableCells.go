package markdown

import "strings"

func escapeTableCells(cell string) string {

	result := strings.Builder{}
	in_code := false

	for _, value := range cell {

		if value == '`' {

			in_code = (in_code == false)
			result.WriteRune(value)

		} else if value == '|' && in_code == false {
			result.WriteString("\\|")
		} else {
			result.WriteRune(value)
		}

	}

	return result.String()

}
