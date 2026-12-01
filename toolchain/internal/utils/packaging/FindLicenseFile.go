package packaging

import "fmt"
import "os"
import "path/filepath"
import "strings"

func FindLicenseFile(folder string) (string, error) {

	entries, err0 := os.ReadDir(folder)

	if err0 == nil {

		for _, entry := range entries {

			name := strings.ToUpper(entry.Name())

			if entry.IsDir() == false && (strings.HasPrefix(name, "LICENSE") == true || strings.HasPrefix(name, "COPYING") == true) {
				return filepath.Join(folder, entry.Name()), nil
			}

		}

		return "", fmt.Errorf("packaging.FindLicenseFile: No license file in %s.", folder)

	} else {
		return "", err0
	}

}
