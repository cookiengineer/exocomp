package chat

import "strings"

func IsContextLengthError(status int, body []byte) bool {

	if status == 413 {
		return true
	} else if status != 400 && status != 422 {
		return false
	} else {

		text := strings.ToLower(string(body))
		patterns := []string{
			"context_length_exceeded",
			"context length",
			"context_length",
			"maximum context",
			"too many tokens",
			"prompt is too long",
			"reduce the length",
			"exceeds the available context",
			"input is too long",
			"token limit",
			"request too large",
		}

		for _, pattern := range patterns {

			if strings.Contains(text, pattern) == true {
				return true
			}

		}

		return false

	}

}
