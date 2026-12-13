package harnesses

import "exocomp/types"
import "embed"
import "io/fs"
import "path/filepath"

var builtins map[string]*types.Harness

//go:embed *.yaml
var filesystem embed.FS

func init() {

	builtins = make(map[string]*types.Harness)

	entries, err0 := fs.ReadDir(filesystem, ".")

	if err0 == nil {

		for _, entry := range entries {

			if filepath.Ext(entry.Name()) == ".yaml" {

				data, err1 := filesystem.ReadFile(entry.Name())

				if err1 == nil {

					harness, err2 := types.ParseHarness(data)

					if err2 == nil {

						err3 := harness.Validate()

						if err3 == nil {

							builtins[harness.Name] = harness

						} else {
							panic(err3)
						}

					} else {
						panic(err2)
					}

				} else {
					panic(err1)
				}

			}

		}

	} else {
		panic(err0)
	}

}
