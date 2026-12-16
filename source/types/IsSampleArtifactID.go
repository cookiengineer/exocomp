package types

func IsSampleArtifactID(value string) bool {
	return isSamplePrefixedID("art_", value)
}
