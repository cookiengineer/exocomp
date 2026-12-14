package agents

import "exocomp/types"

// IsCoordinatorAgent reports whether an agent role or its harness is reserved
// for the main session.
func IsCoordinatorAgent(agent *types.Agent) bool {

	if agent == nil {
		return false
	} else {
		return IsCoordinatorRole(agent.Role) || IsCoordinatorHarness(agent.Harness)
	}

}
