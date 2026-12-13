package types

import "strings"

func validateHarnessCapabilities(values []Capability) bool {

	seen := make(map[string]bool, len(values))

	for _, value := range values {

		if value.Type != strings.TrimSpace(value.Type) || value.Scope != strings.TrimSpace(value.Scope) {
			return false
		} else if value.Type == "" || value.Scope == "" {
			return false
		} else if seen[value.Key()] == true {
			return false
		}

		switch value.Type {

		case CapabilityFilesRead, CapabilityFilesWrite, CapabilityNetworkConnect, CapabilityProgramsDefine, CapabilityHarnessesDefine:
			seen[value.Key()] = true

		default:
			return false

		}

	}

	return true

}
