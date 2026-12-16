package tokens

import "exocomp/schemas"

func EstimateMessages(messages []*schemas.Message) int {

	result := int(0)

	for _, message := range messages {

		if message == nil {
			continue
		} else {

			result += 4 // {"role","content","tool_name"}
			result += EstimateTokens(message.Role)

			if message.Content != "" {
				result += EstimateTokens(message.Content)
			}

			if message.ToolName != "" {
				result += EstimateTokens(message.ToolName)
			}

			if len(message.ToolCalls) > 0 {

				for _, tool_call := range message.ToolCalls {

					result += 8 // {"tool_call":{"id","type","name","arguments"}}

					result += EstimateTokens(tool_call.ID)
					result += EstimateTokens(tool_call.Type)
					result += EstimateTokens(tool_call.Function.Name)

					if len(tool_call.Function.ArgumentsRaw) > 0 {
						result += EstimateBytes(tool_call.Function.ArgumentsRaw)
					}

				}

			}

		}
	}

	return result

}
