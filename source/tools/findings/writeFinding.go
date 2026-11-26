package findings

import "exocomp/types"
import utils_findings "exocomp/utils/findings"

func writeFinding(tool *Findings, finding types.Finding) error {

	err0 := utils_findings.WriteFinding(tool.Playground, finding)

	if err0 == nil {

		return utils_findings.WithStateLock(tool.Playground, "findings", func() error {

			if err1 := readFindingsIndex(tool); err1 == nil {

				tool.contents[finding.ID] = types.FindingSummaryFromFinding(finding)
				return writeFindingsIndex(tool)

			} else {
				return err1
			}

		})

	} else {
		return err0
	}

}
