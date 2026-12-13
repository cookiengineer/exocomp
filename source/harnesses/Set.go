package harnesses

import "exocomp/types"

func Set(name string, harness *types.Harness) bool {

	if harness == nil || name != harness.Name || builtin[name] == true {
		return false
	} else {

		err := harness.Validate()

		if err == nil {

			mutex.Lock()
			Harnesses[name] = harness.Clone()
			mutex.Unlock()

			return true

		} else {
			return false
		}

	}

}
