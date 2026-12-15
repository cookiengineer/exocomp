package text

import "strings"

func SanitizeText(text string) string {

	runes := []rune(strings.ToValidUTF8(text, "\uFFFD"))
	builder := strings.Builder{}

	for index := 0; index < len(runes); index++ {

		value := runes[index]

		if value == 0x1b {

			if index+1 < len(runes) && runes[index+1] == '[' {

				index += 2

				for index < len(runes) {

					if runes[index] >= 0x40 && runes[index] <= 0x7e {
						break
					} else {
						index++
					}

				}

			} else if index+1 < len(runes) && runes[index+1] == ']' {

				index += 2

				for index < len(runes) {

					if runes[index] == 0x07 {
						break
					} else if runes[index] == 0x1b && index+1 < len(runes) && runes[index+1] == '\\' {

						index++
						break

					} else {
						index++
					}

				}

			} else if index+1 < len(runes) {
				index++
			}

		} else if value == '\n' || value == '\r' || value == '\t' {

			builder.WriteRune(value)

		} else if value < 0x20 || (value >= 0x7f && value <= 0x9f) {

			// NOTE: Drop C0, DEL and C1 terminal controls.

		} else if (value >= 0x202a && value <= 0x202e) || (value >= 0x2066 && value <= 0x2069) || value == 0x200e || value == 0x200f || value == 0x061c {

			// NOTE: Drop bidi override, isolate and mark controls.

		} else {

			builder.WriteRune(value)

		}

	}

	return builder.String()

}
