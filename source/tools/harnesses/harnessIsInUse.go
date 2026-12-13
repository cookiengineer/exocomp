package harnesses

import agents_roles "exocomp/agents"

func harnessIsInUse(name string) bool {

	for _, agent := range agents_roles.Roles {

		if agent != nil && agent.Harness != nil && agent.Harness.Name == name {
			return true
		}

	}

	return false

}
