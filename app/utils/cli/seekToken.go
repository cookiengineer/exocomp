package cli

func seekToken(raw string, start int) string {

	index := start

	for index < len(raw) && raw[index] != ' ' && raw[index] != '\t' && raw[index] != '\n' && raw[index] != '\r' {
		index++
	}

	return raw[start:index]

}
