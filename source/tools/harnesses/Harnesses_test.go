package harnesses

import harness_registry "exocomp/harnesses"
import "exocomp/types"
import utils_capabilities "exocomp/utils/capabilities"
import "os"
import "path/filepath"
import "strings"
import "testing"

func newTestHarnesses(t *testing.T, playground string, capability_name string) *Harnesses {

	t.Helper()

	set := utils_capabilities.NewSet()

	if capability_name != "" {
		err := set.Grant([]types.Capability{{Type: types.CapabilityHarnessesDefine, Scope: capability_name}})

		if err != nil {
			t.Fatalf("Expected %v to be nil", err)
		}
	}

	return NewHarnessesWithCapabilities(
		[]string{"Define", "List", "Get", "Remove"},
		playground,
		playground,
		set,
	)

}

func TestHarnesses_DefineRequiresCapability(t *testing.T) {

	playground := t.TempDir()
	tool := newTestHarnesses(t, playground, "")

	_, err := tool.Define("test-no-capability", "test harness", []string{"agents.Quit"}, nil, nil, nil, "", 0, 0, false)

	if err == nil {
		t.Fatalf("Expected a capability error")
	}

	if strings.Contains(err.Error(), "Capability") == false {
		t.Errorf("Expected a capability error, got %v", err)
	}

}

func TestHarnesses_DefineListGetRemove(t *testing.T) {

	playground := t.TempDir()
	name := "test-recon"
	tool := newTestHarnesses(t, playground, name)

	t.Cleanup(func() {
		harness_registry.Delete(name)
	})

	result, err0 := tool.Define(
		name,
		"read-only reconnaissance",
		[]string{"agents.Quit", "files.Read"},
		[]string{"httpx"},
		nil,
		[]types.Capability{{Type: types.CapabilityNetworkConnect, Scope: "Example.COM"}},
		"./work/recon",
		1800,
		300,
		false,
	)

	if err0 != nil {
		t.Fatalf("Expected %v to be nil", err0)
	}

	if strings.Contains(result, "harnesses.Define:") == false {
		t.Errorf("Expected a define report, got %s", result)
	}

	harness := harness_registry.Get(name)

	if harness == nil {
		t.Fatalf("Expected harness %q to be registered", name)
	}

	if harness.DefaultSandbox != "./work/recon" {
		t.Errorf("Expected default sandbox %q, got %q", "./work/recon", harness.DefaultSandbox)
	}

	if len(harness.RequiredCapabilities) != 1 || harness.RequiredCapabilities[0].Scope != "example.com" {
		t.Errorf("Expected normalized network capability")
	}

	path := filepath.Join(playground, ".exocomp", "harnesses", name+".yaml")

	if _, err1 := os.Stat(path); os.IsNotExist(err1) == true {
		t.Errorf("Expected harness file to exist")
	}

	list, err2 := tool.List()

	if err2 != nil {
		t.Errorf("Expected %v to be nil", err2)
	} else if strings.Contains(list, name) == false {
		t.Errorf("Expected list to contain %q", name)
	}

	get, err3 := tool.Get(name)

	if err3 != nil {
		t.Errorf("Expected %v to be nil", err3)
	} else if strings.Contains(get, "read-only reconnaissance") == false {
		t.Errorf("Expected get to contain the description")
	}

	remove, err4 := tool.Remove(name)

	if err4 != nil {
		t.Errorf("Expected %v to be nil", err4)
	} else if strings.Contains(remove, "removed") == false {
		t.Errorf("Expected a remove report, got %s", remove)
	}

	if harness_registry.Get(name) != nil {
		t.Errorf("Expected harness %q to be removed", name)
	}

}

func TestHarnesses_DefineReloadsFromDisk(t *testing.T) {

	playground := t.TempDir()
	name := "test-reload"
	tool := newTestHarnesses(t, playground, name)

	t.Cleanup(func() {
		harness_registry.Delete(name)
	})

	_, err0 := tool.Define(name, "reloadable harness", []string{"agents.Quit"}, nil, nil, nil, "", 0, 0, false)

	if err0 != nil {
		t.Fatalf("Expected %v to be nil", err0)
	}

	harness_registry.Delete(name)

	if harness_registry.Get(name) != nil {
		t.Fatalf("Expected the harness to be unregistered")
	}

	err1 := harness_registry.LoadPlayground(playground)

	if err1 != nil {
		t.Fatalf("Expected %v to be nil", err1)
	}

	harness := harness_registry.Get(name)

	if harness == nil {
		t.Fatalf("Expected the harness to reload from disk")
	} else if harness.Description != "reloadable harness" {
		t.Errorf("Expected description %q, got %q", "reloadable harness", harness.Description)
	}

}

func TestHarnesses_DefineRejectsCoordinatorTools(t *testing.T) {

	playground := t.TempDir()
	name := "test-coordinator"
	tool := newTestHarnesses(t, playground, name)

	_, err := tool.Define(name, "test harness", []string{"agents.Hire", "agents.Quit"}, nil, nil, nil, "", 0, 0, false)

	if err == nil {
		t.Fatalf("Expected a coordinator tool error")
	}

	if strings.Contains(err.Error(), "main session") == false {
		t.Errorf("Expected a main session error, got %v", err)
	}

}

func TestHarnesses_DefineRequiresQuit(t *testing.T) {

	playground := t.TempDir()
	name := "test-requires-quit"
	tool := newTestHarnesses(t, playground, name)

	_, err := tool.Define(name, "test harness", []string{"files.Read"}, nil, nil, nil, "", 0, 0, false)

	if err == nil {
		t.Fatalf("Expected an agents.Quit error")
	}

	if strings.Contains(err.Error(), "agents.Quit") == false {
		t.Errorf("Expected an agents.Quit error, got %v", err)
	}

}

func TestHarnesses_DefineRejectsBuiltin(t *testing.T) {

	playground := t.TempDir()
	tool := newTestHarnesses(t, playground, "coder")

	_, err := tool.Define("coder", "override", []string{"agents.Quit"}, nil, nil, nil, "", 0, 0, false)

	if err == nil {
		t.Fatalf("Expected a built-in error")
	}

}

func TestHarnesses_DefineRejectsEscapingSandbox(t *testing.T) {

	playground := t.TempDir()
	name := "test-escaping-sandbox"
	tool := newTestHarnesses(t, playground, name)

	_, err := tool.Define(name, "test harness", []string{"agents.Quit"}, nil, nil, nil, "../escape", 0, 0, false)

	if err == nil {
		t.Fatalf("Expected an escaping sandbox error")
	}

}

func TestHarnesses_DefineOverwrite(t *testing.T) {

	playground := t.TempDir()
	name := "test-overwrite"
	tool := newTestHarnesses(t, playground, name)

	t.Cleanup(func() {
		harness_registry.Delete(name)
	})

	_, err0 := tool.Define(name, "first", []string{"agents.Quit"}, nil, nil, nil, "", 0, 0, false)

	if err0 != nil {
		t.Fatalf("Expected %v to be nil", err0)
	}

	_, err1 := tool.Define(name, "second", []string{"agents.Quit"}, nil, nil, nil, "", 0, 0, false)

	if err1 == nil {
		t.Fatalf("Expected an overwrite error")
	}

	_, err2 := tool.Define(name, "second", []string{"agents.Quit"}, nil, nil, nil, "", 0, 0, true)

	if err2 != nil {
		t.Fatalf("Expected %v to be nil", err2)
	}

	if harness_registry.Get(name).Description != "second" {
		t.Errorf("Expected the harness to be overwritten")
	}

}
