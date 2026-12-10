package harness

import "exocomp/schemas"

type RecordedRequest struct {
	AgentName string
	Role      string
	Request   schemas.ChatRequest
}
