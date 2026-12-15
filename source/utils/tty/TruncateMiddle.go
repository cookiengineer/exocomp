package tty

func TruncateMiddle(text string, width int) string {

	if width <= 0 {
		return ""
	} else if StringWidth(text) <= width {
		return text
	} else if width <= 3 {
		return Truncate(text, width)
	} else {

		graphemes := Graphemes(text)
		left := make([]string, 0)
		right := make([]string, 0)
		left_width := 0
		right_width := 0
		budget := width - 1

		for l := 0; l < len(graphemes); l++ {

			value_width := clusterWidth(graphemes[l])

			if left_width+value_width > budget/2 {
				break
			} else {

				left = append(left, graphemes[l])
				left_width += value_width

			}

		}

		for r := len(graphemes) - 1; r >= 0; r-- {

			value_width := clusterWidth(graphemes[r])

			if right_width+value_width > budget-left_width {
				break
			} else {

				right = append([]string{graphemes[r]}, right...)
				right_width += value_width

			}

		}

		result := ""

		for _, value := range left {
			result += value
		}

		result += "…"

		for _, value := range right {
			result += value
		}

		return result

	}
}
