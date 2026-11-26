package jobs

import utils_findings "exocomp/utils/findings"
import "errors"
import "fmt"
import "io"
import "os"
import "path/filepath"

func readJobLog(tool *Jobs, job Job, offset int, limit int) (string, error) {

	directory, err0 := jobDirectory(tool, job.ID)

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
					return "", fmt.Errorf("jobs.Logs: Cannot read job log.")
				}

			} else {
				return "", fmt.Errorf("jobs.Logs: Cannot seek job log.")
			}

		} else {
			return "", fmt.Errorf("jobs.Logs: Cannot open job log.")
		}

	} else {
		return "", err0
	}

}
