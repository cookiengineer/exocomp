package programstore

func IsValidName(name string) bool {

	if len(name) >= 2 && len(name) <= 64 {

		for index, chr := range name {

			if index == 0 {

				if chr < 'a' || chr > 'z' {
					return false
				}

			} else if (chr >= 'a' && chr <= 'z') || (chr >= '0' && chr <= '9') || chr == '-' || chr == '_' {
				// allowed
			} else {
				return false
			}

		}

		return true

	} else {
		return false
	}

}
