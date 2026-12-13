package harnesses

func IsBuiltinHarness(name string) bool {
	return builtin[name]
}
