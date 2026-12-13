package harness

import "fmt"
import "os"
import "os/exec"
import "path/filepath"
import "sync"

var buildOnce sync.Once
var builtAgent string
var buildError error

// BuildAgentBinary builds source/cmds/exocomp-agent once and points
// EXOCOMP_AGENT at it. Every hired child in an e2e scenario runs this real
// binary; only the HTTP model endpoint is mocked.
func BuildAgentBinary() (string, error) {

	buildOnce.Do(func() {

		root := RepositoryRoot()
		source := filepath.Join(filepath.Dir(root), "source")
		temp_root, err0 := TempRoot()

		if err0 == nil {

			bin_dir, err1 := os.MkdirTemp(temp_root, "bin-*")

			if err1 == nil {

				binary := filepath.Join(bin_dir, "exocomp-agent")
				cmd := exec.Command("go", "build", "-o", binary, "./cmds/exocomp-agent")
				cmd.Dir = source
				cmd.Stdout = os.Stdout
				cmd.Stderr = os.Stderr

				if err2 := cmd.Run(); err2 == nil {

					builtAgent = binary
					_ = os.Setenv("EXOCOMP_AGENT", binary)

				} else {
					buildError = fmt.Errorf("harness.BuildAgentBinary: Cannot build exocomp-agent: %w", err2)
				}

			} else {
				buildError = fmt.Errorf("harness.BuildAgentBinary: Cannot create binary directory: %w", err1)
			}

		} else {
			buildError = fmt.Errorf("harness.BuildAgentBinary: Cannot create temp root: %w", err0)
		}

	})

	return builtAgent, buildError

}
