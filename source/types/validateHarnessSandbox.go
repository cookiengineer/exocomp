package types

import utils_fmt "exocomp/utils/fmt"
import utils_fs "exocomp/utils/fs"

func validateHarnessSandbox(value string) bool {

	if value == "" || value == "." {
		return true
	} else if utils_fmt.FormatFilePath(value) != value {
		return false
	} else {
		return utils_fs.IsSandboxRelativePath(value)
	}

}
