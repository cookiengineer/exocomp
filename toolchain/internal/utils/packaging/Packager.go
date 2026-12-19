package packaging

import "exocomp-toolchain/internal/utils/build"
import "exocomp-toolchain/internal/utils/webapp"
import "fmt"
import "os"
import "os/exec"
import "path/filepath"
import "runtime"
import "sort"
import "strings"

const packageURL = "https://github.com/cookiengineer/exocomp"
const packageMaintainer = "Cookie Engineer <cookiengineer@protonmail.ch>"

type Packager struct {
	BaseDir         string
	Version         string
	Release         int
	Arch            string
	OutputDir       string
	Programs        []build.Program
	NativeArchlinux []NativePackage
	NativeDebian    []NativePackage
	WorkDir         string
}

func NewPackager(base_dir string, version string, release int, arch string, output_dir string) (*Packager, error) {

	if runtime.GOOS != "linux" {
		return nil, fmt.Errorf("packaging.NewPackager: Packages can only be built on Linux.")
	} else if release < 1 {
		return nil, fmt.Errorf("packaging.NewPackager: Release must be at least 1.")
	}

	_, arch_err := ArchName(arch)
	_, debian_err := DebianArchName(arch)

	if arch_err == nil {

		if debian_err != nil {
			return nil, debian_err
		}

	} else {
		return nil, arch_err
	}

	normalized, err0 := NormalizeVersion(version)

	if err0 == nil {

		programs, err1 := build.ReadPrograms(base_dir)

		if err1 == nil {

			native_archlinux, err2 := ReadNativePackages(base_dir, "archlinux")

			if err2 == nil {

				native_debian, err3 := ReadNativePackages(base_dir, "debian")

				if err3 == nil {

					absolute, err4 := filepath.Abs(output_dir)

					if err4 == nil {

						return &Packager{
							BaseDir:         base_dir,
							Version:         normalized,
							Release:         release,
							Arch:            arch,
							OutputDir:       absolute,
							Programs:        programs,
							NativeArchlinux: native_archlinux,
							NativeDebian:    native_debian,
						}, nil

					} else {
						return nil, fmt.Errorf("packaging.NewPackager: Cannot resolve output directory: %s", err4.Error())
					}

				} else {
					return nil, err3
				}

			} else {
				return nil, err2
			}

		} else {
			return nil, err1
		}

	} else {
		return nil, err0
	}

}

func (packager *Packager) Build() error {

	err0 := packager.checkTools()

	if err0 == nil {

		work_dir, err1 := os.MkdirTemp("", "exocomp-package-")

		if err1 == nil {

			defer os.RemoveAll(work_dir)

			packager.WorkDir = work_dir

			err2 := os.MkdirAll(packager.OutputDir, 0755)

			if err2 == nil {

				fmt.Fprint(os.Stdout, "\n== Prepare Web App ==\n")

				err3 := packager.prepareWebApp()

				if err3 == nil {

					fmt.Fprint(os.Stdout, "\n== Clone programs ==\n")

					err4 := build.ClonePrograms(packager.BaseDir)

					if err4 == nil {

						fmt.Fprint(os.Stdout, "\n== Stage exocomp ==\n")

						err5 := packager.stageExocomp()

						if err5 == nil {

							fmt.Fprint(os.Stdout, "\n== Stage exocomp-programs ==\n")

							err6 := packager.stagePrograms()

							if err6 == nil {

								fmt.Fprint(os.Stdout, "\n== Build Arch packages ==\n")

								err7 := packager.buildArchPackages()

								if err7 == nil {

									fmt.Fprint(os.Stdout, "\n== Build Debian packages ==\n")

									return packager.buildDebPackages()

								} else {
									return err7
								}

							} else {
								return err6
							}

						} else {
							return err5
						}

					} else {
						return err4
					}

				} else {
					return err3
				}

			} else {
				return fmt.Errorf("packaging.Packager.Build: Cannot create output directory %s.", packager.OutputDir)
			}

		} else {
			return fmt.Errorf("packaging.Packager.Build: Cannot create work directory.")
		}

	} else {
		return err0
	}

}

func (packager *Packager) checkTools() error {

	if os.Geteuid() == 0 {

		return fmt.Errorf("packaging.Packager.CheckTools: Run packaging as a non-root user for makepkg.")

	} else {

		tools := []string{"ar", "fakeroot", "git", "go", "gzip", "makepkg", "tar", "xz", "zstd"}

		for _, name := range tools {

			_, err0 := exec.LookPath(name)

			if err0 != nil {
				return fmt.Errorf("packaging.Packager.CheckTools: Required tool %q is not installed.", name)
			}

		}

		return nil

	}

}

func (packager *Packager) prepareWebApp() error {

	webapp.BuildWebApp(packager.BaseDir)

	path := filepath.Join(packager.BaseDir, "source", "ui", "web", "public", "main.wasm")
	_, err0 := os.Stat(path)

	if err0 == nil {
		return nil
	} else {
		return fmt.Errorf("packaging.Packager.PrepareWebApp: Web App assets are missing.")
	}

}

