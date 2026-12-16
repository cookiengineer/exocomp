package types

func IsSampleBehaviorID(value string) bool {
	return isSamplePrefixedID("beh_", value)
}
