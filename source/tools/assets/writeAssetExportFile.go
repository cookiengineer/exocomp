package assets

import utils_sandbox "exocomp/utils/sandbox"

func writeAssetExportFile(sandbox string, path string, data []byte) (string, string, error) {
	return utils_sandbox.WriteFile(sandbox, path, data, 0644)
}
