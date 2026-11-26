package jobs

import "exocomp/schemas"
import utils_capabilities "exocomp/utils/capabilities"
import utils_chat "exocomp/utils/chat"
import utils_podman "exocomp/utils/podman"
import utils_sandbox "exocomp/utils/sandbox"
import utils_shell "exocomp/utils/shell"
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
	jobsDefaultLimit = 50
	jobsMaxLimit     = 200
	jobsDefaultTTL   = 3600
	jobsMaxTTL       = 86400
)

type Jobs struct {
	Methods         []string
	Playground      string
	Sandbox         string
	AllowedPrograms []string
	AgentName       string
	Capabilities    *utils_capabilities.Set
	mutex           *sync.RWMutex
	contents        map[string]Job
}

func NewJobs(methods []string, playground string, sandbox string, allowed_programs []string, agent_name string, capabilities *utils_capabilities.Set) *Jobs {

	tool := &Jobs{
		Methods:         methods,
		Playground:      playground,
		Sandbox:         sandbox,
		AllowedPrograms: allowed_programs,
		AgentName:       agent_name,
		Capabilities:    capabilities,
		mutex:           &sync.RWMutex{},
		contents:        make(map[string]Job),
	}

	readJobs(tool)

	return tool

}

func (tool *Jobs) Name() string {
	return "jobs"
}

func (tool *Jobs) Call(method string, arguments map[string]any) (string, error) {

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
				return "", fmt.Errorf("jobs.%s: Invalid parameter \"id\" is not a string.", method)
			}

		} else if method == "Logs" {

			id, ok := parsed.String("id")

			if ok == true {
				return tool.Logs(id, parsed)
			} else {
				return "", fmt.Errorf("jobs.%s: Invalid parameter \"id\" is not a string.", method)
			}

		} else if method == "Stop" {

			id, ok := parsed.String("id")

			if ok == true {
				return tool.Stop(id, parsed)
			} else {
				return "", fmt.Errorf("jobs.%s: Invalid parameter \"id\" is not a string.", method)
			}

		} else if method == "Remove" {

			id, ok := parsed.String("id")

			if ok == true {
				return tool.Remove(id)
			} else {
				return "", fmt.Errorf("jobs.%s: Invalid parameter \"id\" is not a string.", method)
			}

		} else {
			return "", fmt.Errorf("jobs.%s: Invalid method.", method)
		}

	} else {
		return "", fmt.Errorf("jobs.%s: Method not allowed.", method)
	}

}

func (tool *Jobs) GetContent(id string) (any, error) {

	tool.mutex.Lock()
	defer tool.mutex.Unlock()

	if err := readJobs(tool); err == nil {

		job, ok := tool.contents[id]

		if ok == true {
			return job, nil
		} else {
			return nil, fmt.Errorf("jobs.Get: No job found with the ID \"%s\".", id)
		}

	} else {
		return nil, fmt.Errorf("jobs.Get: Cannot read jobs.")
	}

}

func (tool *Jobs) GetContentIdentifiers() []string {

	tool.mutex.Lock()
	defer tool.mutex.Unlock()

	readJobs(tool)

	result := make([]string, 0, len(tool.contents))

	for id := range tool.contents {
		result = append(result, id)
	}

	sort.Strings(result)

	return result

}

func (tool *Jobs) HasMethod(method string) bool {
	return slices.Contains(tool.Methods, method) == true
}

func (tool *Jobs) Schemas() []schemas.Tool {

	result := make([]schemas.Tool, 0)

	for _, method := range tool.Methods {

		for _, schema := range JobsSchema {

			if schema.Function.Name == fmt.Sprintf("%s.%s", tool.Name(), method) {
				result = append(result, schema)
			}

		}

	}

	return result

}

func (tool *Jobs) Start(arguments utils_chat.Arguments) (string, error) {

	program, ok := arguments.String("program")

	if ok == true && strings.TrimSpace(program) != "" {

		arguments_list, _ := arguments.Strings("arguments")
		container, _ := arguments.String("container")

		ttl_seconds := jobsDefaultTTL

		if value, ok := arguments.Int("ttl_seconds"); ok == true {
			ttl_seconds = value
		}

		if ttl_seconds < 1 {
			ttl_seconds = jobsDefaultTTL
		} else if ttl_seconds > jobsMaxTTL {
			ttl_seconds = jobsMaxTTL
		}

		if container != "" {
			return tool.startContainerJob(program, arguments_list, container, ttl_seconds)
		} else {
			return tool.startHostJob(program, arguments_list, ttl_seconds)
		}

	} else {
		return "", fmt.Errorf("jobs.Start: Invalid parameter \"program\" is not a non-empty string.")
	}

}

