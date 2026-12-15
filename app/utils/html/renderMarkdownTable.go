package html

import parser_markdown "exocomp/parsers/markdown"
import utils_text "exocomp/utils/text"
import std_html "html"
import "strings"

func renderMarkdownTable(element *parser_markdown.Element) string {

	table := parser_markdown.ParseTable(element.Text)
	columns := table.Columns()

	if columns == 0 {
		return ""
	} else {

		builder := strings.Builder{}
		builder.WriteString("<table>")
		builder.WriteString("<thead><tr>")

		for index := 0; index < columns; index++ {

			cell := ""
			align := "left"

			if index < len(table.Header) {
				cell = table.Header[index]
			}

			if index < len(table.Alignments) && table.Alignments[index] != "" {
				align = table.Alignments[index]
			}

			builder.WriteString("<th class=\"align-" + align + "\">")
			builder.WriteString(std_html.EscapeString(utils_text.SanitizeText(cell)))
			builder.WriteString("</th>")

		}

		builder.WriteString("</tr></thead>")

		if len(table.Rows) > 0 {

			builder.WriteString("<tbody>")

			for _, row := range table.Rows {

				builder.WriteString("<tr>")

				for index := 0; index < columns; index++ {

					cell := ""
					align := "left"

					if index < len(row) {
						cell = row[index]
					}

					if index < len(table.Alignments) && table.Alignments[index] != "" {
						align = table.Alignments[index]
					}

					builder.WriteString("<td class=\"align-" + align + "\">")
					builder.WriteString(std_html.EscapeString(utils_text.SanitizeText(cell)))
					builder.WriteString("</td>")

				}

				builder.WriteString("</tr>")

			}

			builder.WriteString("</tbody>")

		}

		builder.WriteString("</table>")

		return builder.String()

	}

}
