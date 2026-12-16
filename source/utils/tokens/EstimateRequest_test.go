package tokens

import "exocomp/schemas"
import "testing"

func TestEstimateRequest(t *testing.T) {

	messages := []*schemas.Message{{Role: "user", Content: "hello"}}
	tools := []schemas.Tool{{
		Type: "function",
		Function: schemas.ToolFunction{
			Name:        "files.Read",
			Description: "read a file",
		},
	}}

	message_tokens := EstimateMessages(messages)
	request_tokens := EstimateRequest(messages, tools)

	if request_tokens <= message_tokens {
		t.Errorf("Expected request token estimate to include tool schemas")
	}

}
