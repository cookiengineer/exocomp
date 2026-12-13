package programs

import "exocomp/blueprints"
import "exocomp/schemas"
import utils_bytes "exocomp/utils/bytes"
import utils_capabilities "exocomp/utils/capabilities"
import utils_chat "exocomp/utils/chat"
import utils_execution "exocomp/utils/execution"
import utils_programbuild "exocomp/utils/programbuild"
import utils_programstore "exocomp/utils/programstore"
import utils_sandbox "exocomp/utils/sandbox"
import "context"
import "fmt"
import "os/exec"
import "path/filepath"
import "slices"
import "strings"
import "time"

type Programs struct {
	Methods         []string
	Playground      string
	Sandbox         string
	AllowedPrograms []string
	Capabilities    *utils_capabilities.Set
	Blueprints      *blueprints.Store
}

func NewPrograms(methods []string, playground string, sandbox string, allowed_programs []string) *Programs {

	return NewProgramsWithCapabilities(methods, playground, sandbox, allowed_programs, nil)

}

func NewProgramsWithCapabilities(
	methods []string,
	playground string,
	sandbox string,
	allowed_programs []string,
	capabilities *utils_capabilities.Set,
) *Programs {

	store, _ := blueprints.NewStore(playground)

	return NewProgramsWithBlueprints(store, methods, playground, sandbox, allowed_programs, capabilities)

}

func NewProgramsWithBlueprints(
	store *blueprints.Store,
	methods []string,
	playground string,
	sandbox string,
	allowed_programs []string,
	capabilities *utils_capabilities.Set,
) *Programs {

	return &Programs{
		Methods:         methods,
		Playground:      playground,
		Sandbox:         sandbox,
		AllowedPrograms: allowed_programs,
		Capabilities:    capabilities,
		Blueprints:      store,
	}

}

func (tool *Programs) Name() string {
	return "programs"
}

func (tool *Programs) Call(method string, arguments map[string]any) (string, error) {

	if tool.HasMethod(method) == true {

		if method == "List" {

			return tool.List()

		} else if method == "Define" {

			return tool.Define(utils_chat.Arguments(arguments))

		} else if method == "Execute" {

			program, ok1 := arguments["program"].(string)

			if ok1 == true {

				args := make([]string, 0)

				raw, ok2 := arguments["arguments"]

				if ok2 == true {

					raw_args, ok3 := raw.([]any)

					if ok3 == true {

						args = make([]string, len(raw_args))

						for a, value := range raw_args {

							tmp, ok := value.(string)

							if ok == true {
								args[a] = tmp
							}

						}

					} else {
						return "", fmt.Errorf("programs.%s: %s", method, "Invalid parameter \"arguments\" is not an array of strings.")
					}

				}

				return tool.Execute(program, args)

			} else {
				return "", fmt.Errorf("programs.%s: %s", method, "Invalid parameter \"program\" is not a string.")
			}

		} else if method == "Stat" {

			program, ok1 := arguments["program"].(string)

			if ok1 == true {
				return tool.Stat(program)
			} else {
				return "", fmt.Errorf("programs.%s: %s", method, "Invalid parameter \"program\" is not a string.")
			}

		} else {
			return "", fmt.Errorf("programs.%s: Invalid method.", method)
		}

	} else {
		return "", fmt.Errorf("programs.%s: Method not allowed.", method)
	}

}

func (tool *Programs) GetContent(id string) (any, error) {
	return nil, nil
}

func (tool *Programs) GetContentIdentifiers() []string {
	return []string{}
}

func (tool *Programs) HasMethod(method string) bool {
	return slices.Contains(tool.Methods, method) == true
}

func (tool *Programs) Schemas() []schemas.Tool {

	result := make([]schemas.Tool, 0)

	for _, method := range tool.Methods {

		for _, schema := range ProgramsSchema {

			if schema.Function.Name == fmt.Sprintf("%s.%s", tool.Name(), method) {
				result = append(result, schema)
			}

		}

	}

	return result

}

