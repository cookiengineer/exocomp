package programstore

import "crypto/sha256"
import "encoding/hex"

func BytesSHA256(data []byte) string {

	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])

}
