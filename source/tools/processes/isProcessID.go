package processes

import "encoding/hex"
import "strings"

func isProcessID(value string) bool {

	if len(value) == 12 && strings.HasPrefix(value, "prc_") == true {

		_, err := hex.DecodeString(value[4:])

		if err == nil {
			return true
		} else {
			return false
		}

	} else {
		return false
	}

}
