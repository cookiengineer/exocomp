package interaction

import "strings"

func appendBuiltins(result []Item, prefix string) []Item {

	for _, builtin := range Builtins {

		name := strings.TrimPrefix(builtin.Name, "/")

		if prefix == "" || strings.HasPrefix(strings.ToLower(name), prefix) == true {
			result = append(result, Item{
				Kind:        "command",
				Value:       builtin.Name,
				Description: builtin.Description,
			})
		}

	}

	return result

}
