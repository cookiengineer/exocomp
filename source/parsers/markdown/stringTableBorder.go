package markdown

import "strings"

func stringTableBorder(lengths []int, alignment []string) string {

	result := "|"

	for c, length := range lengths {

		width := max(2, length+2)
		align := "left"

		if c < len(alignment) {
			align = alignment[c]
		}

		switch align {

		case "left":
			result += ":" + strings.Repeat("-", width-1) + "|"

		case "right":
			result += strings.Repeat("-", width-1) + ":|"

		case "justify", "center":
			result += ":" + strings.Repeat("-", width-2) + ":|"

		default:
			result += strings.Repeat("-", width) + "|"

		}

	}

	result += "\n"

	return result

}
