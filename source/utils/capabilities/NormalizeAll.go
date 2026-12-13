package capabilities

// NormalizeAll validates and canonicalizes a list of capabilities.
func NormalizeAll(values []Capability) ([]Capability, error) {

	result := make([]Capability, 0, len(values))

	for _, value := range values {

		normalized, err := Normalize(value)

		if err == nil {
			result = append(result, normalized)
		} else {
			return nil, err
		}

	}

	return result, nil

}
