package assets

import "exocomp/types"
import utils_findings "exocomp/utils/findings"

func importAssetResults(tool *Assets, parsed []types.Asset, invalid int) (int, int, int, error) {

	tool.mutex.Lock()
	defer tool.mutex.Unlock()

	created := 0
	updated := 0

	err0 := utils_findings.WithStateLock(tool.Playground, "assets", func() error {

		if err := readAssetsIndex(tool); err == nil {

			for _, asset := range parsed {

				_, is_new, err1 := upsertAsset(tool, asset)

				if err1 == nil {

					if is_new == true {
						created++
					} else {
						updated++
					}

				} else {
					invalid++
				}

			}

			return writeAssetsIndex(tool)

		} else {
			return err
		}

	})

	if err0 == nil {
		return created, updated, invalid, nil
	} else {
		return 0, 0, 0, err0
	}

}
