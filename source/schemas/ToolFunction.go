package schemas

type ToolFunction struct {
	Name        string                 `json:"name"`
	Description string                 `json:"description"`
	Parameters  ToolFunctionParameters `json:"parameters"`
}

func (function ToolFunction) Clone() ToolFunction {

	clone := function
	clone.Parameters = function.Parameters.Clone()

	return clone

}
