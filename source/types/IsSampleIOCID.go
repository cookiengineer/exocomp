package types

func IsSampleIOCID(value string) bool {
	return isSamplePrefixedID("ioc_", value)
}
