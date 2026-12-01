package components

import "exocomp/types"

func containsProgramsDefineCapability(capabilities []types.Capability) bool {

	for _, capability := range capabilities {

		if capability.Type == types.CapabilityProgramsDefine {
			return true
		}

	}

	return false

}
