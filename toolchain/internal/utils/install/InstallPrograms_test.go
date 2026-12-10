package install

import utils_build "exocomp-toolchain/internal/utils/build"
import utils_root "exocomp-toolchain/internal/utils/root"

import "os"
import "path/filepath"
import "testing"

func TestInstallPrograms(t *testing.T) {

	repo_dir, err0 := utils_root.GetRoot()

	if err0 != nil {
		t.Fatalf("Cannot determine repository root: %s", err0.Error())
	}

	base_dir := t.TempDir()
	target_dir := t.TempDir()
	manifest_dir := filepath.Join(base_dir, "toolchain")
	cache_dir := filepath.Join(base_dir, "build", "cache", "linux", "amd64")

	err1 := os.MkdirAll(manifest_dir, 0755)

	if err1 != nil {
		t.Fatalf("Cannot create manifest directory: %s", err1.Error())
	}

	buffer, err2 := os.ReadFile(filepath.Join(repo_dir, "toolchain", "programs.json"))

	if err2 != nil {
		t.Fatalf("Cannot read programs manifest: %s", err2.Error())
	}

	err3 := os.WriteFile(filepath.Join(manifest_dir, "programs.json"), buffer, 0644)

	if err3 != nil {
		t.Fatalf("Cannot write programs manifest: %s", err3.Error())
	}

	err4 := os.MkdirAll(cache_dir, 0755)

	if err4 != nil {
		t.Fatalf("Cannot create cache directory: %s", err4.Error())
	}

	programs, err5 := utils_build.ReadPrograms(base_dir)

	if err5 != nil {
		t.Fatalf("Cannot read programs manifest: %s", err5.Error())
	}

	for _, program := range programs {

		source := filepath.Join(cache_dir, program.Name)
		err6 := os.WriteFile(source, []byte("binary"), 0755)

		if err6 != nil {
			t.Fatalf("Cannot write cached program %s: %s", program.Name, err6.Error())
		}

		err7 := os.WriteFile(source+".version", []byte(program.Version), 0644)

		if err7 != nil {
			t.Fatalf("Cannot write cache version for %s: %s", program.Name, err7.Error())
		}

	}

	err8 := InstallPrograms(base_dir, "linux", "amd64", target_dir)

	if err8 != nil {
		t.Fatalf("Cannot install programs: %s", err8.Error())
	}

	for _, program := range programs {

		target := filepath.Join(target_dir, program.Name)
		stat, err9 := os.Stat(target)

		if err9 != nil {
			t.Errorf("Program %s was not installed: %s", program.Name, err9.Error())
			continue
		}

		if stat.Mode().Perm() != 0755 {
			t.Errorf("Program %s has mode %s, expected 0755", program.Name, stat.Mode().Perm())
		}

	}

}
