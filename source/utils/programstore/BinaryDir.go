package programstore

import "os"
import "path/filepath"

func BinaryDir(playground string) (string, error) {

	base, err0 := os.UserCacheDir()

	if err0 != nil {
		base = os.TempDir()
	}

	absolute, err1 := filepath.Abs(playground)

	if err1 == nil {

		return filepath.Join(base, "exocomp", "programs", BytesSHA256([]byte(absolute))[0:16]), nil
	} else {
		return "", err1
	}

}
