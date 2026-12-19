package tools

import "exocomp/blueprints"
import "exocomp/schemas"
import "exocomp/tools/agents"
import "exocomp/tools/assets"
import "exocomp/tools/browser"
import "exocomp/tools/bugs"
import tools_c2 "exocomp/tools/c2"
import "exocomp/tools/changelog"
import "exocomp/tools/containers"
import "exocomp/tools/facts"
import "exocomp/tools/files"
import "exocomp/tools/findings"
import tools_harnesses "exocomp/tools/harnesses"
import "exocomp/tools/humans"
import "exocomp/tools/implants"
import "exocomp/tools/processes"
import "exocomp/tools/programs"
import "exocomp/tools/requirements"
import "exocomp/tools/samples"
import "exocomp/tools/shell"
import "exocomp/tools/skills"
import "exocomp/tools/websites"
import "exocomp/types"
import "encoding/json"
import "strings"
import "testing"

func TestToolSchemas_DoNotMentionInternalState(t *testing.T) {

	schema_groups := [][]schemas.Tool{
		agents.AgentsSchema,
		assets.AssetsSchema,
		browser.BrowserSchema,
		bugs.BugsSchema,
		tools_c2.C2Schema,
		changelog.ChangelogSchema,
		containers.ContainersSchema,
		facts.FactsSchema,
		files.FilesSchema,
		findings.FindingsSchema,
		tools_harnesses.HarnessesSchema,
		humans.HumansSchema,
		implants.ImplantsSchema,
		processes.ProcessesSchema,
		programs.ProgramsSchema,
		requirements.RequirementsSchema,
		samples.SamplesSchema,
		shell.ShellSchema,
		skills.SkillsSchema,
		websites.WebsitesSchema,
	}

	for _, entries := range schema_groups {

		for _, entry := range entries {

			buffer, err := json.Marshal(entry)

			if err != nil {
				t.Fatalf("Expected %v to be nil", err)
			}

			if strings.Contains(string(buffer), ".exocomp") == true {
				t.Errorf("Expected tool schema %T not to mention internal state: %s", entry, string(buffer))
			}

		}

	}

}

func TestToolset_PreservesCamelCaseMethods(t *testing.T) {

	playground := t.TempDir()
	registered := testToolset(playground, []string{"findings.BindEvidence", "files.WriteSymbol"})

	found := make(map[string]bool)

	for _, tool := range registered {

		for _, schema := range tool.Schemas() {
			found[schema.Function.Name] = true
		}

	}

	if found["findings.BindEvidence"] == false {
		t.Errorf("Expected findings.BindEvidence to be registered")
	}

	if found["files.WriteSymbol"] == false {
		t.Errorf("Expected files.WriteSymbol to be registered")
	}

}

func TestToolset_RegistersHarnessesTool(t *testing.T) {

	playground := t.TempDir()
	registered := testToolset(playground, []string{"harnesses.Define", "harnesses.Get", "harnesses.List", "harnesses.Remove"})

	found := make(map[string]bool)

	for _, tool := range registered {

		if tool.Name() == "harnesses" {
			found["tool"] = true
		}

		for _, schema := range tool.Schemas() {
			found[schema.Function.Name] = true
		}

	}

	if found["tool"] == false {
		t.Errorf("Expected harnesses tool to be registered")
	}

	if found["harnesses.Define"] == false {
		t.Errorf("Expected harnesses.Define to be registered")
	}

}

func TestToolset_RegistersStateTools(t *testing.T) {

	playground := t.TempDir()

	registered := testToolset(playground, []string{"assets.Add", "assets.Import", "browser.Open", "facts.Add", "findings.Import", "processes.Start", "samples.Get"})

	names := make(map[string]bool)

	for _, tool := range registered {

		names[tool.Name()] = true

		schemas := tool.Schemas()

		if len(schemas) == 0 {
			t.Errorf("Expected schemas for tool %q", tool.Name())
		}

	}

	if names["assets"] == false {
		t.Errorf("Expected assets tool to be registered")
	}

	if names["findings"] == false {
		t.Errorf("Expected findings tool to be registered")
	}

	if names["facts"] == false {
		t.Errorf("Expected facts tool to be registered")
	}

	if names["browser"] == false {
		t.Errorf("Expected browser tool to be registered")
	}

	if names["processes"] == false {
		t.Errorf("Expected processes tool to be registered")
	}

	if names["samples"] == false {
		t.Errorf("Expected samples tool to be registered")
	}

}

func testToolset(playground string, methods []string) []types.Tool {

	store, _ := blueprints.NewStore(playground)
	harness := &types.Harness{AllowedTools: methods}

	return Toolset(store, playground, playground, "test-model", nil, false, harness, "tester", nil)

}
