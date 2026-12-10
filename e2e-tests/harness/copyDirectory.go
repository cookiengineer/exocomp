package harness

import "fmt"
import "os"

func copyDirectory(source string, target string) error {

	stat, err0 := os.Stat(source)

	if err0 == nil {

		if stat.IsDir() == true {

			entries, err1 := os.ReadDir(source)

			if err1 == nil {

				for _, entry := range entries {

					if err2 := copyDirectoryEntry(source, target, entry); err2 != nil {
						return err2
					}

				}

				return nil

			} else {
				return fmt.Errorf("harness.CopyDirectory: Cannot read workspace fixture: %w", err1)
			}

		} else {
			return fmt.Errorf("harness.CopyDirectory: Workspace fixture is not a directory.")
		}

	} else if os.IsNotExist(err0) == true {
		return nil
	} else {
		return fmt.Errorf("harness.CopyDirectory: Cannot stat workspace fixture: %w", err0)
	}

}
