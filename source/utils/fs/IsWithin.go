package fs

import "path/filepath"
import "strings"

// IsWithin reports whether path is equal to or below root.
func IsWithin(root string, path string) bool {

	root = filepath.Clean(root)
	path = filepath.Clean(path)

	if path == root {
		return true
	} else {

		relative, err := filepath.Rel(root, path)

		if err == nil {
			if relative == ".." || strings.HasPrefix(relative, ".."+string(filepath.Separator)) == true {
				return false
			} else {
				return true
			}
		}

		return false

	}

}
