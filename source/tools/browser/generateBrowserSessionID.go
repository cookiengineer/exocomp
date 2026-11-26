package browser

import "crypto/rand"
import "encoding/hex"

func generateBrowserSessionID() string {

	buffer := make([]byte, 4)
	_, err0 := rand.Read(buffer)

	if err0 == nil {
		return "brw_" + hex.EncodeToString(buffer)
	} else {
		return ""
	}

}