func (tool *Jobs) List() (string, error) {

	tool.mutex.Lock()
	defer tool.mutex.Unlock()

	if err := readJobs(tool); err == nil {

		refreshJobs(tool)

		ids := make([]string, 0, len(tool.contents))

		for id := range tool.contents {
			ids = append(ids, id)
		}

		sort.Strings(ids)

		if len(ids) > jobsMaxLimit {
			ids = ids[0:jobsMaxLimit]
		}

		lines := make([]string, 0, len(ids))

		for _, id := range ids {
			lines = append(lines, formatJobSummary(tool.contents[id]))
		}

		result := make([]string, 0)
		result = append(result, fmt.Sprintf("jobs.List: %d jobs.", len(lines)))
		result = append(result, lines...)

		return strings.Join(result, "\n"), nil

	} else {
		return "", fmt.Errorf("jobs.List: Cannot read jobs.")
	}

}

func (tool *Jobs) Stat(id string) (string, error) {

	if isJobID(id) == true {

		tool.mutex.Lock()
		defer tool.mutex.Unlock()

		if err := readJobs(tool); err == nil {

			job, ok := tool.contents[id]

			if ok == true {

				refreshJob(tool, id, &job)

				buffer, err1 := json.MarshalIndent(job, "", "\t")

				if err1 == nil {
					return strings.Join([]string{
						fmt.Sprintf("jobs.Stat: %s", id),
						string(buffer),
					}, "\n"), nil
				} else {
					return "", fmt.Errorf("jobs.Stat: Cannot serialize job \"%s\".", id)
				}

			} else {
				return "", fmt.Errorf("jobs.Stat: Job \"%s\" does not exist.", id)
			}

		} else {
			return "", fmt.Errorf("jobs.Stat: Cannot read jobs.")
		}

	} else {
		return "", fmt.Errorf("jobs.Stat: Invalid job ID \"%s\".", id)
	}

}

func (tool *Jobs) Logs(id string, arguments utils_chat.Arguments) (string, error) {

	if isJobID(id) == true {

		tool.mutex.Lock()
		defer tool.mutex.Unlock()

		if err := readJobs(tool); err == nil {

			job, ok := tool.contents[id]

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

				output, err1 := readJobLog(tool, job, offset, limit)

				if err1 == nil {
					return strings.Join([]string{
						fmt.Sprintf("jobs.Logs: %s", id),
						output,
					}, "\n"), nil
				} else {
					return "", fmt.Errorf("jobs.Logs: %s", err1.Error())
				}

			} else {
				return "", fmt.Errorf("jobs.Logs: Job \"%s\" does not exist.", id)
			}

		} else {
			return "", fmt.Errorf("jobs.Logs: Cannot read jobs.")
		}

	} else {
		return "", fmt.Errorf("jobs.Logs: Invalid job ID \"%s\".", id)
	}

}

func (tool *Jobs) Stop(id string, arguments utils_chat.Arguments) (string, error) {

	if isJobID(id) == true {

		is_force, _ := arguments.Bool("force")

		tool.mutex.Lock()
		defer tool.mutex.Unlock()

		if err := readJobs(tool); err == nil {

			job, ok := tool.contents[id]

			if ok == true {

				if job.Status == "running" {

					err1 := stopJob(tool, &job, is_force)

					if err1 != nil {
						return "", fmt.Errorf("jobs.Stop: %s", err1.Error())
					}

					job.Status = "stopped"
					job.FinishedAt = schemas.NewDatetime()
					job.UpdatedAt = schemas.NewDatetime()
					writeJob(tool, job)

				}

				return fmt.Sprintf("jobs.Stop: Job \"%s\" stopped.", id), nil

			} else {
				return "", fmt.Errorf("jobs.Stop: Job \"%s\" does not exist.", id)
			}

		} else {
			return "", fmt.Errorf("jobs.Stop: Cannot read jobs.")
		}

	} else {
		return "", fmt.Errorf("jobs.Stop: Invalid job ID \"%s\".", id)
	}

}

func (tool *Jobs) Remove(id string) (string, error) {

	if isJobID(id) == true {

		tool.mutex.Lock()
		defer tool.mutex.Unlock()

		if err := readJobs(tool); err == nil {

			job, ok := tool.contents[id]

			if ok == true {

				if job.Status == "running" {
					stopJob(tool, &job, true)
				}

				directory, err1 := jobDirectory(tool, id)

				if err1 == nil {
					os.RemoveAll(directory)
				}

				delete(tool.contents, id)

				return fmt.Sprintf("jobs.Remove: Job \"%s\" removed.", id), nil

			} else {
				return "", fmt.Errorf("jobs.Remove: Job \"%s\" does not exist.", id)
			}

		} else {
			return "", fmt.Errorf("jobs.Remove: Cannot read jobs.")
		}

	} else {
		return "", fmt.Errorf("jobs.Remove: Invalid job ID \"%s\".", id)
	}

}

