package processes

import "exocomp/schemas"
import utils_capabilities "exocomp/utils/capabilities"
import utils_chat "exocomp/utils/chat"
import utils_execution "exocomp/utils/execution"
import utils_sandbox "exocomp/utils/sandbox"
import "context"
import "encoding/json"
import "fmt"
import "os"
import "path/filepath"
import "slices"
import "sort"
import "strings"
import "sync"

const (
	processesDefaultLimit = 50
	processesMaxLimit     = 200
	processesDefaultTTL   = 3600
	processesMaxTTL       = 86400
)

type Processes struct {
	Methods         []string
	Playground      string
	Sandbox         string
	AllowedPrograms []string
	AgentName       string
	Capabilities    *utils_capabilities.Set
	mutex           *sync.RWMutex
	contents        map[string]Process
}

func NewProcesses(methods []string, playground string, sandbox string, allowed_programs []string, agent_name string, capabilities *utils_capabilities.Set) *Processes {

	tool := &Processes{
		Methods:         methods,
		Playground:      playground,
		Sandbox:         sandbox,
		AllowedPrograms: allowed_programs,
		AgentName:       agent_name,
		Capabilities:    capabilities,
		mutex:           &sync.RWMutex{},
		contents:        make(map[string]Process),
	}

	readProcesses(tool)

	return tool

}

func (tool *Processes) Name() string {
	return "processes"
}

func (tool *Processes) Call(method string, arguments map[string]any) (string, error) {

	if tool.HasMethod(method) == true {

		parsed := utils_chat.Arguments(arguments)

		if method == "Start" {

			return tool.Start(parsed)

		} else if method == "List" {

			return tool.List()

		} else if method == "Stat" {

			id, ok := parsed.String("id")

			if ok == true {
				return tool.Stat(id)
			} else {
				return "", fmt.Errorf("processes.%s: Invalid parameter \"id\" is not a string.", method)
			}

		} else if method == "Logs" {

			id, ok := parsed.String("id")

			if ok == true {
				return tool.Logs(id, parsed)
			} else {
				return "", fmt.Errorf("processes.%s: Invalid parameter \"id\" is not a string.", method)
			}

		} else if method == "Stop" {

			id, ok := parsed.String("id")

			if ok == true {
				return tool.Stop(id, parsed)
			} else {
				return "", fmt.Errorf("processes.%s: Invalid parameter \"id\" is not a string.", method)
			}

		} else if method == "Remove" {

			id, ok := parsed.String("id")

			if ok == true {
				return tool.Remove(id)
			} else {
				return "", fmt.Errorf("processes.%s: Invalid parameter \"id\" is not a string.", method)
			}

		} else {
			return "", fmt.Errorf("processes.%s: Invalid method.", method)
		}

	} else {
		return "", fmt.Errorf("processes.%s: Method not allowed.", method)
	}

}

func (tool *Processes) GetContent(id string) (any, error) {

	tool.mutex.Lock()
	defer tool.mutex.Unlock()

	if err := readProcesses(tool); err == nil {

		process, ok := tool.contents[id]

		if ok == true {
			return process, nil
		} else {
			return nil, fmt.Errorf("processes.Get: No process found with the ID \"%s\".", id)
		}

	} else {
		return nil, fmt.Errorf("processes.Get: Cannot read processes.")
	}

}

func (tool *Processes) GetContentIdentifiers() []string {

	tool.mutex.Lock()
	defer tool.mutex.Unlock()

	readProcesses(tool)

	result := make([]string, 0, len(tool.contents))

	for id := range tool.contents {
		result = append(result, id)
	}

	sort.Strings(result)

	return result

}

func (tool *Processes) HasMethod(method string) bool {
	return slices.Contains(tool.Methods, method) == true
}

func (tool *Processes) Schemas() []schemas.Tool {

	result := make([]schemas.Tool, 0)

	for _, method := range tool.Methods {

		for _, schema := range ProcessesSchema {

			if schema.Function.Name == fmt.Sprintf("%s.%s", tool.Name(), method) {
				result = append(result, schema)
			}

		}

	}

	return result

}

