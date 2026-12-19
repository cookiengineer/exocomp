package install

import "fmt"
import "os"
import "path/filepath"
import "runtime"

func InstallExocomp(base_dir string) error {

	build_dir := filepath.Join(base_dir, "build")
	programs := []string{"exocomp", "exocomp-agent", "exocomp-sandbox", "exocomp-web", "exocomp-c2d", "agimus"}
	prefix := ""

	if runtime.GOOS == "darwin" {

		prefix = "/usr/local/bin"

	} else if runtime.GOOS == "linux" {

		prefix = "/usr/bin"

	} else if runtime.GOOS == "windows" {

		prefix = "C:\\Program Files"

		if runtime.GOARCH == "386" {
			prefix = "C:\\Program Files (x86)"
		}

	} else {

		return fmt.Errorf("install.InstallExocomp: Unsupported operating system \"%s\".", runtime.GOOS)

	}

	if runtime.GOOS == "linux" || runtime.GOOS == "darwin" {

		target_dir := "/opt/exocomp-programs/bin"
		err := InstallPrograms(base_dir, runtime.GOOS, runtime.GOARCH, target_dir)

		if err != nil {
			return err
		}

	}

	for _, program := range programs {

		name := program

		if runtime.GOOS == "windows" {
			name = fmt.Sprintf("%s.exe", program)
		}

		build := filepath.Join(build_dir, runtime.GOOS, name)
		target := filepath.Join(prefix, name)

		err := installProgram(build, target)

		if err == nil {
			fmt.Fprintf(os.Stdout, "-> Installed %s\n", target)
		} else {
			return fmt.Errorf("install.InstallExocomp: Cannot install %s: %s", target, err.Error())
		}

	}

	return nil

}
