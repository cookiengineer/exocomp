package html

import "exocomp-app/schemas"
import "sort"
import "strings"

func toolCallPreview(tool_call schemas.ToolCall) string {

	arguments, err := tool_call.GetArguments()

	if err == nil {

		keys := make([]string, 0, len(arguments))

		for key := range arguments {
			keys = append(keys, key)
		}

		if len(keys) > 0 {

			sort.Strings(keys)
			key := keys[0]
			value := fmtValue(arguments[key])

			return key + "=" + strings.Join(strings.Fields(value), " ")

		}

	}

	return strings.Join(strings.Fields(string(tool_call.Function.ArgumentsRaw)), " ")

}
