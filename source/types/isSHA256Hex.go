package types

import "encoding/hex"

func isSHA256Hex(value string) bool {

	if len(value) == 64 {

		_, err := hex.DecodeString(value)

		if err == nil {
			return true
		} else {
			return false
		}

	} else {
		return false
	}

}
