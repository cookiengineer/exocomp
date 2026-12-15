package adapters

import "exocomp/schemas"
import "testing"

func TestDeepSeek_TransformRequest(t *testing.T) {

	adapter := &DeepSeek{}
	request := schemas.ChatRequest{
		Messages: []*schemas.Message{
			{
				Role:     "assistant",
				ToolName: "files.Read",
				ToolCalls: []schemas.ToolCall{
					{
						ID:   "call_1",
						Type: "function",
						Function: schemas.ToolCallFunction{
							Name:         "files.Read",
							ArgumentsRaw: []byte(`{"path":"./x.go"}`),
						},
					},
				},
			},
		},
		Tools: []schemas.Tool{
			{
				Type: "function",
				Function: schemas.ToolFunction{
					Name: "files.Read",
				},
			},
		},
	}

	transformed := adapter.TransformRequest(request)

	if request.Messages[0].ToolName != "files.Read" {
		t.Errorf("Expected input ToolName to stay canonical, got %q", request.Messages[0].ToolName)
	}

	if request.Messages[0].ToolCalls[0].Function.Name != "files.Read" {
		t.Errorf("Expected input tool call name to stay canonical, got %q", request.Messages[0].ToolCalls[0].Function.Name)
	}

	if request.Tools[0].Function.Name != "files.Read" {
		t.Errorf("Expected input tool schema name to stay canonical, got %q", request.Tools[0].Function.Name)
	}

	if transformed.Messages[0].ToolName != "files_Read" {
		t.Errorf("Expected transformed ToolName %q, got %q", "files_Read", transformed.Messages[0].ToolName)
	}

	if transformed.Messages[0].ToolCalls[0].Function.Name != "files_Read" {
		t.Errorf("Expected transformed tool call name %q, got %q", "files_Read", transformed.Messages[0].ToolCalls[0].Function.Name)
	}

	if transformed.Tools[0].Function.Name != "files_Read" {
		t.Errorf("Expected transformed tool schema name %q, got %q", "files_Read", transformed.Tools[0].Function.Name)
	}

}

func TestDeepSeek_TransformResponse(t *testing.T) {

	adapter := &DeepSeek{}
	response := schemas.ChatResponse{
		Choices: []schemas.Choice{
			{
				Message: schemas.Message{
					Role:     "assistant",
					ToolName: "files_Read",
					ToolCalls: []schemas.ToolCall{
						{
							ID:   "call_1",
							Type: "function",
							Function: schemas.ToolCallFunction{
								Name:         "files_Read",
								ArgumentsRaw: []byte(`{"path":"./x.go"}`),
							},
						},
					},
				},
			},
		},
	}

	transformed := adapter.TransformResponse(response)

	if response.Choices[0].Message.ToolName != "files_Read" {
		t.Errorf("Expected input response ToolName to stay unchanged, got %q", response.Choices[0].Message.ToolName)
	}

	if response.Choices[0].Message.ToolCalls[0].Function.Name != "files_Read" {
		t.Errorf("Expected input response tool call name to stay unchanged, got %q", response.Choices[0].Message.ToolCalls[0].Function.Name)
	}

	if transformed.Choices[0].Message.ToolName != "files.Read" {
		t.Errorf("Expected transformed ToolName %q, got %q", "files.Read", transformed.Choices[0].Message.ToolName)
	}

	if transformed.Choices[0].Message.ToolCalls[0].Function.Name != "files.Read" {
		t.Errorf("Expected transformed tool call name %q, got %q", "files.Read", transformed.Choices[0].Message.ToolCalls[0].Function.Name)
	}

}
