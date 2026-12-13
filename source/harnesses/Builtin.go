package harnesses

import "exocomp/types"

// Builtin returns a copy of one embedded harness manifest.
func Builtin(name string) *types.Harness {

	if harness, ok := builtins[name]; ok == true {
		return harness.Clone()
	} else {
		return nil
	}

}
