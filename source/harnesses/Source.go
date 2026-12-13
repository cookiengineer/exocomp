package harnesses

func Source(name string) string {

	mutex.RLock()
	source := sources[name]
	mutex.RUnlock()

	return source

}
