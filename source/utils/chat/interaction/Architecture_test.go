package interaction

import "go/parser"
import "go/token"
import "os"
import "path/filepath"
import "strings"
import "testing"

// The shared interaction package must remain usable by both the native TUI and
// the WASM app. It therefore cannot depend on either UI toolkit.
func TestNoUIImports(t *testing.T) {

	entries, err := os.ReadDir(".")

	if err != nil {
		t.Fatal(err)
	}

	for _, entry := range entries {

		if entry.IsDir() == true || strings.HasSuffix(entry.Name(), ".go") == false || strings.HasSuffix(entry.Name(), "_test.go") == true {
			continue
		}

		file, err := parser.ParseFile(token.NewFileSet(), filepath.Join(".", entry.Name()), nil, parser.ImportsOnly)

		if err != nil {
			t.Fatal(err)
		}

		for _, spec := range file.Imports {

			path := strings.Trim(spec.Path.Value, "\"")

			if strings.HasPrefix(path, "exocomp/ui/") == true || strings.HasPrefix(path, "exocomp-app/") == true || strings.HasPrefix(path, "github.com/cookiengineer/gooey") == true || path == "syscall/js" {
				t.Errorf("%s imports UI package %q", entry.Name(), path)
			}

		}

	}

}
