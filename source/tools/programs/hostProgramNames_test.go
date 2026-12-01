package programs

import "encoding/json"
import "os"
import "testing"

func TestHostProgramNamesMatchNativePackages(t *testing.T) {

	files := []string{
		"../../../toolchain/native-packages/archlinux.json",
		"../../../toolchain/native-packages/debian.json",
	}

	for _, file := range files {

		data, err0 := os.ReadFile(file)

		if err0 != nil {
			t.Fatalf("Expected %v to be nil", err0)
		}

		entries := make(map[string]struct {
			Commands []string `json:"commands"`
		})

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
				t.Errorf("Expected %s to contain host program %q", file, name)
			}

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
