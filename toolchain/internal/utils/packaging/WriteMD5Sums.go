package packaging

import "crypto/md5"
import "encoding/hex"
import "fmt"
import "io"
import "io/fs"
import "os"
import "path/filepath"
import "sort"
import "strings"

func WriteMD5Sums(root string, directory string) error {

	lines := make([]string, 0)

	err0 := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err1 error) error {

		if err1 == nil {

			if entry.IsDir() == false {

				relative, err2 := filepath.Rel(root, path)

				if err2 == nil {

					file, err3 := os.Open(path)

					if err3 == nil {

						hash := md5.New()
						_, err4 := io.Copy(hash, file)
						close_err := file.Close()

						if err4 == nil && close_err == nil {

							line := fmt.Sprintf("%s  %s", hex.EncodeToString(hash.Sum(nil)), filepath.ToSlash(relative))
							lines = append(lines, line)
							return nil

						} else if err4 != nil {
							return err4
						} else {
							return close_err
						}

					} else {
						return err3
					}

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

		sort.Strings(lines)
		content := strings.Join(lines, "\n")

		if content != "" {
			content = content + "\n"
		}

		err5 := os.WriteFile(filepath.Join(directory, "md5sums"), []byte(content), 0644)

		if err5 == nil {
			return nil
		} else {
			return fmt.Errorf("packaging.WriteMD5Sums: Cannot write md5sums.")
		}

	} else {
		return err0
	}

}
