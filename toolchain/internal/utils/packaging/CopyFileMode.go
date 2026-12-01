package packaging

import "fmt"
import "io"
import "os"
import "path/filepath"

func CopyFileMode(source string, target string, mode os.FileMode) error {

	src_file, err0 := os.Open(source)

	if err0 == nil {

		defer src_file.Close()

		err1 := os.MkdirAll(filepath.Dir(target), 0755)

		if err1 == nil {

			dst_file, err2 := os.OpenFile(target, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, mode)

			if err2 == nil {

				defer dst_file.Close()

				_, err3 := io.Copy(dst_file, src_file)

				if err3 == nil {

					err4 := dst_file.Chmod(mode)

					if err4 == nil {
						return dst_file.Sync()
					} else {
						return fmt.Errorf("packaging.CopyFileMode: Cannot set permissions for %s.", target)
					}

				} else {
					return fmt.Errorf("packaging.CopyFileMode: Cannot copy %s.", source)
				}

			} else {
				return err2
			}

		} else {
			return err1
		}

	} else {
		return err0
	}

}
