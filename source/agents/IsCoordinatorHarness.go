package agents

import "exocomp/types"

// IsCoordinatorHarness reports whether a harness exposes coordinator-only tools.
func IsCoordinatorHarness(harness *types.Harness) bool {

	if harness == nil {
		return false
	} else {

		for _, tool_name := range harness.AllowedTools {

			if IsCoordinatorTool(tool_name) == true {
				return true
			}

		}

		return false

	}

}
