package schemas

import utils_time "exocomp/utils/time"

type ChatResponse struct {
	ID      string              `json:"id"`
	Object  string              `json:"object"`
	Created utils_time.UnixTime `json:"created"`
	Choices []Choice            `json:"choices"`
	Usage   *Usage              `json:"usage,omitempty"`
}

func (response ChatResponse) Clone() ChatResponse {

	clone := response
	clone.Choices = nil

	if response.Choices != nil {

		clone.Choices = make([]Choice, len(response.Choices))

		for c, choice := range response.Choices {

			clone.Choices[c] = choice

			message := choice.Message.Clone()

			if message != nil {
				clone.Choices[c].Message = *message
			}

		}

	}

	if response.Usage != nil {

		tmp := *response.Usage
		clone.Usage = &tmp

	}

	return clone

}
