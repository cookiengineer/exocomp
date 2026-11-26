package execution

import utils_capabilities "exocomp/utils/capabilities"

type Request struct {
	Sandbox         string
	Program         string
	Arguments       []string
	AllowedPrograms []string
	Capabilities    *utils_capabilities.Set
}
