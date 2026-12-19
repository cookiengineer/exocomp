package c2

import "crypto/rand"
import "encoding/hex"
import "fmt"

func NewID(prefix string) string {

	buffer := make([]byte, 4)
	_, err0 := rand.Read(buffer)

	if err0 == nil {
		return fmt.Sprintf("%s_%s", prefix, hex.EncodeToString(buffer))
	} else {
		return ""
	}

}
