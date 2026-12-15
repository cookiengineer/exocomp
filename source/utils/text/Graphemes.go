package text

func Graphemes(text string) []string {

	runes := []rune(text)
	result := make([]string, 0)
	index := 0

	for index < len(runes) {

		start := index
		value := runes[index]
		index++

		if isRegionalIndicator(value) == true && index < len(runes) && isRegionalIndicator(runes[index]) == true {
			index++
		}

		for index < len(runes) && isGraphemeExtend(runes[index]) == true {
			index++
		}

		for index < len(runes) && runes[index] == 0x200d {

			if index+1 < len(runes) {

				index += 2

				for index < len(runes) && isGraphemeExtend(runes[index]) == true {
					index++
				}

			} else {
				index++
			}

		}

		result = append(result, string(runes[start:index]))

	}

	return result

}
