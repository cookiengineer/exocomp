package findings

import "exocomp/schemas"
import "exocomp/types"
import utils_findings "exocomp/utils/findings"
import utils_sarif "exocomp/utils/sarif"
import "strings"

func sarifViewToFinding(view utils_sarif.View, scan_id string) sarifImportResult {

	now := schemas.NewDatetime()
	severity := types.FindingSeverity(strings.ToLower(strings.TrimSpace(view.Severity)))

	if severity.IsValid() == false {
		severity = types.FindingSeverityInfo
	}

	finding := types.Finding{
		ID:           utils_findings.NewFindingID(),
		Title:        utils_findings.LimitText(utils_findings.RedactSecrets(view.Title), findingsMaxTitle),
		Severity:     severity,
		CVSS:         view.CVSS,
		CWE:          utils_findings.LimitText(utils_findings.RedactSecrets(view.CWE), findingsMaxIdentifier),
		VulnClass:    utils_findings.LimitText(utils_findings.RedactSecrets(view.VulnClass), findingsMaxIdentifier),
		AssetIDs:     make([]string, 0),
		Endpoint:     utils_findings.LimitText(utils_findings.RedactSecrets(view.Endpoint), findingsMaxEndpoint),
		Parameter:    utils_findings.LimitText(utils_findings.RedactSecrets(view.Parameter), findingsMaxIdentifier),
		Status:       types.FindingStatusCandidate,
		Confidence:   types.ConfidenceUnverified,
		ProofBasis:   types.FindingProofBasisStaticUnexecuted,
		Reproduction: utils_findings.LimitText(utils_findings.RedactSecrets(view.Reproduction), findingsMaxText),
		Impact:       utils_findings.LimitText(utils_findings.RedactSecrets(view.Impact), findingsMaxText),
		Evidence:     make([]types.FindingEvidence, 0),
		SourceScanID: utils_findings.LimitText(scan_id, findingsMaxIdentifier),
		CreatedAt:    now,
		UpdatedAt:    now,
	}

	return sarifImportResult{
		Finding:  finding,
		Evidence: utils_findings.LimitText(utils_findings.RedactSecrets(view.Evidence), findingsMaxEvidenceText),
	}

}
