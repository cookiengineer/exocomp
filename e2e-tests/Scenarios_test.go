package e2e

import "e2e/harness"
import "exocomp/types"
import "fmt"
import "os"
import "path/filepath"
import "testing"

func TestMain(main *testing.M) {

	root, err := harness.TempRoot()

	if err != nil {
		panic(err)
	} else {

		home := filepath.Join(root, "home")
		home_error := os.MkdirAll(home, 0755)

		if home_error == nil {

			os.Setenv("HOME", home)
			os.Setenv("XDG_CONFIG_HOME", filepath.Join(home, ".config"))

			types.GlobalConfig = nil

			_, build_error := harness.BuildAgentBinary()
			code := 1

			if build_error == nil {
				code = main.Run()
			} else {
				fmt.Fprintf(os.Stderr, "e2e: Cannot build exocomp-agent: %s\n", build_error)
			}

			if code == 0 {

				remove_error := harness.RemoveTempRoot()

				if remove_error != nil {
					fmt.Fprintf(os.Stderr, "e2e: %s\n", remove_error)
				}

			} else {
				fmt.Fprintf(os.Stderr, "e2e: Preserving temp folder %s for debugging.\n", root)
			}

			os.Exit(code)

		} else {

			fmt.Fprintf(os.Stderr, "e2e: Preserving temp folder %s for debugging.\n", root)
			panic(home_error)

		}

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
