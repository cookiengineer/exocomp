package programstore

import "path/filepath"

func definedProgramsLockPath(playground string) string {
	return filepath.Join(playground, ".exocomp", "programs", ".lock")
}
