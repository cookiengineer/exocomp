package findings

import utils_sandbox "exocomp/utils/sandbox"

func writeFindingsExportFile(sandbox string, path string, data []byte) (string, string, error) {
	return utils_sandbox.WriteFile(sandbox, path, data, 0644)
}
