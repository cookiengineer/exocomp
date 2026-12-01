package packaging

import "io/fs"
import "path/filepath"

func DirectorySize(root string) (int64, error) {

	size := int64(0)

	err0 := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err1 error) error {

		if err1 == nil {

			if entry.IsDir() == false {

				info, err2 := entry.Info()

				if err2 == nil {

					size = size + info.Size()
					return nil

				} else {
					return err2
				}

			}

			return nil

		} else {
			return err1
		}

	})

	if err0 == nil {
		return size, nil
	} else {
		return 0, err0
	}

}
