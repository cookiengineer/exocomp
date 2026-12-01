package findings

import "exocomp/types"
import utils_chat "exocomp/utils/chat"
import utils_findings "exocomp/utils/findings"

func importSarifResults(tool *Findings, parsed []sarifImportResult, invalid int, command string) (int, int, int, error) {

	tool.mutex.Lock()
	defer tool.mutex.Unlock()

	if err0 := readFindingsIndex(tool); err0 == nil {

		existing, err1 := utils_findings.ReadAll(tool.Playground)

		if err1 == nil {

			seen := make(map[string]bool, len(existing))

			for _, finding := range existing {
				seen[findingDedupKey(finding)] = true
			}

			imported := 0
			skipped := 0

			for _, result := range parsed {

				if seen[findingDedupKey(result.Finding)] == true {

					skipped++
					continue

				}

				if result.Evidence != "" {

					evidence := utils_chat.Arguments{
						"kind":    string(types.FindingEvidenceKindNote),
						"title":   "SARIF result",
						"source":  "sarif",
						"content": result.Evidence,
					}

					if command != "" {
						evidence["command"] = command
					}

					if err2 := bindEvidenceToFinding(tool, &result.Finding, evidence); err2 != nil {

						invalid++
						continue

					}

				}

				if result.Finding.Validate() == true {

					if err3 := writeFinding(tool, result.Finding); err3 == nil {

						seen[findingDedupKey(result.Finding)] = true
						imported++

					} else {
						return 0, 0, 0, err3
					}

				} else {
					invalid++
				}

			}

			return imported, skipped, invalid, nil

		} else {
			return 0, 0, 0, err1
		}

	} else {
		return 0, 0, 0, err0
	}

}
