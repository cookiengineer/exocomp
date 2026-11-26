package assets

import "exocomp/types"
import utils_findings "exocomp/utils/findings"

func storeAsset(tool *Assets, asset types.Asset) (types.Asset, bool, error) {

	tool.mutex.Lock()
	defer tool.mutex.Unlock()

	stored := types.Asset{}
	created := false

	err0 := utils_findings.WithStateLock(tool.Playground, "assets", func() error {

		if err := readAssetsIndex(tool); err == nil {

			tmp_stored, tmp_created, err1 := upsertAsset(tool, asset)

			if err1 == nil {

				stored = tmp_stored
				created = tmp_created
				return writeAssetsIndex(tool)

			} else {
				return err1
			}

		} else {
			return err
		}

	})

	if err0 == nil {
		return stored, created, nil
	} else {
		return types.Asset{}, false, err0
	}

}
