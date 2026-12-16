package types

func IsSampleTTPID(value string) bool {
	return isSamplePrefixedID("ttp_", value)
}
