package fs

import "os"
import "path/filepath"

// WriteFileAtomic writes data to a temporary file in the target folder and
// replaces path atomically. Readers never observe a partially written file.
func WriteFileAtomic(path string, data []byte, mode os.FileMode) error {

	parent := filepath.Dir(path)

	err0 := os.MkdirAll(parent, 0755)

	if err0 == nil {

		file, err1 := os.CreateTemp(parent, "."+filepath.Base(path)+".tmp-*")

		if err1 == nil {

			err2 := writeTempFile(file, data, mode)

			if err2 == nil {

				err3 := replaceFile(file.Name(), path)

				if err3 == nil {
					return nil
				} else {

					os.Remove(file.Name())
					return err3

				}

			} else {

				os.Remove(file.Name())
				return err2

			}

		} else {
			return err1
		}

	} else {
		return err0
	}

}
