package harness

func floatOrDefault(value float64, fallback float64) float64 {

	if value != 0.0 {
		return value
	} else {
		return fallback
	}

}
