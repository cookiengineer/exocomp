package harness

import "testing"

func mustLoadScenario(t *testing.T, scenario_dir string) *Scenario {

	t.Helper()

	scenario, err := LoadScenario(scenario_dir)

	if err == nil {
		return scenario
	} else {

		t.Fatalf("harness.Prepare: %s", err)
		return nil

	}

}
