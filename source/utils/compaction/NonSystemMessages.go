package compaction

import "exocomp/schemas"

func NonSystemMessages(messages []*schemas.Message) []*schemas.Message {

	result := make([]*schemas.Message, 0)

	for _, message := range messages {

		if message != nil && message.Role != "system" {
			result = append(result, message)
		}

	}

	return result

}
