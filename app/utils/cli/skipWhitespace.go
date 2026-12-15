package cli

func skipWhitespace(raw string, index int) int {

	for index < len(raw) && isWhitespace(raw[index]) == true {
		index++
	}

	return index

}
