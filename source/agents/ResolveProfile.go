package agents

import "exocomp/harnesses"
import "exocomp/types"
import "fmt"

func ResolveProfile(profile *types.AgentProfile) (*types.Agent, error) {

	if profile == nil {
		return nil, fmt.Errorf("agents.ResolveProfile: Profile is nil.")
	} else {

		var harness *types.Harness = nil

		if profile.Harness != "" {
			harness = harnesses.Get(profile.Harness)
		} else {
			harness = &types.Harness{
				Name:            profile.Role,
				Description:     profile.Description,
				AllowedTools:    append([]string(nil), profile.AllowedTools...),
				AllowedPrograms: append([]string(nil), profile.AllowedPrograms...),
				AllowedImages:   append([]string(nil), profile.AllowedImages...),
			}
		}

		if harness == nil {
			return nil, fmt.Errorf("agents.ResolveProfile: Unknown harness \"%s\".", profile.Harness)
		} else {

			agent := &types.Agent{
				Harness:     harness,
				Name:        profile.Name,
				Description: profile.Description,
				Role:        profile.Role,
				Model:       profile.Model,
				Prompt:      profile.Prompt,
				Temperature: profile.Temperature,
			}

			err := agent.Validate()

			if err == nil {
				return agent, nil
			} else {
				return nil, fmt.Errorf("agents.ResolveProfile: %s", err.Error())
			}

		}

	}

}
