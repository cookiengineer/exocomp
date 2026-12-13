package slices

import "sort"

// SortedUniqueStrings removes duplicates and empty values, then sorts.
func SortedUniqueStrings(values []string) []string {

	result := UniqueStrings(values)
	sort.Strings(result)

	return result

}
