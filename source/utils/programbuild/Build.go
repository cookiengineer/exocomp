package programbuild

import utils_capabilities "exocomp/utils/capabilities"
import utils_sandbox "exocomp/utils/sandbox"
import "bytes"
import "context"
import "fmt"
import "os"
import "os/exec"
import "path/filepath"
import "runtime"
import "time"

func Build(sandbox string, capabilities *utils_capabilities.Set, source_abs string, has_external bool) ([]byte, error) {

	go_path, err0 := exec.LookPath("go")

	if err0 != nil {
		return nil, fmt.Errorf("programbuild.Build: The Go toolchain is not installed.")
	} else if build_dir, err1 := os.MkdirTemp(sandbox, ".build-program-"); err1 != nil {
		return nil, fmt.Errorf("programbuild.Build: Cannot create the build directory.")
	} else {

		defer os.RemoveAll(build_dir)

		source, err2 := os.ReadFile(source_abs)

		if err2 != nil {
			return nil, fmt.Errorf("programbuild.Build: Cannot read the program source.")
		} else if err3 := os.WriteFile(filepath.Join(build_dir, "main.go"), source, 0644); err3 != nil {
			return nil, fmt.Errorf("programbuild.Build: Cannot copy the program source.")
		} else {

			if has_external == true {

				for _, name := range []string{"go.mod", "go.sum"} {

					data, err4 := os.ReadFile(filepath.Join(filepath.Dir(source_abs), name))

					if err4 != nil {
						return nil, fmt.Errorf("programbuild.Build: Source with golang.org/x imports requires %s next to it.", name)
					} else if err5 := os.WriteFile(filepath.Join(build_dir, name), data, 0644); err5 != nil {
						return nil, fmt.Errorf("programbuild.Build: Cannot copy %s.", name)
					}

				}

			}

			output_name := "out"

			if runtime.GOOS == "windows" {
				output_name = "out.exe"
			}

			arguments := []string{"build", "-trimpath", "-buildvcs=false", "-o", "./" + output_name, "./main.go"}

			if has_external == true {
				arguments = []string{"build", "-mod=readonly", "-trimpath", "-buildvcs=false", "-o", "./" + output_name, "./main.go"}
			}

			read_paths, write_paths := capabilities.SandboxPaths()
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
			defer cancel()

			cmd, err6 := utils_sandbox.CommandContextWithPermissions(ctx, sandbox, go_path, arguments, utils_sandbox.Permissions{
				ReadPaths:  read_paths,
				WritePaths: write_paths,
				Network:    capabilities.AllowsNetworkEgress(),
			})

			if err6 != nil {
				return nil, err6
			} else {

				cmd.Dir = build_dir
				cmd.Env = Env(cmd.Env, has_external, capabilities.AllowsNetworkEgress())

				buffer := bytes.Buffer{}
				cmd.Stdout = &buffer
				cmd.Stderr = &buffer

				err7 := cmd.Run()

				if err7 != nil {

					output := SanitizeOutput(buffer.String(), build_dir, sandbox)
					return nil, fmt.Errorf("programbuild.Build: Build failed:\n%s", output)

				} else if binary, err8 := os.ReadFile(filepath.Join(build_dir, output_name)); err8 != nil {
					return nil, fmt.Errorf("programbuild.Build: Cannot read the built program.")
				} else {
					return binary, nil
				}

			}

		}

	}

}
