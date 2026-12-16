package tokens

func EstimateBytes(content []byte) int {

	if len(content) > 0 {

		result := int(float64(len(content)) / 4.0)

		if result > 0 {
			return result
		} else {
			return 1
		}

	} else {
		return 0
	}

}
