package harnesses

import "sort"

func Names() []string {

	mutex.RLock()
	result := make([]string, 0, len(Harnesses))

	for name := range Harnesses {
		result = append(result, name)
	}

	mutex.RUnlock()

	sort.Strings(result)

	return result

}
