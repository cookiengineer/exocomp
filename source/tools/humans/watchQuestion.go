package humans

func watchQuestion(tool *Humans, question string, state *questionState) {

	<-state.ctx.Done()

	tool.mutex.Lock()

	_, still_waiting := tool.states[question]

	content := tool.contents[question]

	if still_waiting == true {

		delete(tool.states, question)

		if content != nil {
			delete(tool.by_id, content.ID)
		}

	}

	tool.mutex.Unlock()

	if still_waiting == true {

		close(state.done)

		if tool.OnDone != nil && content != nil {
			tool.OnDone(content)
		}

	}

}
