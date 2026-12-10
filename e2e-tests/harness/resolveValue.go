package harness

import "exocomp/schemas"
import "encoding/json"
import "strings"

func resolveValue(value any, request *schemas.ChatRequest, variables map[string]string, agent_name string) any {

	switch typed := value.(type) {

	case string:

		whole := strings.TrimSpace(typed)
		resolved := resolveString(typed, request, variables, agent_name)

		if strings.HasPrefix(whole, "{{") == true && strings.HasSuffix(whole, "}}") == true {

			var decoded any

			if json.Unmarshal([]byte(resolved), &decoded) == nil {
				return decoded
			}

		}

		return resolved

	case []any:

		result := make([]any, 0, len(typed))

		for _, item := range typed {
			result = append(result, resolveValue(item, request, variables, agent_name))
		}

		return result

	case map[string]any:

		result := make(map[string]any, len(typed))

		for key, item := range typed {
			result[key] = resolveValue(item, request, variables, agent_name)
		}

		return result

	default:
		return value

	}

}
