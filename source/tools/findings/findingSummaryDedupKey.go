package findings

import "exocomp/types"

func findingSummaryDedupKey(summary types.FindingSummary) string {
	return findingDedupKeyValues(summary.VulnClass, summary.CWE, summary.Endpoint, summary.Parameter, summary.Title, summary.AssetIDs)
}
