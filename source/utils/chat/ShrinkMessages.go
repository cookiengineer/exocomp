package chat

import "exocomp/schemas"

func ShrinkMessages(messages []*schemas.Message) []*schemas.Message {

	result, _ := ShrinkMessagesWithRemovals(messages)

	return result

}
