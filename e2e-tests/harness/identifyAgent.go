package harness

import "exocomp/schemas"
import "strings"

func identifyAgent(request *schemas.ChatRequest) (string, string) {

	for _, message := range request.Messages {

		if message == nil || message.Role != "system" {
			continue
		}

		if strings.Contains(message.Content, "You summarize an earlier conversation") == true {

			return "summarizer", "summarizer"

		} else {

			name := ""
			role := ""

			if matches := agentNamePattern.FindStringSubmatch(message.Content); len(matches) == 2 {
				name = strings.TrimSpace(matches[1])
			}

			if matches := agentRolePattern.FindStringSubmatch(message.Content); len(matches) == 2 {
				role = strings.TrimSpace(matches[1])
			}

			if name != "" && role != "" {
				return name, role
			}

		}

	}

	return "", ""

}
