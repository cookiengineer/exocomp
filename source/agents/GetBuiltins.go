package agents

import "exocomp/types"

// GetBuiltins returns a copy of the embedded agent templates. Callers may
// modify the returned map and agents without changing the compile-time catalog.
func GetBuiltins() map[string]*types.Agent {

	result := make(map[string]*types.Agent, len(builtins))

	for role, agent := range builtins {
		result[role] = agent.Clone()
	}

	return result

}
