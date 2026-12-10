package harness

import "exocomp/engine"
import "fmt"
import "os"
import "path/filepath"
import "strings"

func loadSessionFixture(scenario_dir string, workspace string, mock_url string) (*engine.Session, error) {

	data, err0 := os.ReadFile(filepath.Join(scenario_dir, "session.json"))

	if err0 == nil {

		text := string(data)
		text = strings.ReplaceAll(text, "{{WORKSPACE}}", workspace)
		text = strings.ReplaceAll(text, "{{MOCK_URL}}", mock_url)
		text = strings.ReplaceAll(text, "{{SCENARIO_DIR}}", scenario_dir)
		text = strings.TrimSpace(text)

		session, err1 := engine.ParseSession([]byte(text))

		if err1 == nil {
			return session, nil
		} else {
			return nil, fmt.Errorf("harness.LoadSessionFixture: %w", err1)
		}

	} else {
		return nil, fmt.Errorf("harness.LoadSessionFixture: %w", err0)
	}

}
