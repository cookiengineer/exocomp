package types

import "exocomp/parsers/yaml"
import utils_fmt "exocomp/utils/fmt"
import "encoding/json"
import "fmt"
import "strings"

type Harness struct {
	Name                 string       `json:"name" yaml:"name"`
	Description          string       `json:"description" yaml:"description"`
	AllowedTools         []string     `json:"allowed_tools" yaml:"allowed-tools"`
	AllowedPrograms      []string     `json:"allowed_programs" yaml:"allowed-programs"`
	AllowedImages        []string     `json:"allowed_images" yaml:"allowed-images"`
	RequiredCapabilities []Capability `json:"required_capabilities" yaml:"required-capabilities"`
	DefaultSandbox       string       `json:"default_sandbox" yaml:"default-sandbox"`
	TimeoutSeconds       int          `json:"timeout_seconds" yaml:"timeout-seconds"`
	IdleTimeoutSeconds   int          `json:"idle_timeout_seconds" yaml:"idle-timeout-seconds"`
}

// NewHarnessFromProfile builds the legacy inline harness for an agent profile.
// Profiles with a harness name are resolved through the blueprint store.
func NewHarnessFromProfile(profile *AgentProfile) *Harness {

	if profile == nil {
		return nil
	} else {

		return &Harness{
			Name:            profile.Role,
			Description:     profile.Description,
			AllowedTools:    append([]string(nil), profile.AllowedTools...),
			AllowedPrograms: append([]string(nil), profile.AllowedPrograms...),
			AllowedImages:   append([]string(nil), profile.AllowedImages...),
		}

	}

}

func (harness *Harness) Clone() *Harness {

	if harness == nil {
		return nil
	} else {

		clone := *harness
		clone.AllowedTools = append([]string(nil), harness.AllowedTools...)
		clone.AllowedPrograms = append([]string(nil), harness.AllowedPrograms...)
		clone.AllowedImages = append([]string(nil), harness.AllowedImages...)
		clone.RequiredCapabilities = append([]Capability(nil), harness.RequiredCapabilities...)

		return &clone

	}

}

func (harness *Harness) IsValid() bool {
	return harness.Validate() == nil
}

func ParseHarness(data []byte) (*Harness, error) {

	if len(data) > 2 && data[0] == '{' && data[len(data)-1] == '}' {

		harness := Harness{}
		err := json.Unmarshal(data, &harness)

		if err == nil {
			return &harness, nil
		} else {
			return nil, err
		}

	} else {

		harness := Harness{}
		err := yaml.Unmarshal(data, &harness)

		if err == nil {
			return &harness, nil
		} else {
			return nil, err
		}

	}

}

// Validate checks every static property of a harness manifest.
func (harness *Harness) Validate() error {

	if harness == nil {
		return fmt.Errorf("types.Harness.Validate: Harness is nil.")
	} else if strings.TrimSpace(harness.Name) == "" {
		return fmt.Errorf("types.Harness.Validate: Harness name must not be empty.")
	} else if utils_fmt.FormatIdentifier(harness.Name) != harness.Name {
		return fmt.Errorf("types.Harness.Validate: Harness name %q contains invalid characters.", harness.Name)
	} else if strings.TrimSpace(harness.Description) == "" {
		return fmt.Errorf("types.Harness.Validate: Harness description must not be empty.")
	} else if utils_fmt.FormatASCII(harness.Description) != harness.Description {
		return fmt.Errorf("types.Harness.Validate: Harness description contains invalid characters.")
	} else if validateAgentTools(harness.AllowedTools) == false {
		return fmt.Errorf("types.Harness.Validate: Allowed tools must not contain empty, untrimmed, duplicate or invalid \"namespace.Method\" entries.")
	} else if validateAgentList(harness.AllowedPrograms) == false {
		return fmt.Errorf("types.Harness.Validate: Allowed programs must not contain empty, untrimmed, whitespace or duplicate entries.")
	} else if validateAgentList(harness.AllowedImages) == false {
		return fmt.Errorf("types.Harness.Validate: Allowed images must not contain empty, untrimmed, whitespace or duplicate entries.")
	} else if validateHarnessCapabilities(harness.RequiredCapabilities) == false {
		return fmt.Errorf("types.Harness.Validate: Required capabilities must not contain empty, untrimmed, duplicate or invalid entries.")
	} else if validateHarnessSandbox(harness.DefaultSandbox) == false {
		return fmt.Errorf("types.Harness.Validate: Default sandbox %q must be a relative path inside the parent sandbox.", harness.DefaultSandbox)
	} else if harness.TimeoutSeconds < 0 {
		return fmt.Errorf("types.Harness.Validate: Timeout seconds must not be negative.")
	} else if harness.IdleTimeoutSeconds < 0 {
		return fmt.Errorf("types.Harness.Validate: Idle timeout seconds must not be negative.")
	} else {
		return nil
	}

}
