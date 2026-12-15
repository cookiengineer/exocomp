package cli

func ParseParameters(raw string) map[string]any {

	parameters := make(map[string]any)
	index := 0

	for index < len(raw) {

		index = skipWhitespace(raw, index)

		if index >= len(raw) {
			break
		}

		key_start := index

		for index < len(raw) && raw[index] != '=' {
			index++
		}

		if index >= len(raw) {
			break
		}

		key := raw[key_start:index]

		index++

		index = skipWhitespace(raw, index)

		value := ""

		if index < len(raw) {

			switch raw[index] {

			case '{':

				value = seekNested(raw, index, '{', '}')

			case '[':

				value = seekNested(raw, index, '[', ']')

			case '\'':

				value = seekString(raw, index, '\'')

			case '"':

				value = seekString(raw, index, '"')

			default:

				index = skipWhitespace(raw, index)
				value = seekToken(raw, index)

			}

		}

		if len(value) > 0 {

			parameters[key] = parseValue(value)
			index += len(value)

		}

	}

	return parameters

}
