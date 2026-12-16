package types

func IsSampleID(value string) bool {
	return isSamplePrefixedID("smp_", value)
}
