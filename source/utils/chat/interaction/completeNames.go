package interaction

import "sort"
import "strings"

func completeNames(tools []Tool, content string) []Item {

	prefix := strings.ToLower(content)
	result := make([]Item, 0)

	for _, tool := range tools {

		if prefix == "" || strings.Contains(strings.ToLower(tool.Name), prefix) == true {
			result = append(result, Item{
				Kind:        "tool",
				Value:       tool.Name,
				Description: tool.Description,
			})
		}

	}

	sort.SliceStable(result, func(a int, b int) bool {
		return sortNameBefore(result, prefix, a, b)
	})

	if len(result) > 12 {
		result = result[0:12]
	}

	return appendBuiltins(result, prefix)

}
