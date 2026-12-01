package programs

import "encoding/json"
import "os"
import "testing"

func TestHostProgramNamesMatchNativeManifest(t *testing.T) {

	data, err0 := os.ReadFile("../../../toolchain/native-programs.json")

	if err0 != nil {
		t.Fatalf("Expected %v to be nil", err0)
	}

	entries := make([]struct {
		Commands []string `json:"commands"`
	}, 0)

	if err1 := json.Unmarshal(data, &entries); err1 != nil {
		t.Fatalf("Expected %v to be nil", err1)
	}

	available := make(map[string]bool)

	for _, entry := range entries {
		for _, command := range entry.Commands {
			available[command] = true
		}
	}

	for _, name := range hostProgramNames() {

		if available[name] == false {
			t.Errorf("Expected native manifest to contain host program %q", name)
		}

	}

}

func TestHostProgramNamesContainMasscan(t *testing.T) {

	found := false

	for _, name := range hostProgramNames() {

		if name == "masscan" {
			found = true
			break
		}

	}

	if found == false {
		t.Errorf("Expected host programs to contain \"masscan\"")
	}

}
