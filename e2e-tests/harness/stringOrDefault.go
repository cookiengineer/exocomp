package harness

func stringOrDefault(value string, fallback string) string {

	if value != "" {
		return value
	} else {
		return fallback
	}

}
