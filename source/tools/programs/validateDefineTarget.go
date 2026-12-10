package programs

import "exocomp/types"
import utils_programbuild "exocomp/utils/programbuild"
import "fmt"
import "os"
import "path/filepath"
import "strings"

func validateDefineTarget(tool *Programs, source_rel string, source_abs string) (string, bool, error) {

	stat, err0 := os.Stat(source_abs)

	if err0 != nil || stat.Mode().IsRegular() == false || strings.HasSuffix(strings.ToLower(source_abs), ".go") == false {
		return source_rel, false, fmt.Errorf("programs.Define: Source \"%s\" must be a Go file.", source_rel)
	} else {

		source_rel = filepath.Clean(source_rel)

		if tool.Capabilities == nil || tool.Capabilities.Covers(types.Capability{Type: types.CapabilityProgramsDefine, Scope: source_rel}) == false {
			return source_rel, false, fmt.Errorf("programs.Define: Missing programs.Define capability for \"%s\". Request it with humans.AskPermission.", source_rel)
		} else {

			has_external, err1 := utils_programbuild.ValidateSource(source_abs)

			if err1 == nil {

				return source_rel, has_external, nil
			} else {
				return source_rel, false, fmt.Errorf("programs.Define: %s", err1.Error())
			}

		}

	}

}
