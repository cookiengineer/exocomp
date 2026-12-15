package text

func isRegionalIndicator(value rune) bool {
	return value >= 0x1f1e6 && value <= 0x1f1ff
}
