package agents

import "exocomp/types"
import utils_findings "exocomp/utils/findings"
import "fmt"
import "strings"

func formatAgentTrace(agent *types.Agent, limit int) string {

	lines := make([]string, 0, limit)

	if agent != nil {

		for index := len(agent.Messages) - 1; index >= 0 && len(lines) < limit; index-- {

			message := agent.Messages[index]

			if message == nil {
				continue
			}

			if message.Role == "assistant" {

				content := utils_findings.LimitText(utils_findings.RedactSecrets(message.Content), 300)

				if content != "" {
					lines = append(lines, "- assistant: "+content)
				}

				for _, tool_call := range message.ToolCalls {

					if len(lines) >= limit {
						break
					}

					arguments := utils_findings.LimitText(utils_findings.RedactSecrets(string(tool_call.Function.ArgumentsRaw)), 200)
					lines = append(lines, fmt.Sprintf("- call %s: %s", tool_call.Function.Name, arguments))

				}

			} else if message.Role == "tool" {

				tool_name := message.ToolName

				if tool_name == "" {
					tool_name = "tool"
				}

				content := utils_findings.LimitText(utils_findings.RedactSecrets(message.Content), 300)
				lines = append(lines, fmt.Sprintf("- %s: %s", tool_name, content))

			}

		}

	}

	for left, right := 0, len(lines)-1; left < right; left, right = left+1, right-1 {
		lines[left], lines[right] = lines[right], lines[left]
	}

	if len(lines) == 0 {
		return "- No tool activity yet."
	} else {
		return strings.Join(lines, "\n")
	}

}
