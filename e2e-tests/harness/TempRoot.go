package harness

import "fmt"
import "os"
import "sync"

var tempRootOnce sync.Once
var tempRootPath string
var tempRootError error

// TempRoot returns the single temp folder shared by the whole e2e run.
// TestMain removes it only when every test passed; on failures it is preserved
// for investigation.
func TempRoot() (string, error) {

	tempRootOnce.Do(func() {

		path, err := os.MkdirTemp("", "exocomp-e2e-*")

		if err == nil {
			tempRootPath = path
		} else {
			tempRootError = fmt.Errorf("harness.TempRoot: %w", err)
		}

	})

	return tempRootPath, tempRootError

}
