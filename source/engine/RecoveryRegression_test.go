package engine

import "exocomp/schemas"
import tools_agents "exocomp/tools/agents"
import "exocomp/types"
import net_url "net/url"
import "os"
import "path/filepath"
import "testing"

func TestRestoreSessionUsesCurrentConfig(t *testing.T) {

	playground := t.TempDir()
	old_url, _ := net_url.Parse("https://old.example.test/v1")
	new_url, _ := net_url.Parse("https://new.example.test/v1")
	backup := &Session{
		Agent: &types.Agent{Name: "Lead", Role: "software-lead", Messages: []*schemas.Message{{Role: "user", Content: "old"}}},
		Config: &types.Config{
			Name:        "Old Lead",
			Model:       "old-model",
			Prompt:      "old prompt",
			Playground:  playground,
			Sandbox:     playground,
			URL:         old_url,
			Providers:   map[string]types.Provider{"old-model": {URL: old_url}},
			Temperature: 0.2,
		},
	}
	current := &types.Config{
		Name:       "Current Lead",
		Role:       "software-lead",
		Model:      "current-model",
		Prompt:     "current prompt",
		Playground: playground,
		Sandbox:    playground,
		URL:        new_url,
		Providers:  map[string]types.Provider{"current-model": {URL: new_url}},
	}

	restored := RestoreSession(playground, *backup, current)

	if restored.Config != current {
		t.Fatal("expected restored session to keep current config")
	}

	if restored.Config.URL.String() != new_url.String() || restored.Config.Model != "current-model" {
		t.Fatalf("stale backup config was restored: %#v", restored.Config)
	}

	if len(restored.Agent.Messages) != 1 || restored.Agent.Messages[0].Content != "old" {
		t.Fatal("expected conversation history to be retained")
	}

}

func TestGetAgentsDoesNotDuplicateCoordinator(t *testing.T) {

	url, _ := net_url.Parse("https://example.test/v1")
	config := &types.Config{Playground: t.TempDir(), Sandbox: t.TempDir(), URL: url}
	lead := &types.Agent{Name: "Planner", Role: "software-lead"}
	session := NewSession(lead, config)
	session.Agent = lead
	agents_tool := tools_agents.NewAgents([]string{"List"}, config.Playground, config.Sandbox, "test", url, false)
	agents_tool.SetAgent(lead)
	agents_tool.SetAgent(&types.Agent{Name: "Coder", Role: "coder"})
	session.tools["agents"] = agents_tool

	agents := session.GetAgents()

	count := 0

	for _, agent := range agents {
		if agent.Name == "Planner" {
			count++
		}
	}

	if count != 1 {
		t.Fatalf("expected one coordinator agent, got %d in %#v", count, agents)
	}

	if len(agents) != 2 {
		t.Fatalf("expected coordinator and one hired agent, got %#v", agents)
	}

}

func TestBackupSessionDoesNotStoreCoordinatorAsHiredAgent(t *testing.T) {

	url, _ := net_url.Parse("https://example.test/v1")
	config := &types.Config{Playground: t.TempDir(), Sandbox: t.TempDir(), URL: url}
	lead := &types.Agent{Name: "Planner", Role: "software-lead"}
	session := NewSession(lead, config)
	session.Agent = lead
	agents_tool := tools_agents.NewAgents([]string{"List"}, config.Playground, config.Sandbox, "test", url, false)
	agents_tool.SetAgent(lead)
	agents_tool.SetAgent(&types.Agent{Name: "Coder", Role: "coder"})
	session.tools["agents"] = agents_tool
	recovery := NewRecovery(config.Playground)
	legacy := filepath.Join(config.Playground, ".exocomp", "agents", "Planner.json")
	_ = os.MkdirAll(filepath.Dir(legacy), 0755)
	_ = os.WriteFile(legacy, []byte("{}"), 0600)

	if err := recovery.BackupSession(session); err != nil {
		t.Fatal(err)
	}

	if _, err := os.Stat(legacy); os.IsNotExist(err) == false {
		t.Fatal("expected legacy coordinator copy to be removed")
	}

	if _, err := os.Stat(filepath.Join(config.Playground, ".exocomp", "agents", "Coder.json")); err != nil {
		t.Fatal("expected hired agent backup")
	}

}
