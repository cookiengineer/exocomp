package packaging

import "fmt"
import "regexp"
import "strings"

func NormalizeVersion(version string) (string, error) {

	trimmed := strings.TrimSpace(version)

	if trimmed != "" {

		matched, err0 := regexp.MatchString(`^[0-9]{4}\.[0-9]{2}\.[0-9]{2}(\.[0-9]+)?$`, trimmed)

		if err0 == nil && matched == true {
			return trimmed, nil
		} else if err0 != nil {
			return "", fmt.Errorf("packaging.NormalizeVersion: Invalid version pattern: %s", err0.Error())
		} else {
			return "", fmt.Errorf("packaging.NormalizeVersion: Version %q must use YYYY.MM.DD.", trimmed)
		}

	} else {
		return "", fmt.Errorf("packaging.NormalizeVersion: Version is empty.")
	}

}