func (tool *Jobs) startHostJob(program string, arguments []string, ttl_seconds int) (string, error) {

	if slices.Contains(tool.AllowedPrograms, program) == true {

		job_id := generateJobID()
		directory, err0 := jobDirectory(tool, job_id)

		if err0 == nil {

			err1 := os.MkdirAll(directory, 0755)

			if err1 == nil {

				output_path := filepath.Join(directory, "output.log")
				log_file, err2 := os.OpenFile(output_path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0600)

				if err2 == nil {

					sanitized := make([]string, 0, len(arguments))

					for _, argument := range arguments {

						value, err3 := utils_shell.SanitizeProgramArgument(tool.Sandbox, tool.Capabilities, argument)

						if err3 == nil {

							sanitized = append(sanitized, value)

						} else {

							log_file.Close()
							return "", fmt.Errorf("jobs.Start: %s", err3.Error())

						}

					}

					read_paths, write_paths := tool.Capabilities.SandboxPaths()

					cmd, err4 := utils_sandbox.CommandContextWithPermissions(
						context.Background(),
						tool.Sandbox,
						program,
						sanitized,
						utils_sandbox.Permissions{
							ReadPaths:  read_paths,
							WritePaths: write_paths,
							Network:    tool.Capabilities.AllowsNetworkEgress(),
						},
					)

					if err4 == nil {

						utils_sandbox.DetachProcess(cmd)

						cmd.Stdin = strings.NewReader("")
						cmd.Stdout = log_file
						cmd.Stderr = log_file

						err5 := cmd.Start()

						if err5 == nil {

							now := schemas.NewDatetime()

							job := Job{
								ID:         job_id,
								Owner:      tool.AgentName,
								Kind:       "host",
								Program:    program,
								Arguments:  sanitized,
								Workdir:    tool.Sandbox,
								PID:        cmd.Process.Pid,
								Status:     "running",
								TTLSeconds: ttl_seconds,
								OutputPath: filepath.Join(".jobs", job_id, "output.log"),
								StartedAt:  now,
								UpdatedAt:  now,
							}

							tool.contents[job.ID] = job
							writeJob(tool, job)

							go waitHostJob(tool, job_id, cmd, log_file)

							return fmt.Sprintf("jobs.Start: Job \"%s\" started with PID %d.", job_id, job.PID), nil

						} else {

							log_file.Close()
							return "", fmt.Errorf("jobs.Start: %s", err5.Error())

						}

					} else {

						log_file.Close()
						return "", fmt.Errorf("jobs.Start: %s", err4.Error())

					}

				} else {
					return "", fmt.Errorf("jobs.Start: Cannot create output log.")
				}

			} else {
				return "", fmt.Errorf("jobs.Start: Cannot create job directory.")
			}

		} else {
			return "", fmt.Errorf("jobs.Start: %s", err0.Error())
		}

	} else {
		return "", fmt.Errorf("jobs.Start: Invalid program \"%s\": Attempt to execute unallowed program", program)
	}

}

func (tool *Jobs) startContainerJob(program string, arguments []string, container string, ttl_seconds int) (string, error) {

	_, err0 := utils_podman.Inspect(container, utils_podman.Label(tool.Sandbox))

	if err0 == nil {

		job_id := generateJobID()
		directory, err1 := jobDirectory(tool, job_id)

		if err1 == nil {

			err2 := os.MkdirAll(directory, 0755)

			if err2 == nil {

				pid_path := filepath.Join("/workspace", ".jobs", job_id, "pid")
				output_path := filepath.Join("/workspace", ".jobs", job_id, "output.log")

				err3 := utils_podman.ExecDetached(container, program, arguments, pid_path, output_path)

				if err3 == nil {

					now := schemas.NewDatetime()
					pid := readContainerPID(directory)

					job := Job{
						ID:         job_id,
						Owner:      tool.AgentName,
						Kind:       "container",
						Program:    program,
						Arguments:  arguments,
						Container:  container,
						Workdir:    "/workspace",
						PID:        pid,
						Status:     "running",
						TTLSeconds: ttl_seconds,
						OutputPath: filepath.Join(".jobs", job_id, "output.log"),
						StartedAt:  now,
						UpdatedAt:  now,
					}

					tool.contents[job.ID] = job
					writeJob(tool, job)

					return fmt.Sprintf("jobs.Start: Job \"%s\" started in container \"%s\".", job_id, container), nil

				} else {
					return "", fmt.Errorf("jobs.Start: %s", err3.Error())
				}

			} else {
				return "", fmt.Errorf("jobs.Start: Cannot create job directory.")
			}

		} else {
			return "", fmt.Errorf("jobs.Start: %s", err1.Error())
		}

	} else {
		return "", fmt.Errorf("jobs.Start: %s", err0.Error())
	}

}
