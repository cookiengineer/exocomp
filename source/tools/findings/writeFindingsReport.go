package findings

import utils_fs "exocomp/utils/fs"
import utils_sandbox "exocomp/utils/sandbox"
import "fmt"
import "path/filepath"

func writeFindingsReport(tool *Findings, report string) error {

	resolved, err0 := utils_sandbox.ResolvePath(tool.Playground, filepath.Join(".exocomp", "findings", "report.md"))

	if err0 == nil {

		if err1 := utils_fs.WriteFileAtomic(resolved, []byte(report), 0600); err1 == nil {
			return nil
		} else {
			return fmt.Errorf("Cannot write findings report.")
		}

	} else {
		return fmt.Errorf("Cannot resolve findings report.")
	}

}