func (tool *Processes) Start(arguments utils_chat.Arguments) (string, error) {

	program, ok := arguments.String("program")

	if ok == true && strings.TrimSpace(program) != "" {

		arguments_list, _ := arguments.Strings("arguments")

		ttl_seconds := processesDefaultTTL

		if value, ok := arguments.Int("ttl_seconds"); ok == true {
			ttl_seconds = value
		}

		if ttl_seconds < 1 {
			ttl_seconds = processesDefaultTTL
		} else if ttl_seconds > processesMaxTTL {
			ttl_seconds = processesMaxTTL
		}

		return tool.startHostProcess(program, arguments_list, ttl_seconds)

	} else {
		return "", fmt.Errorf("processes.Start: Invalid parameter \"program\" is not a non-empty string.")
	}

}

func (tool *Processes) List() (string, error) {

	tool.mutex.Lock()
	defer tool.mutex.Unlock()

	if err := readProcesses(tool); err == nil {

		refreshProcesses(tool)

		ids := make([]string, 0, len(tool.contents))

		for id := range tool.contents {
			ids = append(ids, id)
		}

		sort.Strings(ids)

		if len(ids) > processesMaxLimit {
			ids = ids[0:processesMaxLimit]
		}

		lines := make([]string, 0, len(ids))

		for _, id := range ids {
			lines = append(lines, formatProcessSummary(tool.contents[id]))
		}

		result := make([]string, 0)
		result = append(result, fmt.Sprintf("processes.List: %d processes.", len(lines)))
		result = append(result, lines...)

		return strings.Join(result, "\n"), nil

	} else {
		return "", fmt.Errorf("processes.List: Cannot read processes.")
	}

}

func (tool *Processes) Stat(id string) (string, error) {

	if isProcessID(id) == true {

		tool.mutex.Lock()
		defer tool.mutex.Unlock()

		if err := readProcesses(tool); err == nil {

			process, ok := tool.contents[id]

			if ok == true {

				refreshProcess(tool, id, &process)

				buffer, err1 := json.MarshalIndent(process, "", "\t")

				if err1 == nil {
					return strings.Join([]string{
						fmt.Sprintf("processes.Stat: %s", id),
						string(buffer),
					}, "\n"), nil
				} else {
					return "", fmt.Errorf("processes.Stat: Cannot serialize process \"%s\".", id)
				}

			} else {
				return "", fmt.Errorf("processes.Stat: Process \"%s\" does not exist.", id)
			}

		} else {
			return "", fmt.Errorf("processes.Stat: Cannot read processes.")
		}

	} else {
		return "", fmt.Errorf("processes.Stat: Invalid process ID \"%s\".", id)
	}

}

func (tool *Processes) Logs(id string, arguments utils_chat.Arguments) (string, error) {

	if isProcessID(id) == true {

		tool.mutex.Lock()
		defer tool.mutex.Unlock()

		if err := readProcesses(tool); err == nil {

			process, ok := tool.contents[id]

			if ok == true {

				offset := 0

				if value, ok := arguments.Int("offset"); ok == true && value >= 0 {
					offset = value
				}

				limit := 16 * 1024

				if value, ok := arguments.Int("limit"); ok == true && value > 0 {
					limit = value
				}

				if limit > 1024*1024 {
					limit = 1024 * 1024
				}

				output, err1 := readProcessLog(tool, process, offset, limit)

				if err1 == nil {
					return strings.Join([]string{
						fmt.Sprintf("processes.Logs: %s", id),
						output,
					}, "\n"), nil
				} else {
					return "", fmt.Errorf("processes.Logs: %s", err1.Error())
				}

			} else {
				return "", fmt.Errorf("processes.Logs: Process \"%s\" does not exist.", id)
			}

		} else {
			return "", fmt.Errorf("processes.Logs: Cannot read processes.")
		}

	} else {
		return "", fmt.Errorf("processes.Logs: Invalid process ID \"%s\".", id)
	}

}

