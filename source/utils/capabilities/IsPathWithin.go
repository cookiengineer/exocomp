package capabilities

import utils_fs "exocomp/utils/fs"

// IsPathWithin reports whether path is equal to or below scope.
func IsPathWithin(scope string, path string) bool {
	return utils_fs.IsWithin(scope, path)
}
