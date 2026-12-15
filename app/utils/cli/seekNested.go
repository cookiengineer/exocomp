package cli

func seekNested(raw string, start int, start_token byte, close_token byte) string {

	result := string(start_token)
	depth := 1
	in_string := false
	escaped := false

	for index := start + 1; index < len(raw); index++ {

		chr := raw[index]
		result += string(chr)

		if chr == '\\' && in_string == true && escaped == false {

			escaped = true
			continue

		}

		if chr == '"' && escaped == false {
			in_string = (in_string == false)
		}

		if in_string == false {

			if chr == start_token {
				depth++
			} else if chr == close_token {

				depth--
				if depth == 0 {
					break
				}

			}

		}

		escaped = false

	}

	return result

}
