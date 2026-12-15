package clean

import utils_assets "exocomp-toolchain/internal/utils/assets"
import "fmt"
import "os"
import "path/filepath"

func Clean(base_dir string) error {

	utils_assets.ClearAssets(base_dir)

	build_dir := filepath.Join(base_dir, "build")
	public_dir := filepath.Join(base_dir, "source", "ui", "web", "public")

	operating_systems := []string{"linux", "darwin", "windows"}

	for _, operating_system := range operating_systems {

		target := filepath.Join(build_dir, operating_system)
		err0 := os.RemoveAll(target)

		if err0 == nil {

			path, _ := filepath.Rel(base_dir, target)
			fmt.Fprintf(os.Stdout, "-> Removed %s\n", path)

		} else {
			return err0
		}

	}

	generated := []string{
		filepath.Join(public_dir, "app"),
		filepath.Join(public_dir, "design"),
		filepath.Join(public_dir, "index.html"),
		filepath.Join(public_dir, "agents.html"),
		filepath.Join(public_dir, "bugs.html"),
		filepath.Join(public_dir, "changelog.html"),
		filepath.Join(public_dir, "requirements.html"),
		filepath.Join(public_dir, "assets.html"),
		filepath.Join(public_dir, "facts.html"),
		filepath.Join(public_dir, "findings.html"),
		filepath.Join(public_dir, "main.wasm"),
		filepath.Join(public_dir, "wasm_exec.js"),
		filepath.Join(public_dir, "wasm_init.js"),
	}

	for _, path := range generated {

		err1 := os.RemoveAll(path)

		if err1 == nil {

			relative, _ := filepath.Rel(base_dir, path)
			fmt.Fprintf(os.Stdout, "-> Removed %s\n", relative)

		} else {
			return err1
		}

	}

	return nil

}
