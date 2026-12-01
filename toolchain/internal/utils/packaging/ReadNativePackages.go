package packaging

import "encoding/json"
import "fmt"
import "os"
import "path/filepath"
import "sort"
import "strings"

func ReadNativePackages(base_dir string, ecosystem string) ([]NativePackage, error) {

	if ecosystem != "" && strings.ContainsAny(ecosystem, "/\\") == false {

		path := filepath.Join(base_dir, "toolchain", "native-packages", ecosystem+".json")
		buffer, err0 := os.ReadFile(path)

		if err0 == nil {

			entries := make(map[string]NativePackage)
			err1 := json.Unmarshal(buffer, &entries)

			if err1 == nil {

				packages := make([]NativePackage, 0, len(entries))

				for name, entry := range entries {

					entry.Name = name
					packages = append(packages, entry)

				}

				sort.Slice(packages, func(a int, b int) bool {
					return packages[a].Name < packages[b].Name
				})

				err2 := ValidateNativePackages(packages)

				if err2 == nil {
					return packages, nil
				} else {
					return nil, err2
				}

			} else {
				return nil, fmt.Errorf("packaging.ReadNativePackages: Invalid manifest: %s", err1.Error())
			}

		} else {
			return nil, fmt.Errorf("packaging.ReadNativePackages: Cannot read manifest \"toolchain/native-packages/%s.json\".", ecosystem)
		}

	} else {
		return nil, fmt.Errorf("packaging.ReadNativePackages: Invalid ecosystem %q.", ecosystem)
	}

}
