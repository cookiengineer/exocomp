//go:build wasm

package components

import "unicode/utf16"

func utf16OffsetToRune(value string, offset int) int {

	if offset <= 0 {
		return 0
	} else {

		result := 0
		units := 0

		for _, char := range value {

			length := utf16.RuneLen(char)

			if units+length > offset {
				break
			}

			units += length
			result++

		}

		return result

	}

}
