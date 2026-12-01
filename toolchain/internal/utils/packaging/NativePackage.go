package packaging

type NativePackage struct {
	Name        string   `json:"-"`
	Commands    []string `json:"commands"`
	RequiredBy  []string `json:"required-by"`
	OptionalBy  []string `json:"optional-by"`
	Description string   `json:"description"`
}
