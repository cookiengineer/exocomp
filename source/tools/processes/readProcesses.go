package processes

import "encoding/json"
import utils_sandbox "exocomp/utils/sandbox"
import "fmt"
import "os"
import "path/filepath"

func readProcesses(tool *Processes) error {

	directory, err0 := utils_sandbox.ResolvePath(tool.Playground, filepath.Join(".exocomp", "processes"))

	if err0 == nil {

		entries, err1 := os.ReadDir(directory)

		if err1 == nil {

			for id := range tool.contents {
				delete(tool.contents, id)
			}

			for _, entry := range entries {

				if entry.IsDir() == false || isProcessID(entry.Name()) == false {
					continue
				}

				buffer, err2 := os.ReadFile(filepath.Join(directory, entry.Name(), "meta.json"))

				if err2 == nil {

					process := Process{}
					err3 := json.Unmarshal(buffer, &process)

					if err3 == nil && process.ID == entry.Name() {
						tool.contents[process.ID] = process
					}

				}

			}

			return nil

		} else if os.IsNotExist(err1) == true {

			for id := range tool.contents {
				delete(tool.contents, id)
			}

			return nil

		} else {
			return fmt.Errorf("processes.ReadProcesses: Cannot read processes directory.")
		}

	} else {
		return fmt.Errorf("processes.ReadProcesses: Cannot resolve processes directory.")
	}

}
