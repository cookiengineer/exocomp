package html

import "encoding/json"
import "exocomp-app/schemas"
import "strings"

func toolCallContent(tool_call schemas.ToolCall) string {

	arguments, err := tool_call.GetArguments()

	if err == nil {

		bytes, err0 := json.MarshalIndent(arguments, "", "\t")

		if err0 == nil {
			return string(bytes)
		}

	}

	return strings.TrimSpace(string(tool_call.Function.ArgumentsRaw))

}
