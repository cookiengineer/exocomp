package install

import utils_files "exocomp-toolchain/internal/utils/files"
import "fmt"
import "os"

func installProgram(source string, target string) error {

	err0 := utils_files.CopyFile(source, target)

	if err0 == nil {

		err1 := os.Chmod(target, 0755)

		if err1 == nil {
			return nil
		} else {
			return fmt.Errorf("install.InstallProgram: Cannot set permissions for %s.", target)
		}

	} else {
		return fmt.Errorf("install.InstallProgram: Cannot copy %s to %s: %s", source, target, err0.Error())
	}

}
