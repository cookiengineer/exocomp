package sandbox

import "fmt"
import "os"

// WriteFile writes data to a sandbox-relative path and returns both the
// resolved and the sanitized display path.
func WriteFile(sandbox string, path string, data []byte, mode os.FileMode) (string, string, error) {

	resolved, err0 := ResolvePath(sandbox, path)

	if err0 == nil {

		if err1 := os.WriteFile(resolved, data, mode); err1 == nil {

			display, err2 := SanitizePath(sandbox, resolved)

			if err2 == nil {
				return resolved, display, nil
			} else {
				return "", "", fmt.Errorf("sandbox.WriteFile: Cannot resolve display path.")
			}

		} else {
			return "", "", fmt.Errorf("sandbox.WriteFile: Cannot write file.")
		}

	} else {
		return "", "", fmt.Errorf("sandbox.WriteFile: Cannot resolve path.")
	}

}
