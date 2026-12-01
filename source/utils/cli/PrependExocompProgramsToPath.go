package cli

import "os"
import "strings"

// PrependExocompProgramsToPath makes the packaged exocomp programs available
// to the current process and its children. The programs live outside PATH so
// that they do not shadow system programs for the user's own shell sessions.
func PrependExocompProgramsToPath() {

	programs_dir := strings.TrimSpace(os.Getenv("EXOCOMP_PROGRAMS"))

	if programs_dir == "" {
		programs_dir = "/opt/exocomp-programs/bin"
	}

	stat, err0 := os.Stat(programs_dir)

	if err0 == nil && stat.IsDir() == true {

		current := os.Getenv("PATH")

		for _, entry := range strings.Split(current, string(os.PathListSeparator)) {

			if entry == programs_dir {
				return
			}

		}

		if current == "" {
			os.Setenv("PATH", programs_dir)
		} else {
			os.Setenv("PATH", programs_dir+string(os.PathListSeparator)+current)
		}

	}

}
