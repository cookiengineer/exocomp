package agents

import "fmt"
import "strings"

func LoadPlayground(playground string) error {

	if playground == "" {
		return nil
	} else {

		errors := make([]string, 0)
		errors = append(errors, loadAgentFolder(playground, "agents")...)
		errors = append(errors, loadAgentFolder(playground, ".exocomp/agents")...)

		if len(errors) > 0 {
			return fmt.Errorf("agents.LoadPlayground: %s", strings.Join(errors, " | "))
		} else {
			return nil
		}

	}

}
