package fs

import "os"
import "path/filepath"

// WithLock runs fn while holding an exclusive advisory lock on path.
// The lock file and its parent folder are created when missing.
func WithLock(path string, fn func() error) error {

	if path != "" {

		err0 := os.MkdirAll(filepath.Dir(path), 0755)

		if err0 == nil {

			file, err1 := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0600)

			if err1 == nil {

				err2 := withLockFile(file)

				if err2 == nil {

					err3 := fn()
					err4 := withUnlockFile(file)
					err5 := file.Close()

					if err3 == nil {

						if err4 == nil {

							return err5
						} else {
							return err4
						}
					} else {
						return err3
					}

				} else {

					file.Close()
					return err2

				}

			} else {
				return err1
			}

		} else {
			return err0
		}

	} else {
		return os.ErrInvalid
	}

}
