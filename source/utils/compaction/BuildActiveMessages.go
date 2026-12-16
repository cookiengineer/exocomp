package compaction

import "exocomp/schemas"
import "exocomp/types"

func BuildActiveMessages(messages []*schemas.Message, state *types.CompactionState) []*schemas.Message {

	system_messages := make([]*schemas.Message, 0)
	other_messages := make([]*schemas.Message, 0)

	for _, message := range messages {

		if message == nil {
			continue
		} else if message.Role == "system" {
			system_messages = append(system_messages, message)
		} else {
			other_messages = append(other_messages, message)
		}

	}

	start := 0
	summary := ""

	if state != nil {

		summary = state.Summary
		start = state.SummarizedCount

		if start < 0 {
			start = 0
		}

		if start > len(other_messages) {
			start = len(other_messages)
		}

	}

	result := make([]*schemas.Message, 0, len(system_messages)+len(other_messages)-start+1)
	result = append(result, system_messages...)

	if checkpoint := CheckpointMessage(summary); checkpoint != nil {
		result = append(result, checkpoint)
	}

	if start < len(other_messages) {
		result = append(result, other_messages[start:]...)
	}

	return result

}
