package agents

import "exocomp/schemas"
import "exocomp/types"
import "encoding/json"
import "strings"
import "time"

func handleProcessJSONLine(tool *Agents, name string, line []byte) {

	tool.mutex.Lock()
	defer tool.mutex.Unlock()

	process, ok := tool.processes[name]

	if ok == true {
		process.last_write = time.Now()
	}

	text := strings.TrimRight(string(line), "\n")

	if strings.HasPrefix(text, "schemas.Message:") == true {

		buffer := []byte(text[16:])
		message := schemas.Message{}

		err := json.Unmarshal(buffer, &message)

		if err == nil {

			agent, ok1 := tool.contents[name]

			if ok1 == true {
				agent.Messages = append(agent.Messages, &message)
			}

		}

	} else if strings.HasPrefix(text, "types.ContextUsage:") == true {

		buffer := []byte(text[19:])
		usage := types.ContextUsage{}

		err := json.Unmarshal(buffer, &usage)

		if err == nil {

			agent, ok1 := tool.contents[name]

			if ok1 == true {

				agent.ContextUsage.Length = usage.Length
				agent.ContextUsage.Tokens = usage.Tokens

			}

		}

	} else if strings.HasPrefix(text, "types.Question:") == true {

		buffer := []byte(text[15:])
		question := types.Question{}

		err := json.Unmarshal(buffer, &question)

		if err == nil {

			if question.Agent == "" {
				question.Agent = name
			}

			tool.pending[tool.pendingKey(name, question.ID)] = &question

		}

	} else if strings.HasPrefix(text, "types.QuestionDone:") == true {

		buffer := []byte(text[19:])
		done := types.QuestionDone{}

		err := json.Unmarshal(buffer, &done)

		if err == nil {
			delete(tool.pending, tool.pendingKey(name, done.ID))
		}

	}

}
