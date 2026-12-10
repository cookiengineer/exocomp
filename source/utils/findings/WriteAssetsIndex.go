package findings

import "exocomp/types"
import utils_fs "exocomp/utils/fs"
import utils_sandbox "exocomp/utils/sandbox"
import "encoding/json"
import "fmt"
import "path/filepath"
import "sort"

// WriteAssetsIndex persists the asset inventory in the playground.
func WriteAssetsIndex(playground string, entries []types.Asset) error {

	if playground != "" {

		resolved, err0 := utils_sandbox.ResolvePath(playground, filepath.Join(".exocomp", "assets", "index.json"))

		if err0 == nil {

			sorted := append([]types.Asset{}, entries...)

			sort.Slice(sorted, func(a int, b int) bool {

				if sorted[a].Type == sorted[b].Type {
					return sorted[a].Value < sorted[b].Value
				} else {
					return sorted[a].Type < sorted[b].Type
				}
			})

			buffer, err1 := json.MarshalIndent(sorted, "", "\t")

			if err1 == nil {

				if err2 := utils_fs.WriteFileAtomic(resolved, buffer, 0600); err2 == nil {

					return nil
				} else {
					return fmt.Errorf("findings.WriteAssetsIndex: Cannot persist assets index.")
				}

			} else {
				return fmt.Errorf("findings.WriteAssetsIndex: Cannot serialize assets index.")
			}

		} else {
			return fmt.Errorf("findings.WriteAssetsIndex: Cannot resolve assets index.")
		}

	} else {
		return fmt.Errorf("findings.WriteAssetsIndex: Invalid playground.")
	}
}
