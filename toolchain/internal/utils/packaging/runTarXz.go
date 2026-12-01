package packaging

import "fmt"
import "os"
import "os/exec"

func runTarXz(target string, directory string) error {

	command := exec.Command(
		"tar",
		"--create",
		"--xz",
		"--file", target,
		"--directory", directory,
		"--owner=0",
		"--group=0",
		"--numeric-owner",
		"--sort=name",
		"--mtime=@0",
		".",
	)

	command.Env = append(os.Environ(), "XZ_OPT=-T0")
	command.Stdout = os.Stdout
	command.Stderr = os.Stderr

	err0 := command.Run()

	if err0 == nil {
		return nil
	} else {
		return fmt.Errorf("packaging.TarXz: Tar failed for %s.", directory)
	}

}
