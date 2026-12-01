package sarif

func severityForScore(score float64) string {

	if score >= 9.0 {
		return "critical"
	} else if score >= 7.0 {
		return "high"
	} else if score >= 4.0 {
		return "medium"
	} else {
		return "low"
	}

}
