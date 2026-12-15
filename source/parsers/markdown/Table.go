package markdown

import utils_text "exocomp/utils/text"
import "strings"

type Table struct {
	Header     []string
	Alignments []string
	Rows       [][]string
}

func ParseTable(text string) *Table {

	table := &Table{
		Header:     make([]string, 0),
		Alignments: make([]string, 0),
		Rows:       make([][]string, 0),
	}

	table.parse(text)

	return table

}

func (table *Table) parse(value string) {

	lines := strings.Split(strings.TrimSpace(value), "\n")
	raw_rows := make([][]string, 0)

	for _, line := range lines {

		trimmed := strings.TrimSpace(line)

		if trimmed == "" {
			continue
		} else {

			content := trimmed

			if strings.HasPrefix(content, "|") == true {
				content = content[1:]
			}

			if strings.HasSuffix(content, "|") == true {

				slashes := 0

				for index := len(content) - 2; index >= 0 && content[index] == '\\'; index-- {
					slashes++
				}

				if slashes%2 == 0 {
					content = content[0 : len(content)-1]
				}

			}

			cells := splitTableCells(content)
			row := make([]string, len(cells))

			for index, cell := range cells {

				sanitized := utils_text.SanitizeText(cell)
				sanitized = strings.NewReplacer("\t", " ", "\r", " ", "\n", " ").Replace(sanitized)
				row[index] = strings.TrimSpace(sanitized)

			}

			raw_rows = append(raw_rows, row)

		}

	}

	if len(raw_rows) == 0 {
		return
	}

	table.Header = raw_rows[0]
	rows := make([][]string, 0)

	if len(raw_rows) >= 2 && table.isSeparatorRow(raw_rows[1]) == true {

		table.Alignments = table.alignmentsFor(raw_rows[1])
		rows = append(rows, raw_rows[2:]...)

	} else {

		table.Alignments = make([]string, len(table.Header))

		for index := range table.Alignments {
			table.Alignments[index] = "left"
		}

		rows = append(rows, raw_rows[1:]...)

	}

	filtered := make([][]string, 0)

	for _, row := range rows {

		if table.isSeparatorRow(row) == false {
			filtered = append(filtered, row)
		}

	}

	columns := len(table.Header)

	if len(table.Alignments) > columns {
		columns = len(table.Alignments)
	}

	for _, row := range filtered {

		if len(row) > columns {
			columns = len(row)
		}

	}

	if columns == 0 {
		return
	}

	table.Header = table.padRow(table.Header, columns)
	table.Alignments = table.padAlignments(table.Alignments, columns)
	table.Rows = make([][]string, 0, len(filtered))

	for _, row := range filtered {
		table.Rows = append(table.Rows, table.padRow(row, columns))
	}

}

func (table *Table) padRow(row []string, columns int) []string {

	result := make([]string, columns)

	for index := 0; index < columns; index++ {

		if index < len(row) {
			result[index] = row[index]
		}

	}

	return result

}

func (table *Table) padAlignments(alignments []string, columns int) []string {

	result := make([]string, columns)

	for index := 0; index < columns; index++ {

		if index < len(alignments) && alignments[index] != "" {
			result[index] = alignments[index]
		} else {
			result[index] = "left"
		}

	}

	return result

}

func (table *Table) isSeparatorRow(row []string) bool {

	if len(row) == 0 {
		return false
	} else {

		found := false

		for _, cell := range row {

			trimmed := strings.TrimSpace(cell)

			if strings.HasPrefix(trimmed, ":") == true {
				trimmed = trimmed[1:]
			}

			if strings.HasSuffix(trimmed, ":") == true {
				trimmed = trimmed[0 : len(trimmed)-1]
			}

			if trimmed == "" {
				continue
			} else {

				valid := true

				for _, value := range trimmed {

					if value != '-' && value != '=' {

						valid = false
						break

					}

				}

				if valid == true {
					found = true
				} else {
					return false
				}

			}

		}

		return found

	}

}

func (table *Table) alignmentsFor(row []string) []string {

	result := make([]string, len(row))

	for index, cell := range row {

		trimmed := strings.TrimSpace(cell)
		has_left := strings.HasPrefix(trimmed, ":")
		has_right := strings.HasSuffix(trimmed, ":")

		if has_left == true && has_right == true {
			result[index] = "center"
		} else if has_left == true {
			result[index] = "left"
		} else if has_right == true {
			result[index] = "right"
		} else {
			result[index] = "left"
		}

	}

	return result

}

func (table *Table) Columns() int {

	columns := len(table.Header)

	if len(table.Alignments) > columns {
		columns = len(table.Alignments)
	}

	for _, row := range table.Rows {

		if len(row) > columns {
			columns = len(row)
		}

	}

	return columns

}

func (table *Table) String() string {

	columns := table.Columns()

	if columns == 0 {
		return ""
	} else {

		header := table.padRow(table.Header, columns)
		alignments := table.padAlignments(table.Alignments, columns)
		rows := make([][]string, 0, len(table.Rows))

		for _, row := range table.Rows {
			rows = append(rows, table.padRow(row, columns))
		}

		lengths := make([]int, columns)

		for index, cell := range header {
			lengths[index] = max(1, utils_text.StringWidth(escapeTableCells(cell)))
		}

		for _, row := range rows {

			for index, cell := range row {

				width := utils_text.StringWidth(escapeTableCells(cell))

				if width > lengths[index] {
					lengths[index] = width
				}

			}

		}

		result := stringTableRow(header, lengths, alignments)
		result += stringTableBorder(lengths, alignments)

		for _, row := range rows {
			result += stringTableRow(row, lengths, alignments)
		}

		return result

	}

}
