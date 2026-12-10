package install

import utils_build "exocomp-toolchain/internal/utils/build"
import "fmt"
import "os"
import "path/filepath"

func InstallPrograms(base_dir string, operating_system string, architecture string, target_dir string) error {

	programs, err0 := utils_build.ReadPrograms(base_dir)

	if err0 == nil {

		cache_dir := filepath.Join(base_dir, "build", "cache", operating_system, architecture)
		sources := make([]string, 0)
		targets := make([]string, 0)

		for _, program := range programs {

			name := program.Name

			if operating_system == "windows" {
				name = fmt.Sprintf("%s.exe", name)
			}

			source := filepath.Join(cache_dir, name)
			target := filepath.Join(target_dir, name)
			err1 := isCachedProgram(source, program.Version)

			if err1 == nil {

				sources = append(sources, source)
				targets = append(targets, target)

			} else {
				return fmt.Errorf("install.InstallPrograms: Cannot install %q: %s Run \"make\" (or \"make %s\") first.", name, err1.Error(), operating_system)
			}

		}

		err2 := os.MkdirAll(target_dir, 0755)

		if err2 == nil {

			for index, source := range sources {

				target := targets[index]
				err3 := installProgram(source, target)

				if err3 == nil {
					fmt.Fprintf(os.Stdout, "-> Installed %s\n", target)
				} else {
					return err3
				}

			}

		} else {
			return fmt.Errorf("install.InstallPrograms: Cannot create %s.", target_dir)
		}

		return nil

	} else {
		return err0
	}

}
