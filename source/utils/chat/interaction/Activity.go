package interaction

import "strings"

// Activity converts a raw controller status into the footer display text and
// activity state shared by both user interfaces.
func Activity(status string) (string, bool) {

	builder := strings.Builder{}

	for _, character := range status {

		if character == '\n' || character == '\r' || character == '\t' {
			builder.WriteRune(' ')
		} else if character >= 32 && character != 127 {
			builder.WriteRune(character)
		}

	}

	trimmed := strings.Join(strings.Fields(builder.String()), " ")

	if trimmed == "" {
		return "Waiting for your instructions", false
	} else {

		lower := strings.ToLower(trimmed)

		if strings.Contains(lower, "waiting for the llm") == true || strings.Contains(lower, "session is busy") == true {
			return "Agent is working…", true
		} else if strings.Contains(lower, "answering human question") == true {
			return "Sending your answer…", true
		} else if strings.HasPrefix(lower, "running ") == true {
			return trimmed, true
		} else {
			return trimmed, false
		}

	}

}
