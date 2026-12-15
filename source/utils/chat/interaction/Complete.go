package interaction

import "strings"

// Complete returns the completion rows for the input. The terminal UI defined
// this policy first: tool and command names complete before whitespace, and
// unassigned tool parameters complete after a known tool name.
func Complete(tools []Tool, input string) []Item {

	if strings.HasPrefix(input, "/") == false {
		return []Item{}
	} else {

		content := strings.TrimPrefix(input, "/")

		if strings.ContainsAny(content, " \t\n") == true {
			return completeParameters(tools, content)
		} else {
			return completeNames(tools, content)
		}

	}

}
