package programbuild

import "os"
import "path/filepath"
import "testing"

func TestValidateSourceAllowsGolangX(t *testing.T) {

	path := filepath.Join(t.TempDir(), "main.go")
	source := `package main

import "golang.org/x/net/html"

func main() {
	_ = html.EscapeString
}
`

	if err := os.WriteFile(path, []byte(source), 0644); err != nil {
		t.Fatalf("Expected %v to be nil", err)
	}

	has_external, err0 := ValidateSource(path)

	if err0 != nil {
		t.Fatalf("Expected %v to be nil", err0)
	}

	if has_external == false {
		t.Errorf("Expected golang.org/x import to be marked external")
	}

}