func (tool *Programs) Execute(program string, arguments []string) (string, error) {

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	buffer := utils_bytes.NewContextBuffer(16*1024*1024, cancel)

	defer cancel()

	go func() {

		ticker := time.NewTicker(10 * time.Second)

	BackgroundLoop:
		for {

			select {

			case <-ctx.Done():

				break BackgroundLoop

			case <-ticker.C:

				last_write := buffer.LastWrite()

				if time.Since(last_write) > 1*time.Minute {

					cancel()
					break BackgroundLoop

				}

			}

		}

		ticker.Stop()

	}()

	program_path := ""
	defined_programs := make(map[string]string)

	if slices.Contains(tool.AllowedPrograms, program) == false {

		defined, err_defined := utils_programstore.Read(tool.Playground)

		if err_defined == nil {

			if entry := utils_programstore.Find(defined, program); entry == nil {
				return "", fmt.Errorf("programs.Execute: Invalid program \"%s\": Attempt to execute unallowed program", program)
			} else if err_verify := utils_programstore.Verify(*entry); err_verify != nil {
				return "", fmt.Errorf("programs.Execute: %s", err_verify.Error())
			} else {

				program_path = entry.BinaryPath
				defined_programs = utils_programstore.Map(defined)

			}
		} else {
			return "", fmt.Errorf("programs.Execute: %s", err_defined.Error())
		}

	}

	cmd, program_arguments, err0 := utils_execution.Prepare(ctx, utils_execution.Request{
		Sandbox:         tool.Sandbox,
		Program:         program,
		ProgramPath:     program_path,
		DefinedPrograms: defined_programs,
		Arguments:       arguments,
		AllowedPrograms: tool.AllowedPrograms,
		Capabilities:    tool.Capabilities,
	})

	if err0 == nil {

		cmd.Stdin = strings.NewReader("")
		cmd.Stdout = buffer
		cmd.Stderr = buffer

		result := ""
		err1 := cmd.Run()

		if len(program_arguments) > 0 {
			result = strings.Join([]string{
				fmt.Sprintf("programs.Execute: %s %s", program, strings.Join(program_arguments, " ")),
				buffer.String(),
			}, "\n")
		} else {
			result = strings.Join([]string{
				fmt.Sprintf("programs.Execute: %s", program),
				buffer.String(),
			}, "\n")
		}

		if ctx.Err() == context.Canceled && buffer.IsTruncated() == true {
			return result, fmt.Errorf("programs.Execute: Program output exceeded 16MB limit")
		} else if ctx.Err() == context.DeadlineExceeded {
			return result, fmt.Errorf("programs.Execute: Program timeout exceeded 10mins limit")
		} else if err1 == nil {
			return result, nil
		} else {
			return utils_sandbox.SanitizeExecutionError("programs", "Execute", "program", program, result, err1)
		}

	} else {
		return "", fmt.Errorf("programs.Execute: %s", err0.Error())
	}

}

func (tool *Programs) List() (string, error) {

	names := make([]string, 0)

	for _, name := range tool.AllowedPrograms {
		names = append(names, name)
	}

	slices.Sort(names)

	defined, err0 := utils_programstore.Read(tool.Playground)

	if err0 == nil {

		defined_names := make([]string, 0, len(defined))

		for _, program := range defined {

			if slices.Contains(names, program.Name) == false {
				defined_names = append(defined_names, program.Name)
			}

		}

		slices.Sort(defined_names)

		result := make([]string, 0)
		result = append(result, fmt.Sprintf("programs.List:"))

		for _, name := range names {
			result = append(result, fmt.Sprintf("Name: %s (bundled)", name))
		}

		for _, name := range defined_names {
			result = append(result, fmt.Sprintf("Name: %s (defined)", name))
		}

		return strings.Join(result, "\n"), nil

	} else {
		return "", fmt.Errorf("programs.List: %s", err0.Error())
	}

}

func (tool *Programs) Stat(program string) (string, error) {

	found := false

	for _, name := range tool.AllowedPrograms {

		if name == program {

			found = true
			break

		}

	}

	if found == true {

		path, err1 := exec.LookPath(program)

		if err1 == nil {

			real_path, err2 := filepath.EvalSymlinks(path)

			if err2 == nil {
				return real_path, nil
			} else {
				return "", fmt.Errorf("programs.Stat: Invalid program \"%s\": Program doesn't exist.", program)
			}

		} else {
			return "", fmt.Errorf("programs.Stat: Invalid program \"%s\": Program doesn't exist.", program)
		}

	} else {

		defined, err1 := utils_programstore.Read(tool.Playground)

		if err1 == nil {

			if entry := utils_programstore.Find(defined, program); entry == nil {
				return "", fmt.Errorf("programs.Stat: Invalid program \"%s\": Attempt to lookup unallowed program", program)
			} else if err2 := utils_programstore.Verify(*entry); err2 != nil {
				return "", fmt.Errorf("programs.Stat: %s", err2.Error())
			} else {

				return strings.Join([]string{
					fmt.Sprintf("programs.Stat: \"%s\" (defined)", entry.Name),
					fmt.Sprintf("Source: %s", entry.Source),
					fmt.Sprintf("SHA256: %s", entry.SourceSHA256),
				}, "\n"), nil

			}
		} else {
			return "", fmt.Errorf("programs.Stat: %s", err1.Error())
		}

	}

}

func (tool *Programs) Define(arguments utils_chat.Arguments) (string, error) {

	name, source, overwrite, err0 := parseDefineArguments(tool, arguments)

	if err0 == nil {

		if source_rel, source_abs, err1 := resolveDefineSource(tool, source); err1 == nil {

			if source_rel, has_external, err2 := validateDefineTarget(tool, source_rel, source_abs); err2 == nil {

				if source_hash, err3 := utils_programstore.FileSHA256(source_abs); err3 == nil {

					if err4 := utils_programstore.CheckOverwrite(tool.Playground, name, overwrite); err4 == nil {

						if binary, err5 := utils_programbuild.Build(tool.Sandbox, tool.Capabilities, source_abs, has_external); err5 == nil {

							if entry, err6 := utils_programstore.Install(tool.Playground, name, source_rel, source_hash, binary, overwrite); err6 == nil {

								return fmt.Sprintf("programs.Define: Registered program \"%s\" from \"%s\" (sha256 %s). Execute it with programs.Execute.", name, entry.Source, source_hash[0:16]), nil
							} else {
								return "", fmt.Errorf("programs.Define: %s", err6.Error())
							}
						} else {
							return "", fmt.Errorf("programs.Define: %s", err5.Error())
						}
					} else {
						return "", err4
					}
				} else {
					return "", fmt.Errorf("programs.Define: Cannot hash the program source.")
				}
			} else {
				return "", err2
			}
		} else {
			return "", err1
		}
	} else {
		return "", err0
	}

}
