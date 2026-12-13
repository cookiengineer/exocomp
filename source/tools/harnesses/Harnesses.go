package harnesses

import agents_roles "exocomp/agents"
import harness_registry "exocomp/harnesses"
import "exocomp/parsers/yaml"
import "exocomp/schemas"
import "exocomp/types"
import utils_capabilities "exocomp/utils/capabilities"
import utils_chat "exocomp/utils/chat"
import utils_fmt "exocomp/utils/fmt"
import utils_fs "exocomp/utils/fs"
import utils_sandbox "exocomp/utils/sandbox"
import "fmt"
import "os"
import "path/filepath"
import "slices"
import "sort"
import "strings"

type Harnesses struct {
	Methods      []string
	Playground   string
	Sandbox      string
	Capabilities *utils_capabilities.Set
}

func NewHarnesses(methods []string, playground string, sandbox string) *Harnesses {
	return NewHarnessesWithCapabilities(methods, playground, sandbox, nil)
}

func NewHarnessesWithCapabilities(methods []string, playground string, sandbox string, capabilities *utils_capabilities.Set) *Harnesses {

	tool := &Harnesses{
		Methods:      methods,
		Playground:   playground,
		Sandbox:      sandbox,
		Capabilities: capabilities,
	}

	_ = harness_registry.LoadPlayground(playground)

	return tool

}

func (tool *Harnesses) Name() string {
	return "harnesses"
}

func (tool *Harnesses) Call(method string, arguments map[string]any) (string, error) {

	if tool.HasMethod(method) == true {

		parsed := utils_chat.Arguments(arguments)

		if method == "Define" {

			name, ok1 := parsed.String("name")
			description, ok2 := parsed.String("description")
			allowed_tools, _ := parsed.Strings("allowed_tools")
			allowed_programs, _ := parsed.Strings("allowed_programs")
			allowed_images, _ := parsed.Strings("allowed_images")
			default_sandbox, _ := parsed.String("default_sandbox")
			timeout_seconds, _ := parsed.Int("timeout_seconds")
			idle_timeout_seconds, _ := parsed.Int("idle_timeout_seconds")
			is_overwrite, _ := parsed.Bool("overwrite")
			required_capabilities := make([]types.Capability, 0)

			if raw, ok := arguments["required_capabilities"]; ok == true {

				capabilities, err := utils_capabilities.Parse(raw)

				if err == nil {
					required_capabilities = capabilities
				} else {
					return "", fmt.Errorf("harnesses.Define: %s", err.Error())
				}

			}

			if ok1 == true && ok2 == true {
				return tool.Define(name, description, allowed_tools, allowed_programs, allowed_images, required_capabilities, default_sandbox, timeout_seconds, idle_timeout_seconds, is_overwrite)
			} else {
				return "", fmt.Errorf("harnesses.Define: Invalid parameters \"name\" and \"description\" are required.")
			}

		} else if method == "List" {
			return tool.List()
		} else if method == "Get" {

			name, ok := parsed.String("name")

			if ok == true {
				return tool.Get(name)
			} else {
				return "", fmt.Errorf("harnesses.Get: Invalid parameter \"name\" is not a string.")
			}

		} else if method == "Remove" {

			name, ok := parsed.String("name")

			if ok == true {
				return tool.Remove(name)
			} else {
				return "", fmt.Errorf("harnesses.Remove: Invalid parameter \"name\" is not a string.")
			}

		} else {
			return "", fmt.Errorf("harnesses.%s: Invalid method.", method)
		}

	} else {
		return "", fmt.Errorf("harnesses.%s: Method not allowed.", method)
	}

}

func (tool *Harnesses) HasMethod(method string) bool {
	return slices.Contains(tool.Methods, method)
}

func (tool *Harnesses) Schemas() []schemas.Tool {

	result := make([]schemas.Tool, 0)

	for _, method := range tool.Methods {

		for _, schema := range HarnessesSchema {

			if schema.Function.Name == fmt.Sprintf("%s.%s", tool.Name(), method) {
				result = append(result, schema)
			}

		}

	}

	return result

}

