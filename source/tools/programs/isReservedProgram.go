package programs

import "slices"

func isReservedProgram(tool *Programs, name string) bool {

	if slices.Contains(bundledProgramNames(), name) == true || slices.Contains(hostProgramNames(), name) == true {

		return true

	} else if tool.Blueprints == nil {
		return false
	} else {
		return slices.Contains(tool.Blueprints.ReservedProgramNames(), name)
	}

}
