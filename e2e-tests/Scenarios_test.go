package e2e

import "e2e/harness"
import "exocomp/types"
import "os"
import "path/filepath"
import "testing"

func TestMain(main *testing.M) {

	home, err := os.MkdirTemp("", "exocomp-e2e-home-*")

	if err == nil {

		os.Setenv("HOME", home)
		os.Setenv("XDG_CONFIG_HOME", filepath.Join(home, ".config"))

	}

	types.GlobalConfig = nil

	if _, err := harness.BuildAgentBinary(); err != nil {
		panic(err)
	} else {
		os.Exit(main.Run())
	}

}

func TestScenarios_Run(t *testing.T) {

	scenarios, err := Scenarios()

	if err != nil {
		t.Fatal(err)
	} else if len(scenarios) == 0 {
		t.Fatal("no scenarios found")
	} else {

		for _, scenario_path := range scenarios {

			scenario_dir := filepath.Dir(scenario_path)
			name := filepath.Base(scenario_dir)

			t.Run(name, func(t *testing.T) {
				runScenario(t, scenario_dir)
			})

		}

	}

}

func runScenario(t *testing.T, scenario_dir string) {

	t.Helper()

	runtime := harness.Prepare(t, scenario_dir)
	t.Cleanup(runtime.Stop)

	if err := runtime.Run(t, scenarioTimeout); err != nil {
		t.Fatal(err)
	} else {
		runtime.Assert(t)
	}

}
