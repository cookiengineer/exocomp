package humans

import "exocomp/types"

func discardQuestion(tool *Humans, question *types.Question) {

	tool.mutex.Lock()
	delete(tool.states, question.Question)
	delete(tool.contents, question.Question)
	delete(tool.by_id, question.ID)
	tool.mutex.Unlock()

}
