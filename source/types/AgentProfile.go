package types

import "exocomp/parsers/yaml"
import "encoding/json"

type AgentProfile struct {
	Name            string   `json:"name" yaml:"name"`
	Description     string   `json:"description" yaml:"description"`
	Role            string   `json:"role" yaml:"role"`
	Harness         string   `json:"harness" yaml:"harness"`
	Model           string   `json:"model" yaml:"model"`
	Prompt          string   `json:"prompt" yaml:"prompt"`
	Temperature     float64  `json:"temperature" yaml:"temperature"`
	AllowedPrograms []string `json:"allowed_programs" yaml:"allowed-programs"`
	AllowedImages   []string `json:"allowed_images" yaml:"allowed-images"`
	AllowedTools    []string `json:"allowed_tools" yaml:"allowed-tools"`
}

func ParseAgentProfile(data []byte) (*AgentProfile, error) {

	if len(data) > 2 && data[0] == '{' && data[len(data)-1] == '}' {

		profile := AgentProfile{}
		err := json.Unmarshal(data, &profile)

		if err == nil {
			return &profile, nil
		} else {
			return nil, err
		}

	} else {

		profile := AgentProfile{}
		err := yaml.Unmarshal(data, &profile)

		if err == nil {
			return &profile, nil
		} else {
			return nil, err
		}

	}

}
