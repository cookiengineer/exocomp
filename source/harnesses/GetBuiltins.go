package harnesses

import "exocomp/types"

// GetBuiltins returns a copy of the embedded harness manifests. Callers may
// modify the returned map and harnesses without changing the compile-time
// catalog.
func GetBuiltins() map[string]*types.Harness {

	result := make(map[string]*types.Harness, len(builtins))

	for name, harness := range builtins {
		result[name] = harness.Clone()
	}

	return result

}
