package facts

import "exocomp/types"
import utils_fs "exocomp/utils/fs"
import utils_sandbox "exocomp/utils/sandbox"
import "encoding/json"
import "fmt"
import "path/filepath"
import "sort"

func writeFactsIndex(tool *Facts) error {

	if tool.Playground != "" {

		resolved, err0 := utils_sandbox.ResolvePath(tool.Playground, filepath.Join(".exocomp", "facts", "index.json"))

		if err0 == nil {

			entries := make([]types.Fact, 0, len(tool.contents))

			for _, fact := range tool.contents {
				entries = append(entries, fact)
			}

			sort.Slice(entries, func(a int, b int) bool {

				if entries[a].CreatedAt.Equal(entries[b].CreatedAt.Time) == false {
					return entries[a].CreatedAt.After(entries[b].CreatedAt.Time)
				} else {
					return entries[a].ID < entries[b].ID
				}

			})

			buffer, err1 := json.MarshalIndent(entries, "", "\t")

			if err1 == nil {

				if err2 := utils_fs.WriteFileAtomic(resolved, buffer, 0600); err2 == nil {

					return nil
				} else {
					return fmt.Errorf("facts.WriteFactsIndex: Cannot persist facts index.")
				}

			} else {
				return fmt.Errorf("facts.WriteFactsIndex: Cannot serialize facts index.")
			}

		} else {
			return fmt.Errorf("facts.WriteFactsIndex: Cannot resolve facts index.")
		}

	} else {
		return fmt.Errorf("facts.WriteFactsIndex: Invalid playground.")
	}

}
