package processes

import "crypto/rand"
import "encoding/hex"

func generateProcessID() string {

	buffer := make([]byte, 4)
	_, err := rand.Read(buffer)

	if err == nil {
		return "prc_" + hex.EncodeToString(buffer)
	} else {
		return ""
	}

}
