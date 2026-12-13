package sandbox

import "fmt"
import "path/filepath"

// ResolveFolder validates a folder path against sandbox and returns an absolute
// path. It does not create the folder.
func ResolveFolder(sandbox string, folder string) (string, error) {

	relative, err0 := CheckPath(sandbox, folder)

	if err0 == nil {

		root, err1 := filepath.Abs(sandbox)

		if err1 == nil {
			return filepath.Join(root, relative), nil
		} else {
			return "", fmt.Errorf("sandbox.ResolveFolder: Invalid path \"%s\": Cannot resolve sandbox.", folder)
		}

	} else {
		return "", err0
	}

}
