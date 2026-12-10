package harness

import "exocomp/schemas"
import "fmt"
import "strings"

func resolveString(value string, request *schemas.ChatRequest, variables map[string]string, agent_name string) string {

	result := value

	for key, variable := range variables {
		result = strings.ReplaceAll(result, "{{"+key+"}}", variable)
	}

	hired := make([]string, 0)
	last_question_id := ""
	last_question := ""
	last_capabilities := ""
	last_tool_result := ""
	last_finding_id := ""

	for _, message := range request.Messages {

		if message == nil {
			continue
		}

		if message.Role == "tool" {

			last_tool_result = message.Content

			if matches := hirePattern.FindStringSubmatch(message.Content); len(matches) == 2 {
				hired = append(hired, matches[1])
			}

			if matches := findingPattern.FindStringSubmatch(message.Content); len(matches) == 2 {
				last_finding_id = matches[1]
			}

			if strings.Contains(message.Content, "QuestionID:") == true {

				if matches := questionIDPattern.FindStringSubmatch(message.Content); len(matches) == 2 {
					last_question_id = matches[1]
				}

				for _, line := range strings.Split(message.Content, "\n") {

					if strings.Contains(line, "Question: ") == true {

						if matches := questionTextPattern.FindStringSubmatch(strings.TrimSpace(line)); len(matches) == 2 {
							last_question = strings.TrimSpace(matches[1])
						}

					}

				}

				if matches := questionCapabilitiesPattern.FindStringSubmatch(message.Content); len(matches) == 2 {
					last_capabilities = matches[1]
				}

			}

		}

	}

	if len(hired) > 0 {

		result = strings.ReplaceAll(result, "{{last_hired}}", hired[len(hired)-1])

		for index, name := range hired {
			result = strings.ReplaceAll(result, fmt.Sprintf("{{hired[%d]}}", index), name)
		}

	}

	result = strings.ReplaceAll(result, "{{last_question_id}}", last_question_id)
	result = strings.ReplaceAll(result, "{{last_question}}", last_question)
	result = strings.ReplaceAll(result, "{{last_question_capabilities}}", last_capabilities)
	result = strings.ReplaceAll(result, "{{last_tool_result}}", last_tool_result)
	result = strings.ReplaceAll(result, "{{last_finding_id}}", last_finding_id)
	result = strings.ReplaceAll(result, "{{agent_name}}", agent_name)

	return result

}
