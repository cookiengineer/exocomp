package layout

func width(available int, policy Policy) int {

	if policy.Divisor < 1 {
		return 0
	} else {

		result := available / policy.Divisor

		if result < policy.Min {
			result = policy.Min
		}

		if result > policy.Max {
			result = policy.Max
		}

		return result

	}

}
