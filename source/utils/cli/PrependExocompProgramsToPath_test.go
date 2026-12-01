package cli

import "os"
import "strings"
import "testing"

func TestPrependExocompProgramsToPath(t *testing.T) {

	programs_dir := t.TempDir()
	t.Setenv("EXOCOMP_PROGRAMS", programs_dir)
	t.Setenv("PATH", "/usr/bin")

	PrependExocompProgramsToPath()

	path := os.Getenv("PATH")
	prefix := programs_dir + string(os.PathListSeparator)

	if strings.HasPrefix(path, prefix) == false {
		t.Errorf("Expected PATH to start with %q, got %q", prefix, path)
	}

	PrependExocompProgramsToPath()

	if strings.Count(os.Getenv("PATH"), programs_dir) != 1 {
		t.Errorf("Expected PATH to contain %q once, got %q", programs_dir, os.Getenv("PATH"))
	}

}

func TestPrependExocompProgramsToPathMissingDirectory(t *testing.T) {

	programs_dir := t.TempDir()
	missing := programs_dir + "/missing"

	t.Setenv("EXOCOMP_PROGRAMS", missing)
	t.Setenv("PATH", "/usr/bin")

	PrependExocompProgramsToPath()

	if os.Getenv("PATH") != "/usr/bin" {
		t.Errorf("Expected PATH to stay unchanged, got %q", os.Getenv("PATH"))
	}

}
