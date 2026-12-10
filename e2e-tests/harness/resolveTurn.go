package harness

import "exocomp/schemas"

func resolveTurn(turn Turn, request *schemas.ChatRequest, variables map[string]string, agent_name string) Turn {

	result := Turn{
		DelayMS:   turn.DelayMS,
		Content:   resolveString(turn.Content, request, variables, agent_name),
		ToolCalls: make([]ToolCallSpec, 0, len(turn.ToolCalls)),
	}

	for _, spec := range turn.ToolCalls {

		resolved := make(map[string]any, len(spec.Arguments))

		for key, value := range spec.Arguments {
			resolved[key] = resolveValue(value, request, variables, agent_name)
		}

		result.ToolCalls = append(result.ToolCalls, ToolCallSpec{
			Name:      spec.Name,
			Arguments: resolved,
		})

	}

	return result

}
