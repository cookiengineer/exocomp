package agents

import "exocomp/harnesses"
import "exocomp/types"
import "embed"
import "io/fs"
import "path/filepath"

var builtins map[string]*types.Agent

//go:embed *.yaml
var filesystem embed.FS

func init() {

	builtins = make(map[string]*types.Agent)

	entries, err0 := fs.ReadDir(filesystem, ".")

	if err0 == nil {

		for _, entry := range entries {

			name := entry.Name()
			ext := filepath.Ext(name)

			if ext == ".yaml" {

				data, err1 := filesystem.ReadFile(name)

				if err1 == nil {

					profile, err2 := types.ParseAgentProfile(data)

					if err2 == nil {

						harness := harnesses.Builtin(profile.Harness)
						agent := types.NewAgentFromProfile(profile, harness)

						if agent != nil && harness != nil && agent.Role != "" && agent.Validate() == nil {

							builtins[agent.Role] = agent

						}

					}

				}

			}

		}

	}

}
