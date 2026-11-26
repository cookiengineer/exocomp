package processes

import utils_findings "exocomp/utils/findings"
import "errors"
import "fmt"
import "io"
import "os"
import "path/filepath"

func readProcessLog(tool *Processes, process Process, offset int, limit int) (string, error) {

	directory, err0 := processDirectory(tool, process.ID)

	if err0 == nil {

		path := filepath.Join(directory, "output.log")
		file, err1 := os.Open(path)

		if err1 == nil {

			defer file.Close()

			_, err2 := file.Seek(int64(offset), 0)

			if err2 == nil {

				buffer := make([]byte, limit)
				count, err3 := file.Read(buffer)

				if err3 == nil || errors.Is(err3, io.EOF) == true {
					return utils_findings.LimitText(string(buffer[0:count]), limit), nil
				} else {
					return "", fmt.Errorf("processes.Logs: Cannot read process log.")
				}

			} else {
				return "", fmt.Errorf("processes.Logs: Cannot seek process log.")
			}

		} else {
			return "", fmt.Errorf("processes.Logs: Cannot open process log.")
		}

	} else {
		return "", err0
	}

}
