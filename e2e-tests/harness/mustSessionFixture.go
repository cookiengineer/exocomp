package harness

import "exocomp/engine"
import "testing"

func mustSessionFixture(t *testing.T, scenario_dir string, workspace string, mock_url string, mock *MockLLM) *engine.Session {

	t.Helper()

	backup, err := loadSessionFixture(scenario_dir, workspace, mock_url)

	if err == nil {
		return backup
	} else {

		mock.Close()
		t.Fatalf("harness.Prepare: Cannot load session: %s", err)
		return nil

	}

}
