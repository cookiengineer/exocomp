package harnesses

func IsHarness(name string) bool {

	mutex.RLock()
	_, ok := Harnesses[name]
	mutex.RUnlock()

	return ok

}
