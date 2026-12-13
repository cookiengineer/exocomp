package capabilities

import "fmt"

// NormalizeCovered validates a list and verifies that the set covers every entry.
func NormalizeCovered(set *Set, values []Capability) ([]Capability, error) {

	normalized, err := NormalizeAll(values)

	if err == nil {

		missing, err1 := set.Missing(normalized)

		if err1 == nil {

			if len(missing) > 0 {
				return nil, fmt.Errorf("capabilities.NormalizeCovered: Missing capability \"%s\".", missing[0].Label())
			} else {
				return normalized, nil
			}

		} else {
			return nil, err1
		}

	} else {
		return nil, err
	}

}
