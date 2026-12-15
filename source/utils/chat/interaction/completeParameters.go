package interaction

import "sort"
import "strings"

func completeParameters(tools []Tool, content string) []Item {

	parts := strings.Fields(content)

	if len(parts) == 0 {
		return []Item{}
	} else {

		tool, ok := findTool(tools, parts[0])

		if ok == false {
			return []Item{}
		} else {

			assigned := parseAssigned(strings.Join(parts[1:], " "))
			keys := make([]string, 0, len(tool.Parameters))

			for _, parameter := range tool.Parameters {

				_, exists := assigned[strings.ToLower(parameter.Name)]

				if exists == false {
					keys = append(keys, parameter.Name)
				}

			}

			sort.Strings(keys)
			return parameterItems(tool, keys)

		}

	}

}
