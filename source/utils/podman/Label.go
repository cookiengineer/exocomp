package podman

import "crypto/sha256"
import "fmt"
import "path/filepath"

func Label(sandbox string) string {

	absolute, err0 := filepath.Abs(sandbox)

	if err0 == nil {

		resolved, err1 := filepath.EvalSymlinks(absolute)

		if err1 == nil {
			absolute = resolved
		}

	} else {
		absolute = filepath.Clean(sandbox)
	}

	sum := sha256.Sum256([]byte(absolute))

	return fmt.Sprintf("%x", sum[0:8])

}
