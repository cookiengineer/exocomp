package types

import "exocomp/parsers/yaml"
import "exocomp/schemas"
import utils_fmt "exocomp/utils/fmt"
import "encoding/json"
import "fmt"
import "strings"

type Agent struct {
	*Harness `json:"harness,omitempty" yaml:"-"`

	Name         string             `json:"name" yaml:"name"`
	Description  string             `json:"description" yaml:"description"`
	Role         string             `json:"role" yaml:"role"`
	Model        string             `json:"model" yaml:"model"`
	Prompt       string             `json:"prompt" yaml:"prompt"`
	Temperature  float64            `json:"temperature" yaml:"temperature"`
	Messages     []*schemas.Message `json:"messages" yaml:"messages"`
	Compaction   *CompactionState   `json:"compaction,omitempty" yaml:"-"`
	Sandbox      string             `json:"sandbox" yaml:"-"`
	ContextUsage ContextUsage       `json:"context-usage" yaml:"-"`
	Status       string             `json:"status,omitempty" yaml:"-"`
	StartedAt    schemas.Datetime   `json:"started-at,omitempty" yaml:"-"`
	FinishedAt   schemas.Datetime   `json:"finished-at,omitempty" yaml:"-"`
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

		profile := AgentProfile{}
		err := yaml.Unmarshal(data, &profile)

		if err == nil && profile.Harness == "" {
			return NewAgentFromProfile(&profile, nil), nil
		} else if err == nil {
			return nil, fmt.Errorf("types.Agent.ParseAgent: Harness profiles must be loaded through ParseAgentProfile.")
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
		clone.Harness = agent.Harness.Clone()
		clone.Messages = append([]*schemas.Message(nil), agent.Messages...)

		if agent.Compaction != nil {

			tmp := *agent.Compaction
			clone.Compaction = &tmp

		}

		return &clone

	}
}

func (agent *Agent) CloneInfo() *Agent {

	if agent == nil {
		return nil
	} else {

		clone := *agent
		clone.Harness = agent.Harness.Clone()
		clone.Messages = nil

		return &clone

	}
}

func (agent *Agent) HasTools() bool {

	if agent.Harness != nil && len(agent.Harness.AllowedTools) > 0 {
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
	} else if utils_fmt.FormatIdentifier(agent.Role) != agent.Role {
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
	} else if agent.Harness == nil {
		return fmt.Errorf("types.Agent.Validate: Agent harness must not be nil.")
	} else {

		err := agent.Harness.Validate()

		if err == nil {
			return nil
		} else {
			return fmt.Errorf("types.Agent.Validate: %s", err.Error())
		}

	}

}

func (agent Agent) MarshalJSON() ([]byte, error) {

	harness_name := ""
	allowed_programs := []string(nil)
	allowed_images := []string(nil)
	allowed_tools := []string(nil)

	if agent.Harness != nil {

		harness_name = agent.Harness.Name
		allowed_programs = agent.Harness.AllowedPrograms
		allowed_images = agent.Harness.AllowedImages
		allowed_tools = agent.Harness.AllowedTools

	}

	return json.Marshal(struct {
		Name            string             `json:"name"`
		Description     string             `json:"description"`
		Role            string             `json:"role"`
		Model           string             `json:"model"`
		Prompt          string             `json:"prompt"`
		Temperature     float64            `json:"temperature"`
		Harness         string             `json:"harness,omitempty"`
		AllowedPrograms []string           `json:"allowed_programs"`
		AllowedImages   []string           `json:"allowed_images"`
		AllowedTools    []string           `json:"allowed_tools"`
		Messages        []*schemas.Message `json:"messages"`
		Compaction      *CompactionState   `json:"compaction,omitempty"`
		Sandbox         string             `json:"sandbox"`
		ContextUsage    ContextUsage       `json:"context-usage"`
		Status          string             `json:"status,omitempty"`
		StartedAt       schemas.Datetime   `json:"started-at,omitempty"`
		FinishedAt      schemas.Datetime   `json:"finished-at,omitempty"`
	}{
		Name:            agent.Name,
		Description:     agent.Description,
		Role:            agent.Role,
		Model:           agent.Model,
		Prompt:          agent.Prompt,
		Temperature:     agent.Temperature,
		Harness:         harness_name,
		AllowedPrograms: allowed_programs,
		AllowedImages:   allowed_images,
		AllowedTools:    allowed_tools,
		Messages:        agent.Messages,
		Compaction:      agent.Compaction,
		Sandbox:         agent.Sandbox,
		ContextUsage:    agent.ContextUsage,
		Status:          agent.Status,
		StartedAt:       agent.StartedAt,
		FinishedAt:      agent.FinishedAt,
	})

}

