package harness

import "exocomp/engine"
import "exocomp/types"

func prepareConfig(backup *engine.Session, scenario *Scenario, workspace string, mock_url string) *types.Config {

	var config *types.Config

	if backup.Config != nil {
		config = backup.Config
	} else {
		config = types.NewConfig(
			"Peanut Hamper",
			scenario.Lead.Role,
			"mock-model",
			"",
			0.0,
			workspace,
			workspace,
			nil,
			false,
		)
	}

	config.Playground = workspace
	config.Sandbox = workspace
	config.Role = scenario.Lead.Role
	config.Name = stringOrDefault(config.Name, "Peanut Hamper")
	config.Model = stringOrDefault(config.Model, "mock-model")
	config.URL = mockURL(mock_url)

	return config

}
