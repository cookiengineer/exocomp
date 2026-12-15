package cli

import "encoding/json"
import "strconv"
import "strings"

func parseValue(buffer string) any {

	var value any

	if err := json.Unmarshal([]byte(buffer), &value); err == nil {
		return value
	} else if len(buffer) >= 2 && (buffer[0] == '-' || buffer[0] == '+') {
		if num, err := strconv.Atoi(buffer); err == nil {
			return num
		}
	} else if len(buffer) >= 2 && buffer[0] == '"' && buffer[len(buffer)-1] == '"' {
		return buffer[1 : len(buffer)-1]
	} else if len(buffer) >= 2 && buffer[0] == '\'' && buffer[len(buffer)-1] == '\'' {
		return buffer[1 : len(buffer)-1]
	} else if buffer == "true" {
		return true
	} else if buffer == "false" {
		return false
	} else if buffer == "null" {
		return nil
	}

	trimmed := strings.TrimSpace(buffer)

	if num, err := strconv.Atoi(trimmed); err == nil {
		return num
	} else if num, err := strconv.ParseFloat(trimmed, 64); err == nil {
		return num
	} else {
		return nil
	}

}
