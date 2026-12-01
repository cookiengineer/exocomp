package packaging

import "fmt"

func ValidateNativePackages(packages []NativePackage) error {

	if len(packages) > 0 {

		for _, pkg := range packages {

			if pkg.Name != "" {

				commands := make(map[string]bool)

				for _, command := range pkg.Commands {

					if command == "" {
						return fmt.Errorf("packaging.ValidateNativePackages: Empty command for %q.", pkg.Name)
					} else if commands[command] == true {
						return fmt.Errorf("packaging.ValidateNativePackages: Duplicate command %q for %q.", command, pkg.Name)
					}

					commands[command] = true

				}

				required := make(map[string]bool)

				for _, dependant := range pkg.RequiredBy {

					if isValidDependant(dependant) == false {
						return fmt.Errorf("packaging.ValidateNativePackages: Invalid dependant %q for %q.", dependant, pkg.Name)
					} else if required[dependant] == true {
						return fmt.Errorf("packaging.ValidateNativePackages: Duplicate required dependant %q for %q.", dependant, pkg.Name)
					}

					required[dependant] = true

				}

				optional := make(map[string]bool)

				for _, dependant := range pkg.OptionalBy {

					if isValidDependant(dependant) == false {
						return fmt.Errorf("packaging.ValidateNativePackages: Invalid dependant %q for %q.", dependant, pkg.Name)
					} else if optional[dependant] == true {
						return fmt.Errorf("packaging.ValidateNativePackages: Duplicate optional dependant %q for %q.", dependant, pkg.Name)
					} else if required[dependant] == true {
						return fmt.Errorf("packaging.ValidateNativePackages: Dependant %q is both required and optional for %q.", dependant, pkg.Name)
					}

					optional[dependant] = true

				}

			} else {
				return fmt.Errorf("packaging.ValidateNativePackages: Empty package name.")
			}

		}

		return nil

	} else {
		return fmt.Errorf("packaging.ValidateNativePackages: Manifest is empty.")
	}

}
