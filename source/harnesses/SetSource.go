package harnesses

func SetSource(name string, source string) {

	if builtin[name] == false {

		mutex.Lock()
		sources[name] = source
		mutex.Unlock()

	}

}
