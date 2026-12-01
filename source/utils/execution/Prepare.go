package execution

import "context"
import utils_sandbox "exocomp/utils/sandbox"
import utils_shell "exocomp/utils/shell"
import "fmt"
import "os/exec"
import "slices"
import "strings"

func Prepare(ctx context.Context, request Request) (*exec.Cmd, []string, error) {

	if request.ProgramPath != "" {

		if request.DefinedPrograms[request.Program] != request.ProgramPath {
			return nil, nil, fmt.Errorf("execution.Prepare: Invalid program \"%s\": Attempt to execute unallowed program", request.Program)
		}

	} else if slices.Contains(request.AllowedPrograms, request.Program) == false {
		return nil, nil, fmt.Errorf("execution.Prepare: Invalid program \"%s\": Attempt to execute unallowed program", request.Program)
	} else if strings.ContainsAny(request.Program, "/\\") == true {
		return nil, nil, fmt.Errorf("execution.Prepare: Invalid program \"%s\": Attempt to execute unallowed program", request.Program)
	}

	sanitized := make([]string, 0, len(request.Arguments))

	for _, argument := range request.Arguments {

		value, err0 := utils_shell.SanitizeProgramArgument(request.Sandbox, request.Capabilities, argument)

		if err0 == nil {
			sanitized = append(sanitized, value)
		} else {
			return nil, nil, fmt.Errorf("execution.Prepare: %s", err0.Error())
		}

	}

	read_paths, write_paths := request.Capabilities.SandboxPaths()

	program := request.Program

	if request.ProgramPath != "" {
		program = request.ProgramPath
	}

	cmd, err1 := utils_sandbox.CommandContextWithPermissions(
		ctx,
		request.Sandbox,
		program,
		sanitized,
		utils_sandbox.Permissions{
			ReadPaths:  read_paths,
			WritePaths: write_paths,
			Network:    request.Capabilities.AllowsNetworkEgress(),
		},
	)

	if err1 == nil {
		return cmd, sanitized, nil
	} else {
		return nil, nil, fmt.Errorf("execution.Prepare: %s", err1.Error())
	}

}
