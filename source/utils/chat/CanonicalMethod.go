package chat

import "exocomp/types"

// CanonicalMethod returns the exact method name registered on the tool.
// Models sometimes emit "read_symbol" or "Readsymbol" instead of "ReadSymbol";
// matching on the normalized form keeps the tool dispatch stable.
func CanonicalMethod(tool types.Tool, requested string) (string, bool) {

	if tool == nil {
		return "", false
	}

	if tool.HasMethod(requested) == true {
		return requested, true
	}

	normalized := NormalizeMethod(requested)

	for _, schema := range tool.Schemas() {

		name := schema.Function.Name
		index := -1

		for i := 0; i < len(name); i++ {
			if name[i] == '.' {
				index = i
				break
			}
		}

		if index != -1 && index+1 < len(name) {

			candidate := name[index+1:]

			if NormalizeMethod(candidate) == normalized {
				return candidate, true
			}

		}

	}

	return "", false

}