func (packager *Packager) coreBinaries() []string {

	return []string{
		"exocomp",
		"exocomp-agent",
		"exocomp-sandbox",
		"exocomp-web",
		"exocomp-c2d",
		"agimus",
	}

}

func (packager *Packager) exocompRoot() string {

	return filepath.Join(packager.WorkDir, "exocomp", "root")

}

func (packager *Packager) programsRoot() string {

	return filepath.Join(packager.WorkDir, "exocomp-programs", "root")

}

func (packager *Packager) stageExocomp() error {

	root := packager.exocompRoot()
	bin_dir := filepath.Join(root, "usr", "local", "bin")
	source_dir := filepath.Join(packager.BaseDir, "source")

	err0 := os.MkdirAll(bin_dir, 0755)

	if err0 == nil {

		for _, name := range packager.coreBinaries() {

			output := filepath.Join(bin_dir, name)
			source := fmt.Sprintf("./cmds/%s/main.go", name)
			err1 := build.Build(source_dir, source, output, []string{}, "linux", packager.Arch)

			if err1 != nil {
				return fmt.Errorf("packaging.Packager.StageExocomp: Cannot build %s: %s", name, err1.Error())
			}

		}

		return packager.stageExocompMetadata(root)

	} else {
		return fmt.Errorf("packaging.Packager.StageExocomp: Cannot create %s.", bin_dir)
	}

}

func (packager *Packager) stageExocompMetadata(root string) error {

	license_source := filepath.Join(packager.BaseDir, "LICENSE.txt")
	license_target := filepath.Join(root, "usr", "local", "share", "licenses", "exocomp", "LICENSE.txt")
	license_err := CopyFileMode(license_source, license_target, 0644)

	if license_err == nil {

		readme_source := filepath.Join(packager.BaseDir, "README.md")
		readme_target := filepath.Join(root, "usr", "local", "share", "doc", "exocomp", "README.md")
		readme_err := CopyFileMode(readme_source, readme_target, 0644)

		if readme_err == nil {

			license, err0 := os.ReadFile(license_source)

			if err0 == nil {

				copyright := fmt.Sprintf(
					"Format: https://www.debian.org/doc/packaging-manuals/copyright-format/1.0/\nUpstream-Name: exocomp\nSource: %s\nLicense: AGPL-3.0-only\nComment: AGPL-3.0-only for private usage. A commercial EULA is available.\n\n%s",
					packageURL,
					string(license),
				)

				path := filepath.Join(root, "usr", "local", "share", "doc", "exocomp", "copyright")
				err1 := os.WriteFile(path, []byte(copyright), 0644)

				if err1 == nil {
					return nil
				} else {
					return fmt.Errorf("packaging.Packager.StageExocompMetadata: Cannot write copyright.")
				}

			} else {
				return fmt.Errorf("packaging.Packager.StageExocompMetadata: Cannot read LICENSE.txt.")
			}

		} else {
			return readme_err
		}

	} else {
		return license_err
	}

}

func (packager *Packager) stagePrograms() error {

	root := packager.programsRoot()
	bin_dir := filepath.Join(root, "opt", "exocomp-programs", "bin")

	err0 := os.MkdirAll(bin_dir, 0755)

	if err0 == nil {

		err1 := build.BuildPrograms(packager.BaseDir, "linux", packager.Arch, bin_dir)

		if err1 == nil {
			return packager.stageProgramsMetadata(root)
		} else {
			return err1
		}

	} else {
		return fmt.Errorf("packaging.Packager.StagePrograms: Cannot create %s.", bin_dir)
	}

}

func (packager *Packager) stageProgramsMetadata(root string) error {

	builder := strings.Builder{}

	fmt.Fprint(&builder, "Format: https://www.debian.org/doc/packaging-manuals/copyright-format/1.0/\n")
	fmt.Fprint(&builder, "Upstream-Name: exocomp-programs\n")
	fmt.Fprintf(&builder, "Source: %s\n", packageURL)
	fmt.Fprint(&builder, "Comment: This package bundles the following upstream programs.\n\n")

	for _, program := range packager.Programs {

		folder := filepath.Join(packager.BaseDir, "vendor", program.Folder)
		license, err0 := FindLicenseFile(folder)

		if err0 == nil {

			target := filepath.Join(root, "opt", "exocomp-programs", "share", "licenses", program.Name, filepath.Base(license))
			err1 := CopyFileMode(license, target, 0644)

			if err1 == nil {

				content, err2 := os.ReadFile(license)

				if err2 == nil {

					fmt.Fprintf(&builder, "Program: %s\n", program.Name)
					fmt.Fprintf(&builder, "Repository: %s\n", program.Repository)
					fmt.Fprintf(&builder, "Version: %s\n", program.Version)
					fmt.Fprintf(&builder, "License-File: %s\n\n", filepath.Base(license))
					fmt.Fprintf(&builder, "%s\n\n", string(content))

				} else {
					return fmt.Errorf("packaging.Packager.StageProgramsMetadata: Cannot read license for %s.", program.Name)
				}

			} else {
				return err1
			}

		} else {
			return err0
		}

	}

	readme_source := filepath.Join(packager.BaseDir, "README.md")
	readme_target := filepath.Join(root, "opt", "exocomp-programs", "share", "doc", "exocomp-programs", "README.md")
	readme_err := CopyFileMode(readme_source, readme_target, 0644)

	if readme_err == nil {

		path := filepath.Join(root, "opt", "exocomp-programs", "share", "doc", "exocomp-programs", "copyright")
		err3 := os.WriteFile(path, []byte(builder.String()), 0644)

		if err3 == nil {
			return nil
		} else {
			return fmt.Errorf("packaging.Packager.StageProgramsMetadata: Cannot write copyright.")
		}

	} else {
		return readme_err
	}

}

