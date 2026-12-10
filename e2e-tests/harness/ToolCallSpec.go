package harness

type ToolCallSpec struct {
	Name      string         `json:"name"`
	Arguments map[string]any `json:"arguments"`
}
