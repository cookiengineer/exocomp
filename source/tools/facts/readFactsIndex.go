package facts

import "exocomp/types"
import utils_sandbox "exocomp/utils/sandbox"
import "encoding/json"
import "fmt"
import "os"
import "path/filepath"

func readFactsIndex(tool *Facts) error {

	if tool.Playground != "" {

		resolved, err0 := utils_sandbox.ResolvePath(tool.Playground, filepath.Join(".exocomp", "facts", "index.json"))

		if err0 == nil {

			buffer, err1 := os.ReadFile(resolved)

			if err1 == nil {

				entries := make([]types.Fact, 0)

				if err2 := json.Unmarshal(buffer, &entries); err2 == nil {

					for id := range tool.contents {
						delete(tool.contents, id)
					}

					for _, fact := range entries {
						tool.contents[fact.ID] = fact
					}

					return nil

				} else {
					return fmt.Errorf("facts.ReadFactsIndex: Cannot parse facts index.")
				}

			} else if os.IsNotExist(err1) == true {

				for id := range tool.contents {
					delete(tool.contents, id)
				}

				return nil

			} else {
				return fmt.Errorf("facts.ReadFactsIndex: Cannot read facts index.")
			}

		} else {
			return fmt.Errorf("facts.ReadFactsIndex: Cannot resolve facts index.")
		}

	} else {
		return fmt.Errorf("facts.ReadFactsIndex: Invalid playground.")
	}

}
