package programs

import utils_sandbox "exocomp/utils/sandbox"
import "fmt"

func resolveDefineSource(tool *Programs, source string) (string, string, error) {

	source_rel, err0 := utils_sandbox.CheckPath(tool.Sandbox, source)

	if err0 == nil {

		source_abs, err1 := utils_sandbox.ResolvePath(tool.Sandbox, source)

		if err1 == nil {

			return source_rel, source_abs, nil
		} else {
			return source_rel, "", fmt.Errorf("programs.Define: Cannot resolve source \"%s\".", source_rel)
		}

	} else {
		return "", "", fmt.Errorf("programs.Define: Cannot resolve source \"%s\".", source)
	}

}
