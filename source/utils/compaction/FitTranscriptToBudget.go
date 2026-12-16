package compaction

import "exocomp/schemas"
import utils_tokens "exocomp/utils/tokens"

func FitTranscriptToBudget(prior_summary string, messages []*schemas.Message, max_tokens int) string {

	if max_tokens < 512 {
		max_tokens = 512
	}

	if len(messages) > 0 {

		start := 0
		omitted := 0
		max_chars := 0

		for _, limit := range []int{4000, 1000, 300} {

			max_chars = limit
			prompt := buildBudgetedPrompt(prior_summary, messages, omitted, max_chars)

			if utils_tokens.EstimateTokens(prompt) <= max_tokens {
				return prompt
			}

		}

		for start < len(messages)-1 {

			start++
			omitted = start
			prompt := buildBudgetedPrompt(prior_summary, messages[start:], omitted, max_chars)

			if utils_tokens.EstimateTokens(prompt) <= max_tokens {
				return prompt
			}

		}

		return buildBudgetedPrompt(prior_summary, messages[len(messages)-1:], omitted, max_chars)

	} else {
		return buildBudgetedPrompt(prior_summary, messages, 0, 4000)
	}

}
