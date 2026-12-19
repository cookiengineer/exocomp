package types

type SampleArtifactKind string

const (
	SampleArtifactKindOriginal       SampleArtifactKind = "original"
	SampleArtifactKindUnpacked       SampleArtifactKind = "unpacked"
	SampleArtifactKindFormatted      SampleArtifactKind = "formatted"
	SampleArtifactKindConfiguration  SampleArtifactKind = "configuration"
	SampleArtifactKindDisassembly    SampleArtifactKind = "disassembly"
	SampleArtifactKindMetadata       SampleArtifactKind = "metadata"
	SampleArtifactKindPCAP           SampleArtifactKind = "pcap"
	SampleArtifactKindTrace          SampleArtifactKind = "trace"
	SampleArtifactKindFilesystemDiff SampleArtifactKind = "filesystem_diff"
	SampleArtifactKindProcessTree    SampleArtifactKind = "process_tree"
	SampleArtifactKindMemorySnapshot SampleArtifactKind = "memory_snapshot"
	SampleArtifactKindYARA           SampleArtifactKind = "yara"
	SampleArtifactKindSigma          SampleArtifactKind = "sigma"
	SampleArtifactKindPoC            SampleArtifactKind = "poc"
	SampleArtifactKindReport         SampleArtifactKind = "report"
	SampleArtifactKindImplant        SampleArtifactKind = "implant"
	SampleArtifactKindDropper        SampleArtifactKind = "dropper"
	SampleArtifactKindShellcode      SampleArtifactKind = "shellcode"
	SampleArtifactKindC2Profile      SampleArtifactKind = "c2_profile"
	SampleArtifactKindOther          SampleArtifactKind = "other"
)

func (kind SampleArtifactKind) IsValid() bool {

	switch kind {

	case SampleArtifactKindOriginal,
		SampleArtifactKindUnpacked,
		SampleArtifactKindFormatted,
		SampleArtifactKindConfiguration,
		SampleArtifactKindDisassembly,
		SampleArtifactKindMetadata,
		SampleArtifactKindPCAP,
		SampleArtifactKindTrace,
		SampleArtifactKindFilesystemDiff,
		SampleArtifactKindProcessTree,
		SampleArtifactKindMemorySnapshot,
		SampleArtifactKindYARA,
		SampleArtifactKindSigma,
		SampleArtifactKindPoC,
		SampleArtifactKindReport,
		SampleArtifactKindImplant,
		SampleArtifactKindDropper,
		SampleArtifactKindShellcode,
		SampleArtifactKindC2Profile,
		SampleArtifactKindOther:
		return true

	default:
		return false

	}

}
