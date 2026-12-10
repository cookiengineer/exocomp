package harness

import "fmt"
import "os"
import "path/filepath"

func copyDirectoryEntry(source string, target string, entry os.DirEntry) error {

	source_path := filepath.Join(source, entry.Name())
	target_path := filepath.Join(target, entry.Name())

	if entry.IsDir() == true {

		if err := os.MkdirAll(target_path, 0755); err == nil {
			return copyDirectory(source_path, target_path)
		} else {
			return fmt.Errorf("harness.CopyDirectory: Cannot create directory: %w", err)
		}

	} else if entry.Type()&os.ModeSymlink == 0 {

		data, err0 := os.ReadFile(source_path)

		if err0 == nil {

			if err1 := os.WriteFile(target_path, data, 0644); err1 == nil {
				return nil
			} else {
				return fmt.Errorf("harness.CopyDirectory: Cannot write file: %w", err1)
			}

		} else {
			return fmt.Errorf("harness.CopyDirectory: Cannot read file: %w", err0)
		}

	} else {
		return nil
	}

}
