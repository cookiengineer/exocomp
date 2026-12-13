package agents

import "exocomp/harnesses"
import "exocomp/providers"
import "exocomp/schemas"
import "exocomp/types"
import "strings"
import "time"

func NewAgent(config *types.Config) *types.Agent {

	role := config.Role

	if role == "" {
		role = "software-lead"
	}

	if config.Playground != "" {

		_ = harnesses.LoadPlayground(config.Playground)
		_ = LoadPlayground(config.Playground)

	}

	template, ok := Roles[role]

	if ok == true && template != nil && template.Harness != nil && (config.Harness == "" || template.Harness.Name == config.Harness) {

		name := strings.TrimSpace(config.Name)

		if name == "" {
			name = template.Name
		}

		model := strings.TrimSpace(config.Model)

		if model == "" {
			model = template.Model
		}

		preset := providers.NewProvider(model)

		if preset != nil {

			provider, ok := config.Providers[model]

			if ok == true {

				if provider.URL == nil {
					provider.URL = preset.URL
				}

				if provider.Alias == "" {
					provider.Alias = preset.Alias
				}

				if provider.Pricing == (types.Pricing{}) {
					provider.Pricing = preset.Pricing
				}

				config.Providers[model] = provider

			}

		}

		temperature := config.Temperature

		if temperature == 0.0 {
			temperature = template.Temperature
		}

		prompt := renderPrompt(name, role, template.Prompt)
		status := ""

		if IsCoordinatorRole(role) == true {
			status = "planning"
		} else {
			status = "working"
		}

		return &types.Agent{
			Harness:     template.Harness.Clone(),
			Name:        name,
			Description: template.Description,
			Role:        template.Role,
			Model:       model,
			Prompt:      prompt,
			Temperature: temperature,
			Messages:    renderMessages(prompt),
			Sandbox:     config.Sandbox,
			Status:      status,
			StartedAt:   schemas.NewDatetime(),
			FinishedAt: schemas.Datetime{
				Time: time.Time{},
			},
		}

	} else {

		return nil

	}

}
