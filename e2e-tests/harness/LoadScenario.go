package harness

import "encoding/json"
import "fmt"
import "os"
import "path/filepath"

func LoadScenario(dir string) (*Scenario, error) {

	data, err0 := os.ReadFile(filepath.Join(dir, "scenario.json"))

	if err0 == nil {

		scenario := &Scenario{}
		err1 := json.Unmarshal(data, scenario)

		if err1 == nil {

			if scenario.Variables == nil {
				scenario.Variables = make(map[string]string)
			}

			return scenario, nil

		} else {
			return nil, fmt.Errorf("harness.LoadScenario: %w", err1)
		}

	} else {
		return nil, fmt.Errorf("harness.LoadScenario: %w", err0)
	}

}
