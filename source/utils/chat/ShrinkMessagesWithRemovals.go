package chat

import "exocomp/schemas"
import "encoding/json"
import "strings"

func ShrinkMessagesWithRemovals(messages []*schemas.Message) ([]*schemas.Message, []int) {

	records := make([]*mappedMessage, 0)
	by_id := make(map[string]*mappedMessage)

	for m, message := range messages {

		if message == nil {
			continue
		} else if message.Role == "assistant" {

			for t, tool_call := range message.ToolCalls {

				tool_id, err0 := tool_call.GetID()
				tool_name, err1 := tool_call.GetName()
				arguments, err2 := tool_call.GetArguments()

				if err0 == nil && err1 == nil && err2 == nil && tool_id != "" {

					encoded, err3 := json.Marshal(arguments)

					if err3 == nil {

						record := &mappedMessage{
							AssistantIndex: m,
							ToolCallIndex:  t,
							ResultIndex:    -1,
							Key:            tool_name + "\x00" + string(encoded),
						}

						records = append(records, record)
						by_id[tool_id] = record

					}

				}

			}

		} else if message.Role == "tool" {

			record, ok := by_id[message.ToolCallID]

			if ok == true && record.ResultIndex == -1 {

				record.ResultIndex = m
				record.Failed = strings.HasPrefix(strings.TrimSpace(message.Content), "Error:")

			}

		}

	}

	remove_results := make(map[int]bool)
	remove_calls := make(map[int]map[int]bool)

	for _, record := range records {

		if record.Failed == true && record.ResultIndex != -1 {

			superseded := false

			for _, other := range records {

				if other != record && other.Key == record.Key && other.Failed == false && other.ResultIndex != -1 {

					if other.AssistantIndex > record.AssistantIndex || (other.AssistantIndex == record.AssistantIndex && other.ToolCallIndex > record.ToolCallIndex) {

						superseded = true
						break

					}

				}

			}

			if superseded == true {

				remove_results[record.ResultIndex] = true

				if remove_calls[record.AssistantIndex] == nil {
					remove_calls[record.AssistantIndex] = make(map[int]bool)
				}

				remove_calls[record.AssistantIndex][record.ToolCallIndex] = true

			}

		}

	}

	result := messages
	removed := make([]int, 0)

	if len(remove_results) > 0 || len(remove_calls) > 0 {

		rebuilt := make([]*schemas.Message, 0, len(messages))

		for m, message := range messages {

			if remove_results[m] == false {

				if indices, ok := remove_calls[m]; ok == true && message != nil {

					clone := *message
					tool_calls := make([]schemas.ToolCall, 0, len(message.ToolCalls))

					for t, tool_call := range message.ToolCalls {

						if indices[t] == false {
							tool_calls = append(tool_calls, tool_call)
						}

					}

					clone.ToolCalls = tool_calls

					if len(tool_calls) > 0 || strings.TrimSpace(clone.Content) != "" || strings.TrimSpace(clone.ReasoningContent) != "" {
						rebuilt = append(rebuilt, &clone)
					} else {
						removed = append(removed, m)
					}

				} else {
					rebuilt = append(rebuilt, message)
				}

			} else {
				removed = append(removed, m)
			}

		}

		result = rebuilt

	}

	return result, removed

}
