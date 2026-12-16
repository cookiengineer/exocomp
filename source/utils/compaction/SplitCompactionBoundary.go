package compaction

import "exocomp/schemas"
import utils_tokens "exocomp/utils/tokens"

func SplitCompactionBoundary(messages []*schemas.Message, keep_tokens int) int {

	if len(messages) == 0 {
		return 0
	} else if keep_tokens <= 0 {
		return len(messages)
	} else {

		cut := len(messages)
		tail_tokens := 0

		for cut > 0 {

			tokens := utils_tokens.EstimateMessages([]*schemas.Message{messages[cut-1]})

			if tail_tokens == 0 || tail_tokens+tokens <= keep_tokens {

				cut--
				tail_tokens += tokens

			} else {
				break
			}

		}

		if cut < len(messages) && messages[cut] != nil && messages[cut].Role == "tool" {

			for cut > 0 {

				previous := messages[cut-1]

				if previous != nil && previous.Role == "assistant" && len(previous.ToolCalls) > 0 {
					break
				} else {
					cut--
				}

			}

			if cut > 0 && messages[cut-1] != nil && messages[cut-1].Role == "assistant" && len(messages[cut-1].ToolCalls) > 0 {
				cut--
			}

		}

		return cut

	}

}
