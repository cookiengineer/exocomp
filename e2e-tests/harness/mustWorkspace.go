package harness

import "os"
import "testing"

func mustWorkspace(t *testing.T, scenario_name string) string {

	t.Helper()

	root, err0 := TempRoot()

	if err0 == nil {

		workspace, err1 := os.MkdirTemp(root, "workspace-"+scenario_name+"-*")

		if err1 == nil {
			return workspace
		} else {

			t.Fatalf("harness.Prepare: Cannot create workspace: %s", err1)
			return ""

		}

	} else {

		t.Fatalf("harness.Prepare: Cannot create temp root: %s", err0)
		return ""

	}

}