func (agent *Agent) UnmarshalJSON(data []byte) error {

	var raw struct {
		Name            string             `json:"name"`
		Description     string             `json:"description"`
		Role            string             `json:"role"`
		Model           string             `json:"model"`
		Prompt          string             `json:"prompt"`
		Temperature     float64            `json:"temperature"`
		Harness         json.RawMessage    `json:"harness"`
		AllowedPrograms []string           `json:"allowed_programs"`
		AllowedImages   []string           `json:"allowed_images"`
		AllowedTools    []string           `json:"allowed_tools"`
		Messages        []*schemas.Message `json:"messages"`
		Compaction      *CompactionState   `json:"compaction,omitempty"`
		Sandbox         string             `json:"sandbox"`
		ContextUsage    ContextUsage       `json:"context-usage"`
		Status          string             `json:"status,omitempty"`
		StartedAt       schemas.Datetime   `json:"started-at,omitempty"`
		FinishedAt      schemas.Datetime   `json:"finished-at,omitempty"`
	}

	err := json.Unmarshal(data, &raw)

	if err == nil {

		agent.Name = raw.Name
		agent.Description = raw.Description
		agent.Role = raw.Role
		agent.Model = raw.Model
		agent.Prompt = raw.Prompt
		agent.Temperature = raw.Temperature
		agent.Messages = raw.Messages
		agent.Compaction = raw.Compaction
		agent.Sandbox = raw.Sandbox
		agent.ContextUsage = raw.ContextUsage
		agent.Status = raw.Status
		agent.StartedAt = raw.StartedAt
		agent.FinishedAt = raw.FinishedAt
		agent.Harness = nil

		if len(raw.Harness) > 0 && raw.Harness[0] == '{' {

			harness := Harness{}
			err1 := json.Unmarshal(raw.Harness, &harness)

			if err1 == nil {
				agent.Harness = &harness
			} else {
				return err1
			}

		} else if len(raw.Harness) > 0 && raw.Harness[0] == '"' {

			harness_name := ""
			err1 := json.Unmarshal(raw.Harness, &harness_name)

			if err1 == nil {
				agent.Harness = &Harness{Name: harness_name}
			} else {
				return err1
			}

		}

		if agent.Harness == nil {
			agent.Harness = &Harness{}
		}

		if agent.Harness.Name == "" {
			agent.Harness.Name = raw.Role
		}

		if agent.Harness.Description == "" {
			agent.Harness.Description = raw.Description
		}

		if len(agent.Harness.AllowedPrograms) == 0 {
			agent.Harness.AllowedPrograms = raw.AllowedPrograms
		}

		if len(agent.Harness.AllowedImages) == 0 {
			agent.Harness.AllowedImages = raw.AllowedImages
		}

		if len(agent.Harness.AllowedTools) == 0 {
			agent.Harness.AllowedTools = raw.AllowedTools
		}

		return nil

	} else {
		return err
	}

}

// NewAgentFromProfile builds an agent from an agent profile and its resolved
// harness. A nil harness synthesizes the legacy inline harness.
func NewAgentFromProfile(profile *AgentProfile, harness *Harness) *Agent {

	if profile == nil {
		return nil
	} else {

		if harness == nil {
			harness = NewHarnessFromProfile(profile)
		}

		return &Agent{
			Harness:     harness,
			Name:        profile.Name,
			Description: profile.Description,
			Role:        profile.Role,
			Model:       profile.Model,
			Prompt:      profile.Prompt,
			Temperature: profile.Temperature,
		}

	}

}
