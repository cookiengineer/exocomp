package programs

import "exocomp/tools/testutil"
import "exocomp/types"
import utils_capabilities "exocomp/utils/capabilities"
import utils_programstore "exocomp/utils/programstore"
import utils_chat "exocomp/utils/chat"
import "os"
import "path/filepath"
import "strings"
import "testing"

func newDefineTestTool(t *testing.T, with_capability bool) (*Programs, string) {

	t.Helper()
	testutil.RequireSandbox(t)

	playground := t.TempDir()
	sandbox := filepath.Join(playground, "sandbox")

	if err := os.MkdirAll(filepath.Join(sandbox, "tool"), 0755); err != nil {
		t.Fatalf("Expected %v to be nil", err)
	}

	capabilities := utils_capabilities.NewSet()

	if with_capability == true {

		err := capabilities.Grant([]types.Capability{
			{Type: types.CapabilityProgramsDefine, Scope: "./tool/main.go"},
		})

		if err != nil {
			t.Fatalf("Expected %v to be nil", err)
		}

	}

	tool := NewProgramsWithCapabilities([]string{"Define", "Execute", "List", "Stat"}, playground, sandbox, []string{}, capabilities)

	cache_dir, _ := utils_programstore.BinaryDir(playground)
	t.Cleanup(func() { os.RemoveAll(cache_dir) })

	return tool, sandbox

}

func writeDefineSource(t *testing.T, sandbox string, content string) {

	t.Helper()

	if err := os.WriteFile(filepath.Join(sandbox, "tool", "main.go"), []byte(content), 0644); err != nil {
		t.Fatalf("Expected %v to be nil", err)
	}

}

func TestPrograms_DefineAndExecute(t *testing.T) {

	tool, sandbox := newDefineTestTool(t, true)

	writeDefineSource(t, sandbox, `package main

import "fmt"

func main() {
	fmt.Println("defined hello")
}
`)

	result, err0 := tool.Define(utils_chat.Arguments{"name": "hello-tool", "source": "./tool/main.go"})

	if err0 != nil {
		t.Fatalf("Expected %v to be nil, got %s", err0, result)
	}

	output, err1 := tool.Execute("hello-tool", []string{})

	if err1 != nil {
		t.Fatalf("Expected %v to be nil, got %s", err1, output)
	}

	if strings.Contains(output, "defined hello") == false {
		t.Errorf("Expected program output, got %q", output)
	}

	list, err2 := tool.List()

	if err2 != nil {
		t.Fatalf("Expected %v to be nil", err2)
	}

	if strings.Contains(list, "hello-tool (defined)") == false {
		t.Errorf("Expected defined program in list, got %q", list)
	}

}

func TestPrograms_DefineRequiresCapability(t *testing.T) {

	tool, sandbox := newDefineTestTool(t, false)

	writeDefineSource(t, sandbox, "package main\nfunc main() {}\n")

	_, err0 := tool.Define(utils_chat.Arguments{"name": "hello-tool", "source": "./tool/main.go"})

	if err0 == nil {
		t.Fatal("Expected a missing capability error")
	}

	if strings.Contains(err0.Error(), "programs.Define capability") == false {
		t.Errorf("Expected capability error, got %v", err0)
	}

}

func TestPrograms_DefineRejectsReservedName(t *testing.T) {

	tool, sandbox := newDefineTestTool(t, true)

	writeDefineSource(t, sandbox, "package main\nfunc main() {}\n")

	_, err0 := tool.Define(utils_chat.Arguments{"name": "go", "source": "./tool/main.go"})

	if err0 == nil {
		t.Fatal("Expected a reserved name error")
	}

}

func TestPrograms_DefineRejectsForbiddenImport(t *testing.T) {

	tool, sandbox := newDefineTestTool(t, true)

	writeDefineSource(t, sandbox, `package main

import "github.com/example/dependency"

func main() {
	_ = dependency.Name
}
`)

	_, err0 := tool.Define(utils_chat.Arguments{"name": "forbidden-tool", "source": "./tool/main.go"})

	if err0 == nil {
		t.Fatal("Expected a forbidden import error")
	}

}

func TestPrograms_DefineRedefines(t *testing.T) {

	tool, sandbox := newDefineTestTool(t, true)

	writeDefineSource(t, sandbox, "package main\nimport \"fmt\"\nfunc main() { fmt.Println(\"v1\") }\n")

	if _, err0 := tool.Define(utils_chat.Arguments{"name": "versioned-tool", "source": "./tool/main.go"}); err0 != nil {
		t.Fatalf("Expected %v to be nil", err0)
	}

	writeDefineSource(t, sandbox, "package main\nimport \"fmt\"\nfunc main() { fmt.Println(\"v2\") }\n")

	if _, err1 := tool.Define(utils_chat.Arguments{"name": "versioned-tool", "source": "./tool/main.go", "overwrite": true}); err1 != nil {
		t.Fatalf("Expected %v to be nil", err1)
	}

	output, err2 := tool.Execute("versioned-tool", []string{})

	if err2 != nil {
		t.Fatalf("Expected %v to be nil", err2)
	}

	if strings.Contains(output, "v2") == false {
		t.Errorf("Expected redefined program output, got %q", output)
	}

}

func TestPrograms_DefineDetectsTamper(t *testing.T) {

	tool, sandbox := newDefineTestTool(t, true)

	writeDefineSource(t, sandbox, "package main\nfunc main() {}\n")

	if _, err0 := tool.Define(utils_chat.Arguments{"name": "tamper-tool", "source": "./tool/main.go"}); err0 != nil {
		t.Fatalf("Expected %v to be nil", err0)
	}

	defined, err1 := utils_programstore.Read(tool.Playground)

	if err1 != nil || len(defined) != 1 {
		t.Fatalf("Expected one defined program, got %d", len(defined))
	}

	if err2 := os.WriteFile(defined[0].BinaryPath, []byte("tampered"), 0755); err2 != nil {
		t.Fatalf("Expected %v to be nil", err2)
	}

	_, err3 := tool.Execute("tamper-tool", []string{})

	if err3 == nil {
		t.Fatal("Expected an integrity error")
	}

}
