package agents

import utils_fmt "exocomp/utils/fmt"
import "fmt"
import "strings"

func normalizeWaitRequest(tool *Agents, names []string, mode string, timeout_seconds int) ([]string, string, int, error) {

	if len(names) > 0 {

		mode = strings.ToLower(strings.TrimSpace(mode))

		if mode == "" {
			mode = "all"
		}

		if mode == "any" || mode == "all" {

			if timeout_seconds < 0 {
				timeout_seconds = 0
			} else if timeout_seconds > 300 {
				timeout_seconds = 300
			}

			normalized := make([]string, 0, len(names))

			tool.mutex.Lock()

			for _, raw_name := range names {

				name := utils_fmt.FormatAgentName(raw_name)

				if _, ok := tool.contents[name]; ok == true {

					normalized = append(normalized, name)

				} else {

					tool.mutex.Unlock()
					return nil, "", 0, fmt.Errorf("agents.Wait: Agent \"%s\" didn't work for us!", name)

				}

			}

			tool.mutex.Unlock()

			return normalized, mode, timeout_seconds, nil

		} else {
			return nil, "", 0, fmt.Errorf("agents.Wait: Invalid parameter \"mode\".")
		}

	} else {
		return nil, "", 0, fmt.Errorf("agents.Wait: Invalid parameter \"names\" is empty.")
	}

}
