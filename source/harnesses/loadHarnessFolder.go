package harnesses

import "exocomp/types"
import utils_sandbox "exocomp/utils/sandbox"
import "fmt"
import "os"
import "path/filepath"
import "strings"

func loadHarnessFolder(playground string, relative string) []string {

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

						harness, err3 := types.ParseHarness(data)

						if err3 == nil {

							if IsBuiltinHarness(harness.Name) == true {
								errors = append(errors, fmt.Sprintf("Cannot override built-in harness \"%s\" from \"%s\".", harness.Name, filename))
							} else if Set(harness.Name, harness) == false {
								errors = append(errors, fmt.Sprintf("Invalid harness \"%s\" from \"%s\".", harness.Name, filename))
							} else if strings.HasPrefix(relative, ".exocomp") == true {
								SetSource(harness.Name, "runtime")
							} else {
								SetSource(harness.Name, "project")
							}

						} else {
							errors = append(errors, fmt.Sprintf("Cannot parse harness \"%s\".", filename))
						}

					} else {
						errors = append(errors, fmt.Sprintf("Cannot read harness \"%s\".", filename))
					}

				}

			}

		} else if os.IsNotExist(err1) == false {
			errors = append(errors, fmt.Sprintf("Cannot list harness folder \"%s\".", strings.TrimSpace(relative)))
		}

	} else {
		errors = append(errors, err0.Error())
	}

	return errors

}