func (tool *Processes) Stop(id string, arguments utils_chat.Arguments) (string, error) {

	if isProcessID(id) == true {

		is_force, _ := arguments.Bool("force")

		tool.mutex.Lock()
		defer tool.mutex.Unlock()

		if err := readProcesses(tool); err == nil {

			process, ok := tool.contents[id]

			if ok == true {

				if process.Status == "running" {

					err1 := stopProcess(tool, &process, is_force)

					if err1 == nil {

						process.Status = "stopped"
						process.FinishedAt = schemas.NewDatetime()
						process.UpdatedAt = schemas.NewDatetime()
						writeProcess(tool, process)

					} else {
						return "", fmt.Errorf("processes.Stop: %s", err1.Error())
					}

				}

				return fmt.Sprintf("processes.Stop: Process \"%s\" stopped.", id), nil

			} else {
				return "", fmt.Errorf("processes.Stop: Process \"%s\" does not exist.", id)
			}

		} else {
			return "", fmt.Errorf("processes.Stop: Cannot read processes.")
		}

	} else {
		return "", fmt.Errorf("processes.Stop: Invalid process ID \"%s\".", id)
	}

}

func (tool *Processes) Remove(id string) (string, error) {

	if isProcessID(id) == true {

		tool.mutex.Lock()
		defer tool.mutex.Unlock()

		if err := readProcesses(tool); err == nil {

			process, ok := tool.contents[id]

			if ok == true {

				if process.Status == "running" {
					stopProcess(tool, &process, true)
				}

				directory, err1 := processDirectory(tool, id)

				if err1 == nil {
					os.RemoveAll(directory)
				}

				delete(tool.contents, id)

				return fmt.Sprintf("processes.Remove: Process \"%s\" removed.", id), nil

			} else {
				return "", fmt.Errorf("processes.Remove: Process \"%s\" does not exist.", id)
			}

		} else {
			return "", fmt.Errorf("processes.Remove: Cannot read processes.")
		}

	} else {
		return "", fmt.Errorf("processes.Remove: Invalid process ID \"%s\".", id)
	}

}

func (tool *Processes) startHostProcess(program string, arguments []string, ttl_seconds int) (string, error) {

	process_id := generateProcessID()
	directory, err0 := processDirectory(tool, process_id)

	if err0 == nil {

		err1 := os.MkdirAll(directory, 0755)

		if err1 == nil {

			output_path := filepath.Join(directory, "output.log")
			log_file, err2 := os.OpenFile(output_path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0600)

			if err2 == nil {

				cmd, sanitized, err3 := utils_execution.Prepare(context.Background(), utils_execution.Request{
					Sandbox:         tool.Sandbox,
					Program:         program,
					Arguments:       arguments,
					AllowedPrograms: tool.AllowedPrograms,
					Capabilities:    tool.Capabilities,
				})

				if err3 == nil {

					utils_sandbox.DetachProcess(cmd)

					cmd.Stdin = strings.NewReader("")
					cmd.Stdout = log_file
					cmd.Stderr = log_file

					err4 := cmd.Start()

					if err4 == nil {

						now := schemas.NewDatetime()

						process := Process{
							ID:         process_id,
							Owner:      tool.AgentName,
							Program:    program,
							Arguments:  sanitized,
							Workdir:    tool.Sandbox,
							PID:        cmd.Process.Pid,
							Status:     "running",
							TTLSeconds: ttl_seconds,
							OutputPath: filepath.Join(".exocomp", "processes", process_id, "output.log"),
							StartedAt:  now,
							UpdatedAt:  now,
						}

						tool.contents[process.ID] = process
						writeProcess(tool, process)

						go waitHostProcess(tool, process_id, cmd, log_file)

						return fmt.Sprintf("processes.Start: Process \"%s\" started with PID %d.", process_id, process.PID), nil

					} else {

						log_file.Close()
						return "", fmt.Errorf("processes.Start: %s", err4.Error())

					}

				} else {

					log_file.Close()
					return "", fmt.Errorf("processes.Start: %s", err3.Error())

				}

			} else {
				return "", fmt.Errorf("processes.Start: Cannot create output log.")
			}

		} else {
			return "", fmt.Errorf("processes.Start: Cannot create process directory.")
		}

	} else {
		return "", fmt.Errorf("processes.Start: %s", err0.Error())
	}

}
