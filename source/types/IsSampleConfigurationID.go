package types

func IsSampleConfigurationID(value string) bool {
	return isSamplePrefixedID("cfg_", value)
}
