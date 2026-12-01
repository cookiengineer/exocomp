package capabilities

import "fmt"
import "path/filepath"
import "strings"

// normalizeProgramSource validates a sandbox-relative source path used by the
// programs.Define capability. It deliberately does not touch the filesystem;
// programs.Define resolves the path inside the sandbox and checks existence.
func normalizeProgramSource(scope string) (string, error) {

	cleaned := filepath.Clean(strings.TrimSpace(scope))

	if cleaned == "" || cleaned == "." {
		return "", fmt.Errorf("capabilities.Normalize: Invalid scope: Source path is empty.")
	} else if filepath.IsAbs(cleaned) == true {
		return "", fmt.Errorf("capabilities.Normalize: Invalid scope \"%s\": Source path must be relative.", scope)
	} else if cleaned == ".." || strings.HasPrefix(cleaned, ".."+string(filepath.Separator)) == true {
		return "", fmt.Errorf("capabilities.Normalize: Invalid scope \"%s\": Source path must stay inside the sandbox.", scope)
	}

	for _, part := range strings.Split(cleaned, string(filepath.Separator)) {

		if strings.EqualFold(part, ".exocomp") == true {
			return "", fmt.Errorf("capabilities.Normalize: Invalid scope \"%s\": Source path is not allowed.", scope)
		}

	}

	return cleaned, nil

}
