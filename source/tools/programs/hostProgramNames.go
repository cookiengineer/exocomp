package programs

// hostProgramNames returns the native programs that agents may currently use.
// Keep this list in sync with allowed-programs in source/agents/*.yaml.
// Bundled Go programs are listed in bundledProgramNames instead.
func hostProgramNames() []string {

	return []string{
		"curl",
		"file",
		"gcc",
		"go",
		"gofmt",
		"gopls",
		"hexdump",
		"ltrace",
		"masscan",
		"nc",
		"nmap",
		"objdump",
		"rasm2",
		"readelf",
		"strace",
		"strings",
		"xxd",
	}

}
