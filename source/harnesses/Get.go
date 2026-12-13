package harnesses

import "exocomp/types"

func Get(name string) *types.Harness {

	mutex.RLock()
	harness, ok := Harnesses[name]
	mutex.RUnlock()

	if ok == true {
		return harness.Clone()
	} else {
		return nil
	}

}
