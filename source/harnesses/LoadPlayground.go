package harnesses

import "fmt"
import "strings"

func LoadPlayground(playground string) error {

	if playground == "" {
		return nil
	} else {

		errors := make([]string, 0)
		errors = append(errors, loadHarnessFolder(playground, "harnesses")...)
		errors = append(errors, loadHarnessFolder(playground, ".exocomp/harnesses")...)

		if len(errors) > 0 {
			return fmt.Errorf("harnesses.LoadPlayground: %s", strings.Join(errors, " | "))
		} else {
			return nil
		}

	}

}
