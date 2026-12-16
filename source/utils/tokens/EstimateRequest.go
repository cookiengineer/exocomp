package tokens

import "exocomp/schemas"
import "encoding/json"

func EstimateRequest(messages []*schemas.Message, tools []schemas.Tool) int {

	result := EstimateMessages(messages)

	if len(tools) > 0 {

		encoded, err := json.Marshal(tools)

		if err == nil {
			result += EstimateBytes(encoded)
		}

	}

	return result

}
