package types

func IsAttackTechniqueID(value string) bool {

	if len(value) != 5 && len(value) != 9 {
		return false
	} else if value[0] != 'T' {
		return false
	} else if len(value) == 9 && value[5] != '.' {
		return false
	}

	for index := 1; index < len(value); index++ {

		if index == 5 && len(value) == 9 {
			continue
		} else if value[index] < '0' || value[index] > '9' {
			return false
		}

	}

	return true

}
