package utils

func NormalizeIndex(index int, length int) int {

	if index < 0 {
		return 0
	} else if index >= length {
		return length - 1
	} else {
		return index
	}

}
