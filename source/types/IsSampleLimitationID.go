package types

func IsSampleLimitationID(value string) bool {
	return isSamplePrefixedID("lim_", value)
}
