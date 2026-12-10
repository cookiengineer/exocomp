package harness

import "testing"

func mustCopyWorkspace(t *testing.T, source string, target string) {

	t.Helper()

	if err := copyDirectory(source, target); err == nil {
		return
	} else {
		t.Fatalf("harness.Prepare: Cannot copy workspace: %s", err)
	}

}
