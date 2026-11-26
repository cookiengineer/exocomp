package chromium

import "fmt"
import "os"
import "path/filepath"
import "strings"

func readDevToolsActivePort(user_data_dir string) (string, string, error) {

	buffer, err0 := os.ReadFile(filepath.Join(user_data_dir, "DevToolsActivePort"))

	if err0 == nil {

		lines := strings.Split(strings.TrimSpace(string(buffer)), "\n")

		if len(lines) >= 2 && strings.TrimSpace(lines[0]) != "" && strings.TrimSpace(lines[1]) != "" {
			return strings.TrimSpace(lines[0]), strings.TrimSpace(lines[1]), nil
		} else {
			return "", "", fmt.Errorf("chromium.ReadDevToolsActivePort: Invalid DevToolsActivePort file.")
		}

	} else {
		return "", "", fmt.Errorf("chromium.ReadDevToolsActivePort: DevToolsActivePort file does not exist.")
	}

}
