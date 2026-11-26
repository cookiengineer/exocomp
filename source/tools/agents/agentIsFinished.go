package agents

import "exocomp/types"

func agentIsFinished(agent *types.Agent) bool {

	if agent == nil {
		return true
	} else {
		return agent.Status == "finished" || agent.Status == "failed" || agent.Status == "fired"
	}

}
