package types

func IsSampleDetectionID(value string) bool {
	return isSamplePrefixedID("det_", value)
}
