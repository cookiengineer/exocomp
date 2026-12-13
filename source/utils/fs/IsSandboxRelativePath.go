package fs

import "path/filepath"
import "strings"

// IsSandboxRelativePath reports whether value is a relative path that stays
// inside a sandbox and does not touch the reserved .exocomp folder.
func IsSandboxRelativePath(value string) bool {

	if filepath.IsAbs(value) == true {
		return false
	} else if value == ".." || strings.HasPrefix(value, ".."+string(filepath.Separator)) == true {
		return false
	} else {

		for _, part := range strings.Split(value, string(filepath.Separator)) {

			if strings.EqualFold(part, ".exocomp") == true {
				return false
			}

		}

		return true

	}

}
