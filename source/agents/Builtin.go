package agents

import "exocomp/types"

// Builtin returns a copy of one embedded agent template.
func Builtin(role string) *types.Agent {

	if agent, ok := builtins[role]; ok == true {
		return agent.Clone()
	} else {
		return nil
	}

}
