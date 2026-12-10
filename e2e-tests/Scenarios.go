package e2e

import "e2e/harness"
import "fmt"
import "path/filepath"
import "time"

const scenarioTimeout = 60 * time.Second

func Scenarios() ([]string, error) {

	paths, err := filepath.Glob(filepath.Join(harness.RepositoryRoot(), "scenarios", "*", "scenario.json"))

	if err == nil {
		return paths, nil
	} else {
		return nil, fmt.Errorf("e2e.Scenarios: %w", err)
	}

}
