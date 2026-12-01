package packaging

import "fmt"
import "os"
import "path/filepath"
import "strconv"
import "strings"

type PackageBuild struct {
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
}

func NewPackageBuild(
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
) *PackageBuild {

	return &PackageBuild{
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
	}

}

func (build *PackageBuild) Content() string {

	builder := strings.Builder{}

	fmt.Fprintf(&builder, "pkgname=%s\n", build.Name)
	fmt.Fprintf(&builder, "pkgver=%s\n", build.Version)
	fmt.Fprintf(&builder, "pkgrel=%d\n", build.Release)
	fmt.Fprintf(&builder, "pkgdesc=%s\n", strconv.Quote(build.Description))
	fmt.Fprintf(&builder, "arch=(%s)\n", quoteArray([]string{build.Arch}))
	fmt.Fprintf(&builder, "url=%s\n", strconv.Quote(build.URL))
	fmt.Fprintf(&builder, "license=(%s)\n", quoteArray(build.Licenses))
	fmt.Fprintf(&builder, "depends=(%s)\n", quoteArray(build.Depends))
	fmt.Fprintf(&builder, "optdepends=(%s)\n", quoteArray(build.OptDepends))
	fmt.Fprint(&builder, "options=(!strip !debug)\n")
	fmt.Fprint(&builder, "source=()\n")
	fmt.Fprint(&builder, "sha256sums=()\n")
	fmt.Fprint(&builder, "\n")
	fmt.Fprint(&builder, "package() {\n")
	fmt.Fprintf(&builder, "\tcp -a %s \"$pkgdir/\"\n", strconv.Quote(build.Root+"/."))
	fmt.Fprint(&builder, "}\n")

	return builder.String()

}

func (build *PackageBuild) Write(directory string) error {

	path := filepath.Join(directory, "PKGBUILD")
	err0 := os.MkdirAll(directory, 0755)

	if err0 == nil {
		return os.WriteFile(path, []byte(build.Content()), 0644)
	} else {
		return fmt.Errorf("packaging.PackageBuild.Write: Cannot create %s.", directory)
	}

}
