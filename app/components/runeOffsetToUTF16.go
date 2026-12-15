//go:build wasm

package components

import "unicode/utf16"

func runeOffsetToUTF16(value string, offset int) int {

	if offset <= 0 {
		return 0
	} else {

		result := 0
		index := 0

		for _, char := range value {

			if index >= offset {
				break
			}

			result += utf16.RuneLen(char)
			index++

		}

		return result

	}

}
