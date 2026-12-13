package capabilities

import utils_fmt "exocomp/utils/fmt"
import "fmt"
import "strings"

func normalizeHarnessName(scope string) (string, error) {

	trimmed := strings.TrimSpace(scope)

	if trimmed == "" {
		return "", fmt.Errorf("capabilities.Normalize: Invalid scope: Harness name is empty.")
	} else if utils_fmt.FormatHarnessName(trimmed) != trimmed {
		return "", fmt.Errorf("capabilities.Normalize: Invalid scope \"%s\": Harness name contains invalid characters.", scope)
	} else {
		return trimmed, nil
	}

}
