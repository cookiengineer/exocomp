package harnesses

func Delete(name string) bool {

	if builtin[name] == true {
		return false
	} else {

		mutex.Lock()
		_, ok := Harnesses[name]
		delete(Harnesses, name)
		delete(sources, name)
		mutex.Unlock()

		return ok

	}

}
