package harnesses

import "os"
import "path/filepath"
import "strings"
import "testing"

func TestHarnesses_ContainsExpectedHarnesses(t *testing.T) {

	expected := []string{
		"architect",
		"coder",
		"exploiter",
		"pentest-lead",
		"reproducer",
		"reverser",
		"software-lead",
		"summarizer",
		"tester",
		"threathunter",
		"webresearcher",
		"webscanner",
	}

	for _, name := range expected {

		harness := Get(name)

		if harness == nil {
			t.Errorf("Expected harness %q to be present", name)
		} else if IsBuiltinHarness(name) == false {
			t.Errorf("Expected harness %q to be built-in", name)
		} else if harness.Validate() != nil {
			t.Errorf("Expected harness %q to be valid", name)
		}

	}

}

func TestHarnesses_LoadPlaygroundPrecedence(t *testing.T) {

	playground := t.TempDir()
	name := "test-load-precedence"

	project_folder := filepath.Join(playground, "harnesses")
	runtime_folder := filepath.Join(playground, ".exocomp", "harnesses")

	err0 := os.MkdirAll(project_folder, 0755)

	if err0 != nil {
		t.Fatalf("Expected %v to be nil", err0)
	}

	err1 := os.MkdirAll(runtime_folder, 0755)

	if err1 != nil {
		t.Fatalf("Expected %v to be nil", err1)
	}

	project_yaml := "name: " + name + "\ndescription: project harness\nallowed-tools:\n  - agents.Quit\n"
	runtime_yaml := "name: " + name + "\ndescription: runtime harness\nallowed-tools:\n  - agents.Quit\n"

	err2 := os.WriteFile(filepath.Join(project_folder, name+".yaml"), []byte(project_yaml), 0644)

	if err2 != nil {
		t.Fatalf("Expected %v to be nil", err2)
	}

	err3 := os.WriteFile(filepath.Join(runtime_folder, name+".yaml"), []byte(runtime_yaml), 0644)

	if err3 != nil {
		t.Fatalf("Expected %v to be nil", err3)
	}

	err4 := LoadPlayground(playground)

	if err4 != nil {
		t.Fatalf("Expected %v to be nil", err4)
	}

	harness := Get(name)

	if harness == nil {
		t.Fatalf("Expected harness %q to be loaded", name)
	} else if harness.Description != "runtime harness" {
		t.Errorf("Expected runtime harness to win, got %q", harness.Description)
	} else if Source(name) != "runtime" {
		t.Errorf("Expected runtime source, got %q", Source(name))
	}

	Delete(name)

}

func TestHarnesses_LoadPlaygroundRejectsBuiltinOverride(t *testing.T) {

	playground := t.TempDir()
	folder := filepath.Join(playground, "harnesses")

	err0 := os.MkdirAll(folder, 0755)

	if err0 != nil {
		t.Fatalf("Expected %v to be nil", err0)
	}

	override := "name: coder\ndescription: overridden coder\nallowed-tools:\n  - agents.Quit\n"
	err1 := os.WriteFile(filepath.Join(folder, "coder.yaml"), []byte(override), 0644)

	if err1 != nil {
		t.Fatalf("Expected %v to be nil", err1)
	}

	err2 := LoadPlayground(playground)

	if err2 == nil {
		t.Fatalf("Expected a built-in override error")
	}

	if strings.Contains(err2.Error(), "built-in") == false {
		t.Errorf("Expected a built-in error, got %v", err2)
	}

	if Get("coder").Description == "overridden coder" {
		t.Errorf("Expected the built-in coder harness to stay unchanged")
	}

}
