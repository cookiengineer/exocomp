package programs

import "encoding/json"
import "os"
import "sort"
import "testing"

func TestBundledProgramNamesMatchManifest(t *testing.T) {

	data, err0 := os.ReadFile("../../../toolchain/programs.json")

	if err0 != nil {
		t.Fatalf("Expected %v to be nil", err0)
	}

	entries := make([]struct {
		Name string `json:"name"`
	}, 0)

	if err1 := json.Unmarshal(data, &entries); err1 != nil {
		t.Fatalf("Expected %v to be nil", err1)
	}

	manifest := make([]string, 0, len(entries))

	for _, entry := range entries {
		manifest = append(manifest, entry.Name)
	}

	bundled := append([]string{}, bundledProgramNames()...)

	sort.Strings(manifest)
	sort.Strings(bundled)

	if len(manifest) != len(bundled) {
		t.Fatalf("Expected %d bundled names, got %d", len(manifest), len(bundled))
	}

	for index := range manifest {

		if manifest[index] != bundled[index] {
			t.Errorf("Expected bundled name %q, got %q", manifest[index], bundled[index])
		}

	}

}
