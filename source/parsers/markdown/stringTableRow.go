package markdown

import utils_text "exocomp/utils/text"
import "strings"

func stringTableRow(row []string, lengths []int, alignment []string) string {

	result := "|"

	for c, cell := range row {

		if c >= len(lengths) {
			break
		}

		escaped := escapeTableCells(cell)
		width := utils_text.StringWidth(escaped)
		padding := max(0, lengths[c]-width)
		align := "left"

		if c < len(alignment) {
			align = alignment[c]
		}

		switch align {

		case "left":
			result += " " + escaped + strings.Repeat(" ", padding+1) + "|"

		case "right":
			result += strings.Repeat(" ", padding+1) + escaped + " |"

		case "justify", "center":
			left := padding / 2
			right := padding - left
			result += " " + strings.Repeat(" ", left) + escaped + strings.Repeat(" ", right+1) + "|"

		default:
			result += " " + escaped + strings.Repeat(" ", padding+1) + "|"

		}

	}

	result += "\n"

	return result

}
