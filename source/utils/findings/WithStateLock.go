package findings

import utils_fs "exocomp/utils/fs"
import utils_sandbox "exocomp/utils/sandbox"
import "fmt"
import "path/filepath"

// WithStateLock serializes read-modify-write access to one tool state store
// across all agent processes that share the same playground.
func WithStateLock(playground string, store string, fn func() error) error {

	if playground == "" {
		return fmt.Errorf("findings.WithStateLock: Invalid playground.")
	} else if store != "assets" && store != "findings" && store != "facts" && store != "processes" {
		return fmt.Errorf("findings.WithStateLock: Invalid store \"%s\".", store)
	}

	lock_path, err0 := utils_sandbox.ResolvePath(playground, filepath.Join(".exocomp", store, ".lock"))

	if err0 == nil {

		err1 := utils_fs.WithLock(lock_path, fn)

		if err1 == nil {
			return nil
		} else {
			return fmt.Errorf("findings.WithStateLock: %s", err1.Error())
		}

	} else {
		return fmt.Errorf("findings.WithStateLock: Cannot resolve lock path.")
	}

}
