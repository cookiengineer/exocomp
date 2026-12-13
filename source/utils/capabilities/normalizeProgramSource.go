package capabilities

import utils_fs "exocomp/utils/fs"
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
	} else if utils_fs.IsSandboxRelativePath(cleaned) == false {
		return "", fmt.Errorf("capabilities.Normalize: Invalid scope \"%s\": Source path must stay inside the sandbox.", scope)
	} else {
		return cleaned, nil
	}

}
