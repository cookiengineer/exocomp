package packaging

import "fmt"
import "os"
import "os/exec"
import "path/filepath"

type DebPackage struct {
	Name            string
	Version         string
	Release         int
	Arch            string
	Description     string
	LongDescription []string
	Maintainer      string
	Homepage        string
	Depends         []string
	Suggests        []string
	Root            string
	WorkDir         string
	OutputDir       string
}

func NewDebPackage(
	name string,
	version string,
	release int,
	arch string,
	description string,
	long_description []string,
	maintainer string,
	homepage string,
	depends []string,
	suggests []string,
	root string,
	work_dir string,
	output_dir string,
) *DebPackage {

	return &DebPackage{
		Name:            name,
		Version:         version,
		Release:         release,
		Arch:            arch,
		Description:     description,
		LongDescription: long_description,
		Maintainer:      maintainer,
		Homepage:        homepage,
		Depends:         depends,
		Suggests:        suggests,
		Root:            root,
		WorkDir:         work_dir,
		OutputDir:       output_dir,
	}

}

func (pkg *DebPackage) Build() error {

	size, err0 := DirectorySize(pkg.Root)

	if err0 == nil {

		installed_size := (size + 1023) / 1024
		control_dir := filepath.Join(pkg.WorkDir, "control")
		version := fmt.Sprintf("%s-%d", pkg.Version, pkg.Release)

		control := NewControl(
			pkg.Name,
			version,
			pkg.Arch,
			pkg.Maintainer,
			installed_size,
			pkg.Depends,
			pkg.Suggests,
			pkg.Homepage,
			pkg.Description,
			pkg.LongDescription,
		)

		err1 := control.Write(control_dir)

		if err1 == nil {

			err2 := WriteMD5Sums(pkg.Root, control_dir)

			if err2 == nil {

				control_tar := filepath.Join(pkg.WorkDir, "control.tar.gz")
				data_tar := filepath.Join(pkg.WorkDir, "data.tar.xz")
				binary_file := filepath.Join(pkg.WorkDir, "debian-binary")

				err3 := os.WriteFile(binary_file, []byte("2.0\n"), 0644)

				if err3 == nil {

					err4 := runTarGzip(control_tar, control_dir)

					if err4 == nil {

						err5 := runTarXz(data_tar, pkg.Root)

						if err5 == nil {

							output := filepath.Join(pkg.OutputDir, fmt.Sprintf("%s_%s_%s.deb", pkg.Name, version, pkg.Arch))
							command := exec.Command("ar", "rcsD", output, "debian-binary", "control.tar.gz", "data.tar.xz")
							command.Dir = pkg.WorkDir
							command.Stdout = os.Stdout
							command.Stderr = os.Stderr

							err6 := command.Run()

							if err6 == nil {
								return nil
							} else {
								return fmt.Errorf("packaging.DebPackage.Build: Ar failed for %s.", pkg.Name)
							}

						} else {
							return err5
						}

					} else {
						return err4
					}

				} else {
					return fmt.Errorf("packaging.DebPackage.Build: Cannot write debian-binary.")
				}

			} else {
				return err2
			}

		} else {
			return err1
		}

	} else {
		return err0
	}

}
