package harness

func stringsOrDefault(values []string, fallback []string) []string {

	if len(values) > 0 {
		return values
	} else {
		return fallback
	}

}
