package schemas

import "encoding/json"

type ToolFunctionParameterProperty struct {
	Type        string                                   `json:"type"`
	Description string                                   `json:"description"`
	Enum        []string                                 `json:"enum,omitempty"`
	Items       *ToolFunctionParameterProperty           `json:"items,omitempty"`
	Properties  map[string]ToolFunctionParameterProperty `json:"properties,omitempty"`
	Required    []string                                 `json:"required,omitempty"`
	Default     json.RawMessage                          `json:"default,omitempty"`
	Minimum     *float64                                 `json:"minimum,omitempty"`
	Maximum     *float64                                 `json:"maximum,omitempty"`
}

func (property ToolFunctionParameterProperty) Clone() ToolFunctionParameterProperty {

	clone := property
	clone.Enum = nil
	clone.Items = nil
	clone.Properties = nil
	clone.Required = nil
	clone.Default = nil
	clone.Minimum = nil
	clone.Maximum = nil

	if property.Enum != nil {
		clone.Enum = append([]string(nil), property.Enum...)
	}

	if property.Items != nil {

		tmp := property.Items.Clone()
		clone.Items = &tmp

	}

	if property.Properties != nil {

		clone.Properties = make(map[string]ToolFunctionParameterProperty, len(property.Properties))

		for name, item := range property.Properties {
			clone.Properties[name] = item.Clone()
		}

	}

	if property.Required != nil {
		clone.Required = append([]string(nil), property.Required...)
	}

	if property.Default != nil {
		clone.Default = append(json.RawMessage(nil), property.Default...)
	}

	if property.Minimum != nil {

		tmp := *property.Minimum
		clone.Minimum = &tmp

	}

	if property.Maximum != nil {

		tmp := *property.Maximum
		clone.Maximum = &tmp

	}

	return clone

}
