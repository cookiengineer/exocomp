package packaging

import "fmt"
import "os"
import "path/filepath"
import "strings"

type Control struct {
	Package         string
	Version         string
	Architecture    string
	Maintainer      string
	InstalledSize   int64
	Depends         []string
	Suggests        []string
	Section         string
	Priority        string
	Homepage        string
	Description     string
	LongDescription []string
}

func NewControl(
	name string,
	version string,
	arch string,
	maintainer string,
	installed_size int64,
	depends []string,
	suggests []string,
	homepage string,
	description string,
	long_description []string,
) *Control {

	return &Control{
		Package:         name,
		Version:         version,
		Architecture:    arch,
		Maintainer:      maintainer,
		InstalledSize:   installed_size,
		Depends:         depends,
		Suggests:        suggests,
		Section:         "utils",
		Priority:        "optional",
		Homepage:        homepage,
		Description:     description,
		LongDescription: long_description,
	}

}

func (control *Control) Content() string {

	builder := strings.Builder{}

	fmt.Fprintf(&builder, "Package: %s\n", control.Package)
	fmt.Fprintf(&builder, "Version: %s\n", control.Version)
	fmt.Fprintf(&builder, "Architecture: %s\n", control.Architecture)
	fmt.Fprintf(&builder, "Maintainer: %s\n", control.Maintainer)
	fmt.Fprintf(&builder, "Installed-Size: %d\n", control.InstalledSize)

	if len(control.Depends) > 0 {
		fmt.Fprintf(&builder, "Depends: %s\n", strings.Join(control.Depends, ", "))
	}

	if len(control.Suggests) > 0 {
		fmt.Fprintf(&builder, "Suggests: %s\n", strings.Join(control.Suggests, ", "))
	}

	fmt.Fprintf(&builder, "Section: %s\n", control.Section)
	fmt.Fprintf(&builder, "Priority: %s\n", control.Priority)
	fmt.Fprintf(&builder, "Homepage: %s\n", control.Homepage)
	fmt.Fprintf(&builder, "Description: %s\n", control.Description)

	for _, line := range control.LongDescription {

		if line == "" {
			fmt.Fprint(&builder, " .\n")
		} else {
			fmt.Fprintf(&builder, " %s\n", line)
		}

	}

	return builder.String()

}

func (control *Control) Write(directory string) error {

	path := filepath.Join(directory, "control")
	err0 := os.MkdirAll(directory, 0755)

	if err0 == nil {
		return os.WriteFile(path, []byte(control.Content()), 0644)
	} else {
		return fmt.Errorf("packaging.Control.Write: Cannot create %s.", directory)
	}

}
