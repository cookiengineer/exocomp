package types

import "exocomp/parsers/yaml"
import "exocomp/schemas"
import utils_fmt "exocomp/utils/fmt"
import "encoding/json"
import "fmt"
import "strings"

type Agent struct {
	Name            string             `json:"name" yaml:"name"`
	Description     string             `json:"description" yaml:"description"`
	Role            string             `json:"role" yaml:"role"`
	Model           string             `json:"model" yaml:"model"`
	Prompt          string             `json:"prompt" yaml:"prompt"`
	Temperature     float64            `json:"temperature" yaml:"temperature"`
	Messages        []*schemas.Message `json:"messages" yaml:"messages"`
	AllowedPrograms []string           `json:"allowed_programs" yaml:"allowed-programs"`
	AllowedImages   []string           `json:"allowed_images" yaml:"allowed-images"`
	AllowedTools    []string           `json:"allowed_tools" yaml:"allowed-tools"`
	Sandbox         string             `json:"sandbox" yaml:"-"`
	ContextUsage    ContextUsage       `json:"context-usage" yaml:"-"`
	Status          string             `json:"status,omitempty" yaml:"-"`
	StartedAt       schemas.Datetime   `json:"started-at,omitempty" yaml:"-"`
	FinishedAt      schemas.Datetime   `json:"finished-at,omitempty" yaml:"-"`
}

func ParseAgent(data []byte) (*Agent, error) {

	if len(data) > 2 && data[0] == '{' && data[len(data)-1] == '}' {

		agent := Agent{}
		err := json.Unmarshal(data, &agent)

		if err == nil {
			return &agent, nil
		} else {
			return nil, err
		}

	} else {

		agent := Agent{}
		err := yaml.Unmarshal(data, &agent)

		if err == nil {
			return &agent, nil
		} else {
			return nil, err
		}

	}

}

func (agent *Agent) Clone() *Agent {

	if agent == nil {
		return nil
	} else {

		clone := *agent
		clone.Messages = append([]*schemas.Message(nil), agent.Messages...)

		return &clone

	}
}

func (agent *Agent) CloneInfo() *Agent {

	if agent == nil {
		return nil
	} else {

		clone := *agent
		clone.Messages = nil

		return &clone

	}
}

func (agent *Agent) HasTools() bool {

	if len(agent.AllowedTools) > 0 {
		return true
	} else {
		return false
	}
}

func (agent *Agent) IsValid() bool {
	return agent.Validate() == nil
}

// Validate checks every property of an agent template that is loaded from a
// playground before it is allowed to replace a built-in role.
func (agent *Agent) Validate() error {

	if agent == nil {
		return fmt.Errorf("types.Agent.Validate: Agent is nil.")
	} else if strings.TrimSpace(agent.Name) == "" {
		return fmt.Errorf("types.Agent.Validate: Agent name must not be empty.")
	} else if utils_fmt.FormatAgentName(agent.Name) != agent.Name {
		return fmt.Errorf("types.Agent.Validate: Agent name %q contains invalid characters.", agent.Name)
	} else if strings.TrimSpace(agent.Description) == "" {
		return fmt.Errorf("types.Agent.Validate: Agent description must not be empty.")
	} else if utils_fmt.FormatASCII(agent.Description) != agent.Description {
		return fmt.Errorf("types.Agent.Validate: Agent description contains invalid characters.")
	} else if strings.TrimSpace(agent.Role) == "" {
		return fmt.Errorf("types.Agent.Validate: Agent role must not be empty.")
	} else if utils_fmt.FormatAgentRole(agent.Role) != agent.Role {
		return fmt.Errorf("types.Agent.Validate: Agent role %q contains invalid characters.", agent.Role)
	} else if strings.TrimSpace(agent.Model) == "" {
		return fmt.Errorf("types.Agent.Validate: Agent model must not be empty.")
	} else if utils_fmt.FormatAgentModel(agent.Model) != agent.Model {
		return fmt.Errorf("types.Agent.Validate: Agent model %q contains invalid characters.", agent.Model)
	} else if strings.TrimSpace(agent.Prompt) == "" {
		return fmt.Errorf("types.Agent.Validate: Agent prompt must not be empty.")
	} else if utils_fmt.FormatASCII(agent.Prompt) != agent.Prompt {
		return fmt.Errorf("types.Agent.Validate: Agent prompt contains invalid characters.")
	} else if agent.Temperature < 0.0 || agent.Temperature > 1.0 {
		return fmt.Errorf("types.Agent.Validate: Agent temperature %.2f must be between 0.0 and 1.0.", agent.Temperature)
	} else if utils_fmt.FormatFilePath(agent.Sandbox) != agent.Sandbox {
		return fmt.Errorf("types.Agent.Validate: Agent sandbox %q contains invalid characters.", agent.Sandbox)
	} else if validateAgentList(agent.AllowedPrograms) == false {
		return fmt.Errorf("types.Agent.Validate: Allowed programs must not contain empty, untrimmed, whitespace or duplicate entries.")
	} else if validateAgentList(agent.AllowedImages) == false {
		return fmt.Errorf("types.Agent.Validate: Allowed images must not contain empty, untrimmed, whitespace or duplicate entries.")
	} else if validateAgentTools(agent.AllowedTools) == false {
		return fmt.Errorf("types.Agent.Validate: Allowed tools must not contain empty, untrimmed, duplicate or invalid \"namespace.Method\" entries.")
	} else {
		return nil
	}

}
