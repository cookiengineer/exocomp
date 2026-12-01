package packaging

import "slices"
import "sort"

func OptionalDepends(packages []NativePackage, dependant string) []string {

	result := make([]string, 0)

	for _, pkg := range packages {

		if slices.Contains(pkg.OptionalBy, dependant) == true {

			if pkg.Description != "" {
				result = append(result, pkg.Name+": "+pkg.Description)
			} else {
				result = append(result, pkg.Name)
			}

		}

	}

	sort.Strings(result)

	return result

}
