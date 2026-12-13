package agents

import "sort"

// BuiltinNames returns the sorted names of the embedded agent templates.
func BuiltinNames() []string {

	result := make([]string, 0, len(builtins))

	for role := range builtins {
		result = append(result, role)
	}

	sort.Strings(result)

	return result

}
