package schemas

import "encoding/json"
import "strings"
import "testing"

func TestToolFunctionParametersClonePreservesEmptyRequired(t *testing.T) {

	parameters := ToolFunctionParameters{
		Type:       "object",
		Properties: map[string]ToolFunctionParameterProperty{},
		Required:   []string{},
	}

	clone := parameters.Clone()

	if clone.Required == nil {
		t.Errorf("Expected cloned empty Required to stay non-nil")
	}

	if clone.Properties == nil {
		t.Errorf("Expected cloned empty Properties to stay non-nil")
	}

	data, err0 := json.Marshal(Tool{
		Type: "function",
		Function: ToolFunction{
			Name:       "agents.List",
			Parameters: clone,
		},
	})

	if err0 != nil {
		t.Fatalf("Expected marshal to succeed, got %v", err0)
	}

	if strings.Contains(string(data), `"required":null`) == true {
		t.Errorf("Expected empty required array, got %s", string(data))
	}

	if strings.Contains(string(data), `"required":[]`) == false {
		t.Errorf("Expected empty required array, got %s", string(data))
	}

}

func TestToolFunctionParameterPropertyClonePreservesEmptySlices(t *testing.T) {

	property := ToolFunctionParameterProperty{
		Type:     "object",
		Enum:     []string{},
		Required: []string{},
		Default:  json.RawMessage{},
	}

	clone := property.Clone()

	if clone.Enum == nil {
		t.Errorf("Expected cloned empty Enum to stay non-nil")
	}

	if clone.Required == nil {
		t.Errorf("Expected cloned empty Required to stay non-nil")
	}

	if clone.Default == nil {
		t.Errorf("Expected cloned empty Default to stay non-nil")
	}

}
