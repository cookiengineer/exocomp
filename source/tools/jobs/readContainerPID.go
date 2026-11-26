package jobs

import "os"
import "path/filepath"
import "strconv"
import "strings"
import "time"

func readContainerPID(directory string) int {

	path := filepath.Join(directory, "pid")

	for attempt := 0; attempt < 20; attempt++ {

		data, err0 := os.ReadFile(path)

		if err0 == nil {

			pid, err1 := strconv.Atoi(strings.TrimSpace(string(data)))

			if err1 == nil && pid > 0 {
				return pid
			}

		}

		time.Sleep(100 * time.Millisecond)

	}

	return 0

}
