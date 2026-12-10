package findings

import "fmt"

func importNucleiArtifact(tool *Findings, data []byte, scan_id string, command string) (string, error) {

	parsed, invalid, err0 := parseNucleiResults(data, scan_id)

	if err0 == nil {

		if imported, skipped, invalid, err1 := importFindingsResults(tool, parsed, invalid, command); err1 == nil {

			return fmt.Sprintf(
				"findings.Import: Imported %d candidates, skipped %d duplicates, %d invalid results (scan %s).",
				imported,
				skipped,
				invalid,
				scan_id,
			), nil
		} else {
			return "", fmt.Errorf("findings.Import: %s", err1.Error())
		}
	} else {
		return "", fmt.Errorf("findings.Import: %s", err0.Error())
	}

}
