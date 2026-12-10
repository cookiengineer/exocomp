package install

import "fmt"
import "os"
import "strings"

func isCachedProgram(path string, version string) error {

	stat, err0 := os.Stat(path)

	if err0 == nil && stat.Mode().IsRegular() == true {

		buffer, err1 := os.ReadFile(path + ".version")

		if err1 == nil {

			cached_version := strings.TrimSpace(string(buffer))

			if cached_version == version {
				return nil
			} else {
				return fmt.Errorf("install.InstallPrograms: Cached program is %s, manifest expects %s.", cached_version, version)
			}

		} else {
			return fmt.Errorf("install.InstallPrograms: Cached program version is unknown.")
		}

	} else {
		return fmt.Errorf("install.InstallPrograms: Cached program is missing.")
	}

}
