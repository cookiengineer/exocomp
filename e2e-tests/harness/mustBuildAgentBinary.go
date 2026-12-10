package harness

import "testing"

func mustBuildAgentBinary(t *testing.T) {

	t.Helper()

	if _, err := BuildAgentBinary(); err == nil {
		return
	} else {
		t.Fatalf("harness.Prepare: %s", err)
	}

}
