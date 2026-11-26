package findings

import "exocomp/types"
import utils_findings "exocomp/utils/findings"

func writeFinding(tool *Findings, finding types.Finding) error {

	return utils_findings.WithStateLock(tool.Playground, "findings", func() error {

		if err0 := readFindingsIndex(tool); err0 == nil {
			return writeFindingLocked(tool, finding)
		} else {
			return err0
		}

	})

}
