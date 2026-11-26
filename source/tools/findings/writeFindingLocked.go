package findings

import "exocomp/types"
import utils_findings "exocomp/utils/findings"

// writeFindingLocked persists a finding and its index summary. The caller must
// hold the findings state lock.
func writeFindingLocked(tool *Findings, finding types.Finding) error {

	err0 := utils_findings.WriteFinding(tool.Playground, finding)

	if err0 == nil {

		tool.contents[finding.ID] = types.FindingSummaryFromFinding(finding)
		return writeFindingsIndex(tool)

	} else {
		return err0
	}

}
