package interaction

import "strings"

func sortNameBefore(items []Item, prefix string, a int, b int) bool {

	a_prefix := strings.HasPrefix(strings.ToLower(items[a].Value), prefix)
	b_prefix := strings.HasPrefix(strings.ToLower(items[b].Value), prefix)

	if a_prefix != b_prefix {
		return a_prefix
	} else {
		return items[a].Value < items[b].Value
	}

}
