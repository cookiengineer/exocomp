package harness

type FileAssert struct {
	Path     string `json:"path"`
	Contains string `json:"contains"`
	Exists   *bool  `json:"exists"`
}
