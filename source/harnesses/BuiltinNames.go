package harnesses

import "sort"

// BuiltinNames returns the sorted names of the embedded harness manifests.
func BuiltinNames() []string {

	result := make([]string, 0, len(builtins))

	for name := range builtins {
		result = append(result, name)
	}

	sort.Strings(result)

	return result

}
