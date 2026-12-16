package schemas

type ChatRequest struct {
	Model       string     `json:"model"`
	Messages    []*Message `json:"messages"`
	Stream      bool       `json:"stream"`
	Temperature float64    `json:"temperature"`
	Tools       []Tool     `json:"tools"`
	ToolChoice  string     `json:"tool_choice,omitempty"`
	Options     *Options   `json:"options,omitempty"`
}

func (request ChatRequest) Clone() ChatRequest {

	clone := request
	clone.Messages = nil
	clone.Tools = nil

	if request.Messages != nil {

		clone.Messages = make([]*Message, len(request.Messages))

		for m, message := range request.Messages {
			clone.Messages[m] = message.Clone()
		}

	}

	if request.Tools != nil {

		clone.Tools = make([]Tool, len(request.Tools))

		for t, tool := range request.Tools {
			clone.Tools[t] = tool.Clone()
		}

	}

	if request.Options != nil {

		tmp := *request.Options
		clone.Options = &tmp

	}

	return clone

}
