package packaging

import "fmt"
import "os"
import "os/exec"
import "path/filepath"

type ArchPackage struct {
	Name        string
	Version     string
	Release     int
	Arch        string
	Description string
	URL         string
	Licenses    []string
	Depends     []string
	OptDepends  []string
	Root        string
	WorkDir     string
	OutputDir   string
}

func NewArchPackage(
	name string,
	version string,
	release int,
	arch string,
	description string,
	url string,
	licenses []string,
	depends []string,
	optdepends []string,
	root string,
	work_dir string,
	output_dir string,
) *ArchPackage {

	return &ArchPackage{
		Name:        name,
		Version:     version,
		Release:     release,
		Arch:        arch,
		Description: description,
		URL:         url,
		Licenses:    licenses,
		Depends:     depends,
		OptDepends:  optdepends,
		Root:        root,
		WorkDir:     work_dir,
		OutputDir:   output_dir,
	}

}

func (pkg *ArchPackage) Build() error {

	pkgbuild := NewPackageBuild(
		pkg.Name,
		pkg.Version,
		pkg.Release,
		pkg.Arch,
		pkg.Description,
		pkg.URL,
		pkg.Licenses,
		pkg.Depends,
		pkg.OptDepends,
		pkg.Root,
	)

	err0 := pkgbuild.Write(pkg.WorkDir)

	if err0 == nil {

		command := exec.Command("makepkg", "--force", "--nodeps", "--noconfirm", "--ignorearch", "--clean")
		command.Dir = pkg.WorkDir
		command.Env = append(os.Environ(), "PKGDEST="+pkg.OutputDir, "PKGEXT=.pkg.tar.zst", "PACKAGER="+packageMaintainer)
		command.Stdout = os.Stdout
		command.Stderr = os.Stderr

		err1 := command.Run()

		if err1 == nil {
			return nil
		} else {
			return fmt.Errorf("packaging.ArchPackage.Build: Makepkg failed for %s.", pkg.Name)
		}

	} else {
		return err0
	}

}

func (pkg *ArchPackage) Filename() string {

	return filepath.Join(pkg.OutputDir, fmt.Sprintf("%s-%s-%d-%s.pkg.tar.zst", pkg.Name, pkg.Version, pkg.Release, pkg.Arch))

}
