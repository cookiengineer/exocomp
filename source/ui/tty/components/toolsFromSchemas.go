package components

import "exocomp/schemas"
import "exocomp/utils/chat/interaction"

func toolsFromSchemas(tools []schemas.Tool) []interaction.Tool {

	result := make([]interaction.Tool, 0, len(tools))

	for _, tool := range tools {

		required := make(map[string]bool, len(tool.Function.Parameters.Required))

		for _, name := range tool.Function.Parameters.Required {
			required[name] = true
		}

		parameters := make([]interaction.Parameter, 0, len(tool.Function.Parameters.Properties))

		for name, property := range tool.Function.Parameters.Properties {
			parameters = append(parameters, interaction.Parameter{
				Name:        name,
				Description: property.Description,
				Type:        property.Type,
				Required:    required[name],
			})
		}

		result = append(result, interaction.Tool{
			Name:        tool.Function.Name,
			Description: tool.Function.Description,
			Parameters:  parameters,
		})

	}

	return result

}
