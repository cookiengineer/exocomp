package main

import "exocomp-toolchain/internal/utils/packaging"
import utils_root "exocomp-toolchain/internal/utils/root"
import "flag"
import "fmt"
import "os"
import "runtime"
import "time"

func main() {

	version := flag.String("version", time.Now().Format("2006.01.02"), "package version (YYYY.MM.DD)")
	release := flag.Int("release", 1, "package release or Debian revision")
	architecture := flag.String("arch", runtime.GOARCH, "target architecture")
	output := flag.String("out", "build/packages", "output directory")

	flag.Parse()

	base_dir, err0 := utils_root.GetRoot()

	if err0 == nil {

		err1 := packaging.BuildPackages(base_dir, *version, *release, *architecture, *output)

		if err1 != nil {

			fmt.Fprintf(os.Stderr, "!! Error: %s\n", err1.Error())
			os.Exit(1)

		} else {
			fmt.Fprint(os.Stdout, "\nDone.\n")
		}

	} else {

		fmt.Fprintf(os.Stderr, "!! Error: %s\n", err0.Error())
		os.Exit(1)

	}

}
