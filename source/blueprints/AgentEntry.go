package blueprints

import "exocomp/types"

// AgentEntry is one agent definition with its provenance.
type AgentEntry struct {
	Agent   *types.Agent
	Source  Source
	Builtin bool
}
