package interaction

import "strings"

func findTool(tools []Tool, name string) (Tool, bool) {

	for _, tool := range tools {
		if strings.EqualFold(strings.TrimSpace(tool.Name), strings.TrimSpace(name)) == true {
			return tool, true
		}
	}

	return Tool{}, false

}
