package facts

import utils_chat "exocomp/utils/chat"

func factLimit(arguments utils_chat.Arguments) int {

	limit := factsDefaultLimit

	if value, ok := arguments.Int("limit"); ok == true && value > 0 {
		limit = value
	}

	if limit > factsMaxLimit {
		limit = factsMaxLimit
	}

	return limit

}
