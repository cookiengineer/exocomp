package agents

import "exocomp/schemas"
import "encoding/json"
import "fmt"
import "strings"

// parseSummaryOutput inspects the summarizer's JSONL transcript and returns the
// summary. It prefers the agents.Quit work report and falls back to the last
// assistant message. ContextUsage heartbeats and other protocol lines are
// ignored.
func parseSummaryOutput(output string) (string, error) {

	report := ""
	assistant := ""

	for _, raw := range strings.Split(output, "\n") {

		line := strings.TrimSpace(raw)

		if strings.HasPrefix(line, "schemas.Message:") == false {
			continue
		}

		message := schemas.Message{}
		err := json.Unmarshal([]byte(strings.TrimSpace(line[16:])), &message)

		if err != nil {
			continue
		}

		content := strings.TrimSpace(message.Content)

		if message.Role == "tool" && strings.HasPrefix(content, "agents.Quit: Work Report\n") == true {
			report = strings.TrimSpace(strings.TrimPrefix(content, "agents.Quit: Work Report\n"))
		} else if message.Role == "assistant" && content != "" {
			assistant = content
		}

	}

	if report != "" {
		return report, nil
	} else if assistant != "" {
		return assistant, nil
	} else {
		return "", fmt.Errorf("agents.Summarize: Cannot parse summary.")
	}

}
