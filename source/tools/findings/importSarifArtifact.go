package findings

import utils_sarif "exocomp/utils/sarif"
import "fmt"

func importSarifArtifact(tool *Findings, data []byte, scan_id string, command string, sandbox string) (string, error) {

	views, invalid, err0 := utils_sarif.ResultViews(data, sandbox)

	if err0 != nil {
		return "", fmt.Errorf("findings.Import: %s", err0.Error())
	} else {

		parsed := make([]sarifImportResult, 0, len(views))

		for _, view := range views {
			parsed = append(parsed, sarifViewToFinding(view, scan_id))
		}

		imported, skipped, invalid, err1 := importSarifResults(tool, parsed, invalid, command)

		if err1 != nil {
			return "", fmt.Errorf("findings.Import: %s", err1.Error())
		} else {

			return fmt.Sprintf(
				"findings.Import: Imported %d candidates, skipped %d duplicates, %d invalid results (scan %s).",
				imported,
				skipped,
				invalid,
				scan_id,
			), nil

		}

	}

}
