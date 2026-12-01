package packaging

import "slices"
import "sort"

func Dependencies(packages []NativePackage, dependant string, is_optional bool) []string {

	result := make([]string, 0)

	for _, pkg := range packages {

		names := pkg.RequiredBy

		if is_optional == true {
			names = pkg.OptionalBy
		}

		if slices.Contains(names, dependant) == true {
			result = append(result, pkg.Name)
		}

	}

	sort.Strings(result)

	return result

}
