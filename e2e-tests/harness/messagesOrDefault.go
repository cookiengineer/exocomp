package harness

import "exocomp/schemas"

func messagesOrDefault(values []*schemas.Message, fallback []*schemas.Message) []*schemas.Message {

	if len(values) > 0 {
		return values
	} else {
		return fallback
	}

}