func (packager *Packager) buildArchPackages() error {

	arch, err0 := ArchName(packager.Arch)

	if err0 == nil {

		exocomp_depends := Dependencies(packager.NativeArchlinux, "exocomp", false)
		exocomp_optdepends := OptionalDepends(packager.NativeArchlinux, "exocomp")
		exocomp_optdepends = append(exocomp_optdepends, "exocomp-programs: bundled agent programs")
		sort.Strings(exocomp_optdepends)

		programs_depends := Dependencies(packager.NativeArchlinux, "exocomp-programs", false)
		programs_optdepends := OptionalDepends(packager.NativeArchlinux, "exocomp-programs")

		packages := []*ArchPackage{
			NewArchPackage(
				"exocomp",
				packager.Version,
				packager.Release,
				arch,
				"Agentic environment for software development and security testing",
				packageURL,
				[]string{"AGPL-3.0-only"},
				exocomp_depends,
				exocomp_optdepends,
				packager.exocompRoot(),
				filepath.Join(packager.WorkDir, "arch", "exocomp"),
				packager.OutputDir,
			),
			NewArchPackage(
				"exocomp-programs",
				packager.Version,
				packager.Release,
				arch,
				"Bundled agent programs for exocomp",
				packageURL,
				[]string{"MIT", "Apache-2.0"},
				programs_depends,
				programs_optdepends,
				packager.programsRoot(),
				filepath.Join(packager.WorkDir, "arch", "exocomp-programs"),
				packager.OutputDir,
			),
		}

		for _, pkg := range packages {

			err1 := pkg.Build()

			if err1 == nil {

				path := pkg.Filename()
				_, err2 := os.Stat(path)

				if err2 == nil {
					fmt.Fprintf(os.Stdout, "-> Built %s\n", path)
				} else {
					return fmt.Errorf("packaging.Packager.BuildArchPackages: Package %s was not created.", pkg.Name)
				}

			} else {
				return err1
			}

		}

		return nil

	} else {
		return err0
	}

}

func (packager *Packager) buildDebPackages() error {

	arch, err0 := DebianArchName(packager.Arch)

	if err0 == nil {

		exocomp_depends := Dependencies(packager.NativeDebian, "exocomp", false)
		exocomp_suggests := Dependencies(packager.NativeDebian, "exocomp", true)
		exocomp_suggests = append(exocomp_suggests, "exocomp-programs")
		sort.Strings(exocomp_suggests)

		programs_depends := Dependencies(packager.NativeDebian, "exocomp-programs", false)
		programs_suggests := Dependencies(packager.NativeDebian, "exocomp-programs", true)

		packages := []*DebPackage{
			NewDebPackage(
				"exocomp",
				packager.Version,
				packager.Release,
				arch,
				"Agentic environment for software development and security testing",
				[]string{
					"Exocomp is an agentic environment for software development and",
					"security testing.",
					"",
					"This package contains the exocomp binaries. The bundled agent",
					"programs are provided by the optional exocomp-programs package.",
				},
				packageMaintainer,
				packageURL,
				exocomp_depends,
				exocomp_suggests,
				packager.exocompRoot(),
				filepath.Join(packager.WorkDir, "deb", "exocomp"),
				packager.OutputDir,
			),
			NewDebPackage(
				"exocomp-programs",
				packager.Version,
				packager.Release,
				arch,
				"Bundled agent programs for exocomp",
				[]string{
					"Exocomp bundles standalone security and development programs",
					"that are executed by the exocomp agent tools.",
					"",
					"The programs are installed below /opt/exocomp-programs and are",
					"added to PATH only inside exocomp.",
				},
				packageMaintainer,
				packageURL,
				programs_depends,
				programs_suggests,
				packager.programsRoot(),
				filepath.Join(packager.WorkDir, "deb", "exocomp-programs"),
				packager.OutputDir,
			),
		}

		for _, pkg := range packages {

			err1 := pkg.Build()

			if err1 == nil {

				version := fmt.Sprintf("%s-%d", pkg.Version, pkg.Release)
				path := filepath.Join(pkg.OutputDir, fmt.Sprintf("%s_%s_%s.deb", pkg.Name, version, pkg.Arch))
				fmt.Fprintf(os.Stdout, "-> Built %s\n", path)

			} else {
				return err1
			}

		}

		return nil

	} else {
		return err0
	}

}
