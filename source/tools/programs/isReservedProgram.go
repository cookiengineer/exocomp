package programs

import agents_roles "exocomp/agents"
import "slices"

func isReservedProgram(name string) bool {

	if slices.Contains(bundledProgramNames(), name) == true || slices.Contains(hostProgramNames(), name) == true {

		return true

	} else {

		for _, agent := range agents_roles.Roles {

			if agent != nil && slices.Contains(agent.AllowedPrograms, name) == true {
				return true
			}

		}

		return false

	}

}
