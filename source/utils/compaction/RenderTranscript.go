package compaction

import "exocomp/schemas"
import "fmt"
import "strings"

func RenderTranscript(messages []*schemas.Message, max_message_chars int) string {

	blocks := make([]string, 0)

	for _, message := range messages {

		if message == nil || message.Role == "system" {
			continue
		}

		switch message.Role {

		case "user":
			content := truncateContent(strings.TrimSpace(message.Content), max_message_chars)
			blocks = append(blocks, "[user]\n"+content)

		case "assistant":

			lines := make([]string, 0)
			content := truncateContent(strings.TrimSpace(message.Content), max_message_chars)

			if content != "" {
				lines = append(lines, content)
			}

			if reasoning := truncateContent(strings.TrimSpace(message.ReasoningContent), max_message_chars); reasoning != "" {
				lines = append(lines, "[reasoning]\n"+reasoning)
			}

			if len(message.ToolCalls) > 0 {

				lines = append(lines, "[tool calls]")

				for _, tool_call := range message.ToolCalls {

					name, err := tool_call.GetName()

					if err != nil {
						name = tool_call.Function.Name
					}

					arguments := strings.TrimSpace(string(tool_call.Function.ArgumentsRaw))

					if arguments == "" {
						arguments = "{}"
					}

					lines = append(lines, fmt.Sprintf("- %s %s (id=%s)", name, truncateContent(arguments, max_message_chars), tool_call.ID))

				}

			}

			blocks = append(blocks, "[assistant]\n"+strings.Join(lines, "\n"))

		case "tool":

			name := message.ToolName

			if name == "" {
				name = "tool"
			}

			content := truncateContent(strings.TrimSpace(message.Content), max_message_chars)
			blocks = append(blocks, fmt.Sprintf("[tool] %s (id=%s)\n%s", name, message.ToolCallID, content))

		default:
			content := truncateContent(strings.TrimSpace(message.Content), max_message_chars)
			blocks = append(blocks, fmt.Sprintf("[%s]\n%s", message.Role, content))

		}

	}

	return strings.Join(blocks, "\n\n")

}
