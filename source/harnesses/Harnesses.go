package harnesses

import "exocomp/types"
import "embed"
import "io/fs"
import "path/filepath"
import "sync"

var Harnesses map[string]*types.Harness

var builtin map[string]bool
var sources map[string]string
var mutex sync.RWMutex

//go:embed *.yaml
var filesystem embed.FS

func init() {

	Harnesses = make(map[string]*types.Harness)
	builtin = make(map[string]bool)
	sources = make(map[string]string)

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

							Harnesses[harness.Name] = harness
							builtin[harness.Name] = true
							sources[harness.Name] = "builtin"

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
