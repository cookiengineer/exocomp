package engine

import "exocomp/types"
import net_url "net/url"
import "os"
import "path/filepath"
import "strings"
import "testing"

func TestRecovery_BackupSessionRedactsProviderTokens(t *testing.T) {

	playground := t.TempDir()
	provider_url, _ := net_url.Parse("https://api.deepseek.com")

	session := newTestSession()
	session.Config.Playground = playground
	session.Config.Sandbox = playground
	session.Config.Providers = map[string]types.Provider{
		"deepseek-v4-pro:cloud": {
			URL:   provider_url,
			Alias: "deepseek-v4-pro",
			Token: "sk-secret",
		},
	}
	session.Recovery = NewRecovery(playground)

	err0 := session.Recovery.BackupSession(session)

	if err0 != nil {
		t.Fatalf("Expected %v to be nil, got %v", nil, err0)
	}

	path := filepath.Join(playground, ".exocomp", "session.json")
	data, err1 := os.ReadFile(path)

	if err1 != nil {
		t.Fatalf("Expected backup file to be readable, got %v", err1)
	}

	if strings.Contains(string(data), "sk-secret") == true {
		t.Errorf("Expected the backup to not contain the provider token")
	}

	backup, err2 := ParseSession(data)

	if err2 != nil {
		t.Fatalf("Expected backup to be parseable, got %v", err2)
	}

	provider, ok := backup.Config.Providers["deepseek-v4-pro:cloud"]

	if ok != true {
		t.Fatalf("Expected the provider to be present in the backup")
	}

	if provider.Token != "" {
		t.Errorf("Expected the backup token to be empty, got %q", provider.Token)
	}

	if provider.Alias != "deepseek-v4-pro" {
		t.Errorf("Expected Alias %q to be %q", provider.Alias, "deepseek-v4-pro")
	}

}

func TestNewSessionWithRecovery_UsesCurrentProviderToken(t *testing.T) {

	playground := t.TempDir()
	backup_url, _ := net_url.Parse("http://127.0.0.1:1/v1")
	current_url, _ := net_url.Parse("https://api.deepseek.com")

	agent := &types.Agent{
		Name:     "Test Agent",
		Role:     "software-lead",
		Model:    "deepseek-v4-pro:cloud",
		Messages: nil,
	}

	backup_config := &types.Config{
		Playground: playground,
		Sandbox:    playground,
		URL:        backup_url,
		Providers: map[string]types.Provider{
			"deepseek-v4-pro:cloud": {
				URL:   backup_url,
				Alias: "stale-alias",
				Token: "sk-stale",
			},
		},
	}

	backup := NewSession(agent, backup_config)
	recovery := NewRecovery(playground)

	err0 := recovery.BackupSession(backup)

	if err0 != nil {
		t.Fatalf("Expected %v to be nil, got %v", nil, err0)
	}

	config := &types.Config{
		Playground: playground,
		Sandbox:    playground,
		URL:        current_url,
		Providers: map[string]types.Provider{
			"deepseek-v4-pro:cloud": {
				URL:   current_url,
				Alias: "deepseek-v4-pro",
				Token: "sk-current",
			},
		},
	}

	session, restored := NewSessionWithRecovery(agent, config)

	if restored != true {
		t.Fatalf("Expected the session to be restored")
	}

	if session.Config.ResolveToken("deepseek-v4-pro:cloud") != "sk-current" {
		t.Errorf("Expected the token to come from the current config, got %q", session.Config.ResolveToken("deepseek-v4-pro:cloud"))
	}

	provider, ok := session.Config.Providers["deepseek-v4-pro:cloud"]

	if ok != true {
		t.Fatalf("Expected the provider to be present")
	}

	if provider.Alias != "deepseek-v4-pro" {
		t.Errorf("Expected Alias %q to be %q", provider.Alias, "deepseek-v4-pro")
	}

	if session.Config.URL.String() != current_url.String() {
		t.Errorf("Expected URL %q to be %q", session.Config.URL.String(), current_url.String())
	}

}
