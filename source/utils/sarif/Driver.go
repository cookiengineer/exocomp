package sarif

type Driver struct {
	Name  string `json:"name"`
	Rules []Rule `json:"rules"`
}
