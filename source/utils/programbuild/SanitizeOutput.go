package programbuild

import "os"
import "strings"

func SanitizeOutput(output string, build_dir string, sandbox string) string {

	output = strings.ReplaceAll(output, build_dir, ".")

	if sandbox != "" {
		output = strings.ReplaceAll(output, sandbox, ".")
	}

	if temp := os.TempDir(); temp != "" {
		output = strings.ReplaceAll(output, temp, "<tmp>")
	}

	if home, err := os.UserHomeDir(); err == nil && home != "" {
		output = strings.ReplaceAll(output, home, "~")
	}

	if len(output) > 8192 {
		output = output[0:8192]
	}

	return strings.TrimSpace(output)

}
