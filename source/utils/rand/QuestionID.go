package rand

import "crypto/rand"
import "encoding/hex"

// QuestionID returns a short, unique identifier for a human question.
func QuestionID() string {

	buffer := make([]byte, 8)

	if _, err := rand.Read(buffer); err == nil {
		return "q_" + hex.EncodeToString(buffer)
	} else {
		return "q_0000000000000000"
	}

}
