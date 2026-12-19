package build

import "fmt"
import "os"
import "path/filepath"

func BuildExocomps(base_dir string, operating_system string, architecture string) {

	build_dir := filepath.Join(base_dir, "build")
	source_dir := filepath.Join(base_dir, "source")
	exocomps_dir := filepath.Join(base_dir, "installer", "assets", "exocomps")

	err01 := os.MkdirAll(filepath.Join(build_dir, operating_system), 0755)
	err02 := os.MkdirAll(exocomps_dir, 0755)

	if err01 == nil && err02 == nil {

		builds := []struct {
			name   string
			output string
			source string
		}{
			{
				name:   "exocomp",
				output: filepath.Join(exocomps_dir, "exocomp"),
				source: "./cmds/exocomp/main.go",
			},
			{
				name:   "exocomp-agent",
				output: filepath.Join(exocomps_dir, "exocomp-agent"),
				source: "./cmds/exocomp-agent/main.go",
			},
			{
				name:   "agimus",
				output: filepath.Join(exocomps_dir, "agimus"),
				source: "./cmds/agimus/main.go",
			},
			{
				name:   "exocomp-sandbox",
				output: filepath.Join(exocomps_dir, "exocomp-sandbox"),
				source: "./cmds/exocomp-sandbox/main.go",
			},
			{
				name:   "exocomp-web",
				output: filepath.Join(exocomps_dir, "exocomp-web"),
				source: "./cmds/exocomp-web/main.go",
			},
			{
				name:   "exocomp-c2d",
				output: filepath.Join(exocomps_dir, "exocomp-c2d"),
				source: "./cmds/exocomp-c2d/main.go",
			},
			{
				name:   "exocomp",
				output: filepath.Join(build_dir, operating_system, "exocomp"),
				source: "./cmds/exocomp/main.go",
			},
			{
				name:   "exocomp-agent",
				output: filepath.Join(build_dir, operating_system, "exocomp-agent"),
				source: "./cmds/exocomp-agent/main.go",
			},
			{
				name:   "agimus",
				output: filepath.Join(build_dir, operating_system, "agimus"),
				source: "./cmds/agimus/main.go",
			},
			{
				name:   "exocomp-sandbox",
				output: filepath.Join(build_dir, operating_system, "exocomp-sandbox"),
				source: "./cmds/exocomp-sandbox/main.go",
			},
			{
				name:   "exocomp-web",
				output: filepath.Join(build_dir, operating_system, "exocomp-web"),
				source: "./cmds/exocomp-web/main.go",
			},
			{
				name:   "exocomp-c2d",
				output: filepath.Join(build_dir, operating_system, "exocomp-c2d"),
				source: "./cmds/exocomp-c2d/main.go",
			},
		}

		for _, build := range builds {

			err := Build(source_dir, build.source, build.output, []string{}, operating_system, architecture)
			path, _ := filepath.Rel(base_dir, build.output)

			if err == nil {
				fmt.Fprintf(os.Stdout, "-> Built %s\n", path)
			} else {
				fmt.Fprintf(os.Stderr, "!! Error building %s: %s\n", path, err.Error())
			}

		}

	} else {

		if err01 != nil {
			fmt.Fprintf(os.Stderr, "!! Error: %s\n", err01.Error())
		}

		if err02 != nil {
			fmt.Fprintf(os.Stderr, "!! Error: %s\n", err02.Error())
		}

	}

}
