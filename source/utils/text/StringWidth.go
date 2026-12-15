package text

func StringWidth(text string) int {

	width := 0

	for _, cluster := range Graphemes(text) {
		width += clusterWidth(cluster)
	}

	return width

}
