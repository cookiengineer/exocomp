package harness

import "fmt"
import "os"
import "path/filepath"

// RemoveTempRoot deletes the run-scoped temp folder. Go module caches below
// HOME are read-only, so every directory and file is made writable first.
func RemoveTempRoot() error {

	root, err0 := TempRoot()

	if err0 == nil {

		chmod_error := filepath.WalkDir(root, func(path string, entry os.DirEntry, err error) error {

			if err == nil {

				if entry.IsDir() == true {
					return os.Chmod(path, 0755)
				} else if entry.Type()&os.ModeSymlink == 0 {
					return os.Chmod(path, 0644)
				} else {
					return nil
				}

			} else {
				return err
			}

		})

		if chmod_error == nil {

			remove_error := os.RemoveAll(root)

			if remove_error == nil {
				return nil
			} else {
				return fmt.Errorf("harness.RemoveTempRoot: Cannot remove temp folder: %w", remove_error)
			}

		} else {
			return fmt.Errorf("harness.RemoveTempRoot: Cannot make temp folder writable: %w", chmod_error)
		}

	} else {
		return fmt.Errorf("harness.RemoveTempRoot: Cannot resolve temp root: %w", err0)
	}

}
