package packaging

func isValidDependant(name string) bool {

	if name == "exocomp" || name == "exocomp-programs" {
		return true
	} else {
		return false
	}

}
