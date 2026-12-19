package c2

func dropperExtension(language string) string {

	if language == "python" {
		return "py"
	} else if language == "php" {
		return "php"
	} else {
		return "sh"
	}

}
