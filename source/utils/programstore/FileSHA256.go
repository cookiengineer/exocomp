package programstore

import "crypto/sha256"
import "encoding/hex"
import "fmt"
import "os"

func FileSHA256(path string) (string, error) {

	data, err0 := os.ReadFile(path)

	if err0 == nil {

		sum := sha256.Sum256(data)
		return hex.EncodeToString(sum[:]), nil

	} else {
		return "", fmt.Errorf("programstore.FileSHA256: Cannot read file.")
	}

}