func (tool *Harnesses) GetContentIdentifiers() []string {
	return harness_registry.Names()
}

func (tool *Harnesses) GetContent(id string) (any, error) {

	harness := harness_registry.Get(id)

	if harness != nil {
		return harness, nil
	} else {
		return nil, fmt.Errorf("harnesses.Get: Harness \"%s\" does not exist.", id)
	}

}

func (tool *Harnesses) Define(name string, description string, allowed_tools []string, allowed_programs []string, allowed_images []string, required_capabilities []types.Capability, default_sandbox string, timeout_seconds int, idle_timeout_seconds int, is_overwrite bool) (string, error) {

	if utils_fmt.FormatHarnessName(name) != name || strings.TrimSpace(name) == "" {
		return "", fmt.Errorf("harnesses.Define: Invalid parameter \"name\" contains invalid characters.")
	} else if tool.Capabilities == nil || tool.Capabilities.Covers(types.Capability{Type: types.CapabilityHarnessesDefine, Scope: name}) == false {
		return "", fmt.Errorf("harnesses.Define: Capability \"%s %s\" is not granted to the lead.", types.CapabilityHarnessesDefine, name)
	} else if harness_registry.IsBuiltinHarness(name) == true {
		return "", fmt.Errorf("harnesses.Define: Built-in harness \"%s\" cannot be redefined.", name)
	} else if slices.Contains(allowed_tools, "agents.Quit") == false {
		return "", fmt.Errorf("harnesses.Define: Worker harnesses must allow \"agents.Quit\".")
	} else {

		source := harness_registry.Source(name)

		if source != "" && source != "runtime" {
			return "", fmt.Errorf("harnesses.Define: Harness \"%s\" is defined by the project and cannot be redefined.", name)
		} else if source == "runtime" && is_overwrite == false {
			return "", fmt.Errorf("harnesses.Define: Harness \"%s\" already exists. Use overwrite=true to replace it.", name)
		}

		normalized_capabilities := make([]types.Capability, 0, len(required_capabilities))

		for _, capability := range required_capabilities {

			normalized, err0 := utils_capabilities.Normalize(capability)

			if err0 == nil {

				if normalized.Type != types.CapabilityHarnessesDefine {
					normalized_capabilities = append(normalized_capabilities, normalized)
				} else {
					return "", fmt.Errorf("harnesses.Define: Required capability \"%s\" is not allowed in a worker harness.", normalized.Type)
				}

			} else {
				return "", fmt.Errorf("harnesses.Define: %s", err0.Error())
			}

		}

		for _, tool_name := range allowed_tools {

			if agents_roles.IsCoordinatorTool(tool_name) == true {
				return "", fmt.Errorf("harnesses.Define: Tool \"%s\" is only allowed for the main session.", tool_name)
			}

		}

		if strings.TrimSpace(default_sandbox) != "" {

			_, err0 := utils_sandbox.SanitizePath(tool.Sandbox, default_sandbox)

			if err0 != nil {
				return "", fmt.Errorf("harnesses.Define: Invalid \"default_sandbox\": %s", err0.Error())
			}

		}

		harness := &types.Harness{
			Name:                 name,
			Description:          strings.TrimSpace(description),
			AllowedTools:         allowed_tools,
			AllowedPrograms:      allowed_programs,
			AllowedImages:        allowed_images,
			RequiredCapabilities: normalized_capabilities,
			DefaultSandbox:       strings.TrimSpace(default_sandbox),
			TimeoutSeconds:       timeout_seconds,
			IdleTimeoutSeconds:   idle_timeout_seconds,
		}

		err1 := harness.Validate()

		if err1 == nil {

			data, err2 := yaml.Marshal(*harness)

			if err2 == nil {

				path, err3 := utils_sandbox.ResolvePath(tool.Playground, filepath.Join(".exocomp", "harnesses", name+".yaml"))

				if err3 == nil {

					err4 := utils_fs.WriteFileAtomic(path, data, 0600)

					if err4 == nil {

						if harness_registry.Set(name, harness) == false {
							return "", fmt.Errorf("harnesses.Define: Cannot register harness \"%s\".", name)
						} else {

							harness_registry.SetSource(name, "runtime")
							return fmt.Sprintf("harnesses.Define: Harness \"%s\" defined with %d tools and %d programs.", name, len(allowed_tools), len(allowed_programs)), nil

						}

					} else {
						return "", fmt.Errorf("harnesses.Define: Cannot write harness definition.")
					}

				} else {
					return "", fmt.Errorf("harnesses.Define: %s", err3.Error())
				}

			} else {
				return "", fmt.Errorf("harnesses.Define: Cannot encode harness definition.")
			}

		} else {
			return "", fmt.Errorf("harnesses.Define: %s", err1.Error())
		}

	}

}

