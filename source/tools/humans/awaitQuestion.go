package humans

import "exocomp/types"

func awaitQuestion(tool *Humans, question *types.Question, state *questionState) (string, error) {

	go watchQuestion(tool, question.Question, state)

	return tool.Await(question.Question)

}
