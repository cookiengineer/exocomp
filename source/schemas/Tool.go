package schemas

type Tool struct {
	Type     string       `json:"type"`
	Function ToolFunction `json:"function"`
}

func (tool Tool) Clone() Tool {

	clone := tool
	clone.Function = tool.Function.Clone()

	return clone

}
