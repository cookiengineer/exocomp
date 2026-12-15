package cli

import "exocomp/types"
import net_url "net/url"
import "testing"

func TestParseConfigInheritsGlobalURL(t *testing.T) {

	global_url, _ := net_url.Parse("https://global.example.test/v1")
	cli_url, _ := net_url.Parse("https://cli.example.test/v1")
	previous := types.GlobalConfig
	defer func() { types.GlobalConfig = previous }()
	types.GlobalConfig = &types.Config{
		Name:  "Global Lead",
		Model: "global-model",
		URL:   global_url,
	}

	workspace := t.TempDir()
	config := ParseConfig([]string{"--playground=" + workspace, "--sandbox=" + workspace})

	if config == nil {
		t.Fatal("expected config")
	}

	if config.URL == nil || config.URL.String() != global_url.String() {
		t.Fatalf("expected global URL %q, got %v", global_url.String(), config.URL)
	}

	if config.Model != "global-model" || config.Name != "Global Lead" {
		t.Fatalf("expected inherited global coordinator settings, got %#v", config)
	}

	config = ParseConfig([]string{"--playground=" + workspace, "--sandbox=" + workspace, "--url=" + cli_url.String()})

	if config.URL == nil || config.URL.String() != cli_url.String() {
		t.Fatalf("expected explicit CLI URL %q, got %v", cli_url.String(), config.URL)
	}

}
