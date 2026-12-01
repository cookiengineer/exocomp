package packaging

import "fmt"
import "os"
import "os/exec"

func runTarGzip(target string, directory string) error {

	command := exec.Command(
		"tar",
		"--create",
		"--gzip",
		"--file", target,
		"--directory", directory,
		"--owner=0",
		"--group=0",
		"--numeric-owner",
		"--sort=name",
		"--mtime=@0",
		".",
	)

	command.Stdout = os.Stdout
	command.Stderr = os.Stderr

	err0 := command.Run()

	if err0 == nil {
		return nil
	} else {
		return fmt.Errorf("packaging.TarGzip: Tar failed for %s.", directory)
	}

}
