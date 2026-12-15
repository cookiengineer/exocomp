package schemas

import "encoding/json"

type ToolCallFunction struct {
	Name         string          `json:"name" yaml:"name"`
	ArgumentsRaw json.RawMessage `json:"arguments" yaml:"arguments"` // some models return JSON string
	// Arguments map[string]any `json:"arguments"`
}

func (function ToolCallFunction) Clone() ToolCallFunction {

	clone := function

	if function.ArgumentsRaw != nil {
		clone.ArgumentsRaw = append(json.RawMessage(nil), function.ArgumentsRaw...)
	}

	return clone

}
