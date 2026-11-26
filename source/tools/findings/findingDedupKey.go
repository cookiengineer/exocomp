package findings

import "exocomp/types"

func findingDedupKey(finding types.Finding) string {
	return findingDedupKeyValues(finding.VulnClass, finding.CWE, finding.Endpoint, finding.Parameter, finding.Title, finding.AssetIDs)
}
