package schemas

type ToolFunctionParameters struct {
	Type       string                                   `json:"type"`
	Properties map[string]ToolFunctionParameterProperty `json:"properties"`
	Required   []string                                 `json:"required"`
}

func (parameters ToolFunctionParameters) Clone() ToolFunctionParameters {

	clone := parameters
	clone.Required = nil
	clone.Properties = nil

	if parameters.Required != nil {
		clone.Required = append([]string(nil), parameters.Required...)
	}

	if parameters.Properties != nil {

		clone.Properties = make(map[string]ToolFunctionParameterProperty, len(parameters.Properties))

		for name, property := range parameters.Properties {
			clone.Properties[name] = property.Clone()
		}

	}

	return clone

}
