package harness

import "exocomp/blueprints"
import "exocomp/engine"
import "exocomp/types"
import utils_capabilities "exocomp/utils/capabilities"
import "path/filepath"
import "testing"

func Prepare(t *testing.T, scenario_dir string) *Runtime {

	t.Helper()

	mustBuildAgentBinary(t)
	scenario := mustLoadScenario(t, scenario_dir)
	workspace := mustWorkspace(t, filepath.Base(scenario_dir))
	mustCopyWorkspace(t, filepath.Join(scenario_dir, "workspace"), workspace)

	scenario.Variables["workspace"] = workspace
	scenario.Variables["scenario_dir"] = scenario_dir

	mock := NewMockLLM(scenario)
	scenario.Variables["mock_url"] = mock.URL()

	backup := mustSessionFixture(t, scenario_dir, workspace, mock.URL(), mock)
	config := prepareConfig(backup, scenario, workspace, mock.URL())

	store, err := blueprints.NewStore(workspace)

	if err != nil {

		mock.Close()
		t.Fatalf("harness.Prepare: Cannot load blueprints: %s", err.Error())
		return nil

	}

	fresh := store.NewAgent(types.NewConfig(
		config.Name,
		config.Role,
		config.Model,
		"",
		0.0,
		workspace,
		workspace,
		config.URL,
		false,
	))

	if fresh == nil {

		mock.Close()
		t.Fatalf("harness.Prepare: Cannot build lead agent for role %q", scenario.Lead.Role)
		return nil

	} else {

		agent := prepareAgent(backup, fresh, workspace)
		backup.Agent = agent
		backup.Config = config

		session := engine.RestoreSession(workspace, *backup, config)
		session.Capabilities = utils_capabilities.NewSet()
		session.InstallTools()
		session.InstallAdapters()
		session.BindAgents(session.SwitchRole)

		runtime := &Runtime{
			Scenario:    scenario,
			Session:     session,
			Mock:        mock,
			Workspace:   workspace,
			ScenarioDir: scenario_dir,
		}

		t.Cleanup(func() {

			mock.Close()
			session.Destroy()

		})

		return runtime

	}

}
