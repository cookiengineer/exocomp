package agents

import "exocomp/types"
import "embed"
import "io/fs"
import "path/filepath"

var Roles map[string]*types.Agent

//go:embed *.yaml
var filesystem embed.FS

func init() {

	Roles = make(map[string]*types.Agent)
	builtinRoles = make(map[string]bool)
	roleSources = make(map[string]string)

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

						agent, err3 := ResolveProfile(profile)

						if err3 == nil && agent.Role != "" {

							Roles[agent.Role] = agent
							builtinRoles[agent.Role] = true
							roleSources[agent.Role] = "builtin"

						}

					}

				}

			}

		}

	}

}
