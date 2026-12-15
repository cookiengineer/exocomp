package terminal

import "unicode/utf8"

// completePrefix returns the length of bytes that end on a complete UTF-8
// rune and terminal escape sequence. PTY reads may split any of these.
func completePrefix(data []byte) int {

	index := 0

	for index < len(data) {

		if data[index] == 0x1b {

			if index+1 >= len(data) {
				return index
			} else if data[index+1] == '[' {

				end := index + 2

				for end < len(data) && (data[end] < 0x40 || data[end] > 0x7e) {
					end++
				}

				if end >= len(data) {
					return index
				} else {

					index = end + 1
					continue

				}

			} else if data[index+1] == ']' {

				end := index + 2
				found := false

				for end < len(data) {

					if data[end] == 0x07 {

						found = true
						end++
						break

					} else if data[end] == 0x1b && end+1 < len(data) && data[end+1] == '\\' {

						found = true
						end += 2
						break

					} else {
						end++
					}

				}

				if found == false {
					return index
				} else {

					index = end
					continue

				}

			} else {

				index += 2
				continue

			}

		} else {

			if utf8.FullRune(data[index:]) == false {
				return index
			} else {

				_, size := utf8.DecodeRune(data[index:])
				index += size

			}

		}

	}

	return index

}
