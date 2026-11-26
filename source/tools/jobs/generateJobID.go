package jobs

import "crypto/rand"
import "encoding/hex"

func generateJobID() string {

	buffer := make([]byte, 4)
	_, err := rand.Read(buffer)

	if err == nil {
		return "job_" + hex.EncodeToString(buffer)
	} else {
		return ""
	}

}
