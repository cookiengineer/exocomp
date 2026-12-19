package capabilities

import "exocomp/types"

// Capability is the wire type owned by exocomp/types. The alias keeps the
// capability package API concise without duplicating the type.
type Capability = types.Capability

const (
	CapabilityFilesRead       = types.CapabilityFilesRead
	CapabilityFilesWrite      = types.CapabilityFilesWrite
	CapabilityNetworkConnect  = types.CapabilityNetworkConnect
	CapabilityNetworkLateral  = types.CapabilityNetworkLateral
	CapabilityC2Operate       = types.CapabilityC2Operate
	CapabilityC2Persist       = types.CapabilityC2Persist
	CapabilityProgramsDefine  = types.CapabilityProgramsDefine
	CapabilityHarnessesDefine = types.CapabilityHarnessesDefine
)
