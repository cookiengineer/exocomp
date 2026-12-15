package text

import "unicode"

func isGraphemeExtend(value rune) bool {

	if unicode.Is(unicode.Mn, value) == true || unicode.Is(unicode.Me, value) == true {
		return true
	} else if (value >= 0xfe00 && value <= 0xfe0f) || (value >= 0xe0100 && value <= 0xe01ef) {
		return true
	} else if value >= 0x1f3fb && value <= 0x1f3ff {
		return true
	} else if value == 0x20e3 {
		return true
	} else if value >= 0xe0020 && value <= 0xe007f {
		return true
	} else {
		return false
	}

}
