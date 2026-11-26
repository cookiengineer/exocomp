package findings

import "exocomp/schemas"
import "exocomp/types"
import utils_findings "exocomp/utils/findings"
import utils_slices "exocomp/utils/slices"

func mergeFinding(primary *types.Finding, duplicate types.Finding) {

	if primary.Title == "" {
		primary.Title = duplicate.Title
	}

	if primary.Severity == "" || utils_findings.SeverityRank(duplicate.Severity) < utils_findings.SeverityRank(primary.Severity) {
		primary.Severity = duplicate.Severity
	}

	if duplicate.CVSS > primary.CVSS {
		primary.CVSS = duplicate.CVSS
	}

	if primary.CWE == "" {
		primary.CWE = duplicate.CWE
	}

	if primary.OWASP == "" {
		primary.OWASP = duplicate.OWASP
	}

	if primary.VulnClass == "" {
		primary.VulnClass = duplicate.VulnClass
	}

	primary.AssetIDs = utils_slices.UniqueStrings(append(primary.AssetIDs, duplicate.AssetIDs...))

	if primary.Endpoint == "" {
		primary.Endpoint = duplicate.Endpoint
	}

	if primary.Parameter == "" {
		primary.Parameter = duplicate.Parameter
	}

	if primary.Preconditions == "" {
		primary.Preconditions = duplicate.Preconditions
	}

	if primary.Reproduction == "" {
		primary.Reproduction = duplicate.Reproduction
	}

	if primary.Impact == "" {
		primary.Impact = duplicate.Impact
	}

	if primary.Remediation == "" {
		primary.Remediation = duplicate.Remediation
	}

	if primary.Counterevidence == "" {
		primary.Counterevidence = duplicate.Counterevidence
	}

	if primary.SourceScanID == "" {
		primary.SourceScanID = duplicate.SourceScanID
	}

	if duplicate.Status == types.FindingStatusVerified && primary.Status != types.FindingStatusVerified {

		primary.Status = duplicate.Status
		primary.Confidence = duplicate.Confidence
		primary.ProofBasis = duplicate.ProofBasis
		primary.VerifiedAt = duplicate.VerifiedAt
		primary.VerifiedBy = duplicate.VerifiedBy

	}

	for _, evidence := range duplicate.Evidence {

		if len(primary.Evidence) >= findingsMaxEvidenceCount {
			break
		}

		primary.Evidence = append(primary.Evidence, evidence)

	}

	primary.MergedFrom = utils_slices.UniqueStrings(append(append(primary.MergedFrom, duplicate.MergedFrom...), duplicate.ID))
	primary.UpdatedAt = schemas.NewDatetime()

}
