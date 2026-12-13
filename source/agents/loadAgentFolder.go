package agents

import "exocomp/types"
import utils_sandbox "exocomp/utils/sandbox"
import "fmt"
import "os"
import "path/filepath"
import "strings"

func loadAgentFolder(playground string, relative string) []string {

	errors := make([]string, 0)
	resolved, err0 := utils_sandbox.ResolveFolder(playground, relative)

	if err0 == nil {

		entries, err1 := os.ReadDir(resolved)

		if err1 == nil {

			for _, entry := range entries {

				filename := entry.Name()
				ext := filepath.Ext(filename)

				if ext == ".yaml" && entry.IsDir() == false {

					path := filepath.Join(resolved, filename)
					data, err2 := os.ReadFile(path)

					if err2 == nil {

						profile, err3 := types.ParseAgentProfile(data)

						if err3 == nil {

							agent, err4 := ResolveProfile(profile)

							if err4 == nil {

								if SetRole(agent.Role, agent) == false {
									errors = append(errors, fmt.Sprintf("Cannot register agent \"%s\" from \"%s\".", agent.Role, filename))
								} else if strings.HasPrefix(relative, ".exocomp") == true {
									SetRoleSource(agent.Role, "runtime")
								} else {
									SetRoleSource(agent.Role, "project")
								}

							} else {
								errors = append(errors, fmt.Sprintf("Invalid agent \"%s\" from \"%s\": %s", profile.Name, filename, err4.Error()))
							}

						} else {
							errors = append(errors, fmt.Sprintf("Cannot parse agent \"%s\" from \"%s\".", filename, filename))
						}

					} else {
						errors = append(errors, fmt.Sprintf("Cannot read agent \"%s\" from \"%s\".", filename, filename))
					}

				}

			}

		} else if os.IsNotExist(err1) == false {
			errors = append(errors, fmt.Sprintf("Cannot list agents folder \"%s\".", relative))
		}

	} else {
		errors = append(errors, err0.Error())
	}

	return errors

}
