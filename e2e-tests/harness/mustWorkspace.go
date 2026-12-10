package harness

import "os"
import "path/filepath"
import "testing"

func mustWorkspace(t *testing.T) string {

	t.Helper()

	workspace := filepath.Join(t.TempDir(), "workspace")
	err := os.MkdirAll(workspace, 0755)

	if err == nil {
		return workspace
	} else {

		t.Fatalf("harness.Prepare: Cannot create workspace: %s", err)
		return ""

	}

}
