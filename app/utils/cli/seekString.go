package cli

func seekString(raw string, start int, token byte) string {

	result := string(token)
	escaped := false

	for index := start + 1; index < len(raw); index++ {

		chr := raw[index]
		result += string(chr)

		if chr == '\\' && escaped == false {

			escaped = true
			continue

		}

		if chr == token && escaped == false {
			break
		}

		escaped = false

	}

	return result

}
