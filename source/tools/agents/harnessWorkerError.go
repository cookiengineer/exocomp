package agents

import agents_roles "exocomp/agents"
import "exocomp/types"
import "fmt"
import "slices"

func harnessWorkerError(harness *types.Harness) string {

	if harness == nil {
		return "Harness is nil."
	} else {

		for _, tool_name := range harness.AllowedTools {

			if agents_roles.IsCoordinatorTool(tool_name) == true {
				return fmt.Sprintf("Harness \"%s\" contains coordinator tool \"%s\".", harness.Name, tool_name)
			}

		}

		if slices.Contains(harness.AllowedTools, "agents.Quit") == true {
			return ""
		} else {
			return fmt.Sprintf("Harness \"%s\" must allow \"agents.Quit\".", harness.Name)
		}

	}

}
