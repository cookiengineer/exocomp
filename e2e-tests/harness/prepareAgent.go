package harness

import "exocomp/engine"
import "exocomp/types"

func prepareAgent(backup *engine.Session, fresh *types.Agent, workspace string) *types.Agent {

	var agent *types.Agent

	if backup.Agent != nil {
		agent = backup.Agent
	} else {
		agent = fresh
	}

	agent.Name = stringOrDefault(agent.Name, fresh.Name)
	agent.Role = stringOrDefault(agent.Role, fresh.Role)
	agent.Model = stringOrDefault(agent.Model, fresh.Model)
	agent.Prompt = stringOrDefault(agent.Prompt, fresh.Prompt)
	agent.Messages = messagesOrDefault(agent.Messages, fresh.Messages)
	agent.AllowedTools = stringsOrDefault(agent.AllowedTools, fresh.AllowedTools)
	agent.AllowedPrograms = stringsOrDefault(agent.AllowedPrograms, fresh.AllowedPrograms)
	agent.AllowedImages = stringsOrDefault(agent.AllowedImages, fresh.AllowedImages)
	agent.Temperature = floatOrDefault(agent.Temperature, fresh.Temperature)
	agent.Sandbox = workspace

	return agent

}
