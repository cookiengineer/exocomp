package programstore

import "path/filepath"

func definedProgramsPath(playground string) string {
	return filepath.Join(playground, ".exocomp", "programs", "index.json")
}
