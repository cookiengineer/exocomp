package engine

import "exocomp/schemas"
import "testing"

type dispatchTool struct {
	Methods []string
	Calls   []string
}

func (tool *dispatchTool) Name() string {
	return "files"
}

func (tool *dispatchTool) Call(method string, arguments map[string]any) (string, error) {

	tool.Calls = append(tool.Calls, method)

	return method, nil

}

func (tool *dispatchTool) GetContent(id string) (any, error) {
	return nil, nil
}

func (tool *dispatchTool) GetContentIdentifiers() []string {
	return []string{}
}

func (tool *dispatchTool) HasMethod(method string) bool {

	for _, known := range tool.Methods {

		if known == method {
			return true
		}

	}

	return false

}

func (tool *dispatchTool) Schemas() []schemas.Tool {

	result := make([]schemas.Tool, 0, len(tool.Methods))

	for _, method := range tool.Methods {

		result = append(result, schemas.Tool{
			Type: "function",
			Function: schemas.ToolFunction{
				Name: "files." + method,
			},
		})

	}

	return result

}

func TestSession_CallToolResolvesCamelCase(t *testing.T) {

	session := newTestSession()
	tool := &dispatchTool{Methods: []string{"ReadSymbol", "DefineFunc"}}
	session.SetTool(tool)

	for _, method := range []string{"ReadSymbol", "read_symbol", "Readsymbol"} {

		if err := session.CallTool("call_"+method, "files", method, map[string]any{}); err != nil {
			t.Errorf("Expected method %q to resolve, got %s", method, err)
		}

	}

	if len(tool.Calls) != 3 {
		t.Fatalf("Expected three calls, got %v", tool.Calls)
	}

	for index, method := range tool.Calls {
		if method != "ReadSymbol" {
			t.Errorf("Expected call %d to resolve to ReadSymbol, got %q", index, method)
		}
	}

	if session.GetTool("files.ReadSymbol") == nil {
		t.Errorf("Expected GetTool to resolve files.ReadSymbol")
	}

	if session.GetTool("files.DefineFunc") == nil {
		t.Errorf("Expected GetTool to resolve files.DefineFunc")
	}

}

func TestSession_CallToolResolvesRequirementsDefine(t *testing.T) {

	session := newTestSession()
	tool := &dispatchTool{Methods: []string{"DefineFunc"}}
	session.SetTool(tool)

	if err := session.CallTool("call_define", "files", "DefineFunc", map[string]any{}); err != nil {
		t.Errorf("Expected DefineFunc to resolve, got %s", err)
	}

	if len(tool.Calls) != 1 || tool.Calls[0] != "DefineFunc" {
		t.Errorf("Expected DefineFunc call, got %v", tool.Calls)
	}

}
