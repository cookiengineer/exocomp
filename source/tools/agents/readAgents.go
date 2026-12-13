package agents

import agents_roles "exocomp/agents"
import "fmt"

func readAgents(tool *Agents) error {

	if tool.Playground != "" {

		err := agents_roles.LoadPlayground(tool.Playground)

		if err == nil {
			return nil
		} else {
			return fmt.Errorf("agents.Read: %s", err.Error())
		}

	} else {
		return fmt.Errorf("agents.Read: Invalid tool playground.")
	}

}
