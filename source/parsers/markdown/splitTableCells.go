package markdown

import "strings"

func splitTableCells(line string) []string {

	cells := make([]string, 0)
	current := strings.Builder{}
	runes := []rune(line)
	in_code := false

	for index := 0; index < len(runes); index++ {

		value := runes[index]

		if value == '`' {

			in_code = (in_code == false)
			current.WriteRune(value)

		} else if value == '\\' && index+1 < len(runes) && runes[index+1] == '|' && in_code == false {

			current.WriteRune('|')
			index++

		} else if value == '|' && in_code == false {

			cells = append(cells, current.String())
			current.Reset()

		} else {

			current.WriteRune(value)

		}

	}

	cells = append(cells, current.String())

	return cells

}
