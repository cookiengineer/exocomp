package harness

import "path/filepath"
import "runtime"

func RepositoryRoot() string {

	_, filename, _, ok := runtime.Caller(0)

	if ok == true {
		return filepath.Dir(filepath.Dir(filename))
	} else {
		return "."
	}

}