func (tool *Harnesses) List() (string, error) {

	names := harness_registry.Names()

	if len(names) > 0 {

		lines := make([]string, 0, len(names))

		for _, name := range names {

			harness := harness_registry.Get(name)

			if harness != nil {
				lines = append(lines, fmt.Sprintf("- Name: \"%s\", Source: %s, Tools: %d, Programs: %d, Description: %s", harness.Name, harness_registry.Source(name), len(harness.AllowedTools), len(harness.AllowedPrograms), harness.Description))
			}

		}

		sort.Strings(lines)

		result := make([]string, 0)
		result = append(result, fmt.Sprintf("harnesses.List: %d harnesses are available.", len(lines)))
		result = append(result, lines...)

		return strings.Join(result, "\n"), nil

	} else {
		return "", fmt.Errorf("harnesses.List: No harnesses are available.")
	}

}

func (tool *Harnesses) Get(name string) (string, error) {

	harness := harness_registry.Get(name)

	if harness != nil {

		data, err := yaml.Marshal(*harness)

		if err == nil {
			return fmt.Sprintf("harnesses.Get: Harness \"%s\"\n%s", harness.Name, strings.TrimSpace(string(data))), nil
		} else {
			return "", fmt.Errorf("harnesses.Get: Cannot encode harness \"%s\".", name)
		}

	} else {
		return "", fmt.Errorf("harnesses.Get: Harness \"%s\" does not exist.", name)
	}

}

func (tool *Harnesses) Remove(name string) (string, error) {

	if tool.Capabilities == nil || tool.Capabilities.Covers(types.Capability{Type: types.CapabilityHarnessesDefine, Scope: name}) == false {
		return "", fmt.Errorf("harnesses.Remove: Capability \"%s %s\" is not granted to the lead.", types.CapabilityHarnessesDefine, name)
	} else if harness_registry.IsBuiltinHarness(name) == true {
		return "", fmt.Errorf("harnesses.Remove: Built-in harness \"%s\" cannot be removed.", name)
	} else if harness_registry.Source(name) != "runtime" {
		return "", fmt.Errorf("harnesses.Remove: Harness \"%s\" is not a runtime-defined harness.", name)
	} else if harnessIsInUse(name) == true {
		return "", fmt.Errorf("harnesses.Remove: Harness \"%s\" is still used by an agent role.", name)
	} else {

		path, err0 := utils_sandbox.ResolvePath(tool.Playground, filepath.Join(".exocomp", "harnesses", name+".yaml"))

		if err0 == nil {

			err1 := os.Remove(path)

			if err1 == nil || os.IsNotExist(err1) == true {

				if harness_registry.Delete(name) == true {
					return fmt.Sprintf("harnesses.Remove: Harness \"%s\" removed.", name), nil
				} else {
					return "", fmt.Errorf("harnesses.Remove: Cannot remove harness \"%s\".", name)
				}

			} else {
				return "", fmt.Errorf("harnesses.Remove: Cannot remove harness \"%s\".", name)
			}

		} else {
			return "", fmt.Errorf("harnesses.Remove: %s", err0.Error())
		}

	}

}
