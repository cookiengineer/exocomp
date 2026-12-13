package types

import utils_fmt "exocomp/utils/fmt"
import "path/filepath"
import "strings"

func validateHarnessSandbox(value string) bool {

	if value == "" || value == "." {
		return true
	} else if filepath.IsAbs(value) == true {
		return false
	} else if value == ".." || strings.HasPrefix(value, ".."+string(filepath.Separator)) == true {
		return false
	} else if utils_fmt.FormatFilePath(value) != value {
		return false
	} else {

		for _, part := range strings.Split(value, string(filepath.Separator)) {

			if strings.EqualFold(part, ".exocomp") == true {
				return false
			}

		}

		return true

	}

}
