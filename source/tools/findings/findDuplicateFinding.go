package findings

import "exocomp/types"

func findDuplicateFinding(tool *Findings, finding types.Finding) string {

	key := findingDedupKey(finding)

	for id, summary := range tool.contents {

		if summary.Status != types.FindingStatusCandidate && summary.Status != types.FindingStatusVerified {
			continue
		}

		if findingSummaryDedupKey(summary) == key {
			return id
		}

	}

	return ""

}
