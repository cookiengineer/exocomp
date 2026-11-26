package agents

import agents_roles "exocomp/agents"
import "exocomp/schemas"
import "exocomp/types"
import utils_chat "exocomp/utils/chat"
import utils_cli "exocomp/utils/cli"
import utils_findings "exocomp/utils/findings"
import utils_fmt "exocomp/utils/fmt"
import utils_rand "exocomp/utils/rand"
import utils_sandbox "exocomp/utils/sandbox"
import "bytes"
import "context"
import "encoding/json"
import "fmt"
import "io"
import net_url "net/url"
import "os"
import "os/exec"
import "slices"
import "sort"
import "strings"
import "sync"
import "time"

type agentProcess struct {
	cmd         *exec.Cmd
	cancel      context.CancelFunc
	done        chan struct{}
	last_write  time.Time
	stdin       io.WriteCloser
	write_mutex *sync.Mutex
}

type Agents struct {
	Methods     []string
	Playground  string
	Sandbox     string
	Model       string
	URL         *net_url.URL
	Debug       bool
	Timeout     time.Duration
	IdleTimeout time.Duration
	OnQuit      func(report string, success bool)
	OnSwitch    func(role string) (string, error)
	readError   error
	mutex       *sync.Mutex
	contents    map[string]*types.Agent
	processes   map[string]*agentProcess
}

func NewAgents(methods []string, playground string, sandbox string, model string, url *net_url.URL, is_debug bool) *Agents {

	agents := &Agents{
		Methods:     methods,
		Playground:  playground,
		Sandbox:     sandbox,
		Model:       model,
		URL:         url,
		Debug:       is_debug,
		Timeout:     30 * time.Minute,
		IdleTimeout: 5 * time.Minute,
		OnQuit:      nil,
		OnSwitch:    nil,
		mutex:       &sync.Mutex{},
		contents:    make(map[string]*types.Agent),
		processes:   make(map[string]*agentProcess),
	}

	// NOTE: readAgents() allowed only at bootup time
	agents.readError = readAgents(agents)

	return agents

}

func (tool *Agents) Name() string {
	return "agents"
}

func (tool *Agents) Call(method string, arguments map[string]any) (string, error) {

	if tool.HasMethod(method) == true {

		if method == "Wait" {

			names := make([]string, 0)

			if raw, ok1 := arguments["names"].([]any); ok1 == true {

				for _, value := range raw {

					if name, ok2 := value.(string); ok2 == true {
						names = append(names, name)
					} else {
						return "", fmt.Errorf("agents.%s: %s", method, "Invalid parameter \"names\" is not an array of strings.")
					}

				}

				mode := "all"

				if value, ok2 := arguments["mode"].(string); ok2 == true {
					mode = value
				}

				timeout_seconds := 60

				if value, ok2 := arguments["timeout_seconds"].(float64); ok2 == true {
					timeout_seconds = int(value)
				}

				return tool.Wait(names, mode, timeout_seconds)

			} else {
				return "", fmt.Errorf("agents.%s: %s", method, "Invalid parameter \"names\" is not an array of strings.")
			}

		} else if method == "Steer" {

			name, ok1 := arguments["name"].(string)
			message, ok2 := arguments["message"].(string)

			if ok1 == true && ok2 == true {
				return tool.Steer(utils_fmt.FormatAgentName(name), message)
			} else if ok1 == true && ok2 == false {
				return "", fmt.Errorf("agents.%s: %s", method, "Invalid parameter \"message\" is not a string.")
			} else if ok1 == false && ok2 == true {
				return "", fmt.Errorf("agents.%s: %s", method, "Invalid parameter \"name\" is not a string.")
			} else {
				return "", fmt.Errorf("agents.%s: %s", method, "Invalid parameters.")
			}

		} else if method == "Trace" {

			name, ok1 := arguments["name"].(string)

			if ok1 == true {

				limit := 20

				if value, ok2 := arguments["limit"].(float64); ok2 == true {
					limit = int(value)
				}

				return tool.Trace(utils_fmt.FormatAgentName(name), limit)

			} else {
				return "", fmt.Errorf("agents.%s: %s", method, "Invalid parameter \"name\" is not a string.")
			}

		} else if method == "List" {

			return tool.List()

		} else if method == "Roles" {

			return tool.Roles()

		} else if method == "Switch" {

			role, ok1 := arguments["role"].(string)

			if ok1 == true {
				return tool.Switch(role)
			} else {
				return "", fmt.Errorf("agents.%s: %s", method, "Invalid parameter \"role\" is not a string.")
			}

		} else if method == "Hire" {

			role, ok1 := arguments["role"].(string)
			prompt, ok2 := arguments["prompt"].(string)
			sandbox, ok3 := arguments["sandbox"].(string)

			if ok1 == true && agents_roles.IsCoordinatorRole(utils_fmt.FormatAgentRole(role)) == true {

				return "", fmt.Errorf("agents.%s: %s", method, "Invalid parameter \"role\" is reserved for the main session.")

			} else if ok1 == true && ok2 == true && ok3 == true {

				return tool.Hire(
					utils_fmt.FormatAgentRole(role),
					utils_fmt.FormatMultiLine(prompt),
					sandbox,
				)

			} else if ok1 == true && ok2 == true && ok3 == false {

				return tool.Hire(
					utils_fmt.FormatAgentRole(role),
					utils_fmt.FormatMultiLine(prompt),
					".",
				)

			} else if ok1 == true && ok2 == false && ok3 == true {
				return "", fmt.Errorf("agents.%s: %s", method, "Invalid parameter \"prompt\" is not a string.")
			} else if ok1 == false && ok2 == true && ok3 == true {
				return "", fmt.Errorf("agents.%s: %s", method, "Invalid parameter \"role\" is not a string.")
			} else {
				return "", fmt.Errorf("agents.%s: %s", method, "Invalid parameters \"role\" is not a string and \"prompt\" is not a string.")
			}

		} else if method == "Fire" {

			name, ok1 := arguments["name"].(string)

			if ok1 == true {
				return tool.Fire(utils_fmt.FormatAgentName(name))
			} else {
				return "", fmt.Errorf("agents.%s: %s", method, "Invalid parameter \"name\" is not a string.")
			}

		} else if method == "Quit" {

			message, ok1 := arguments["message"].(string)

			if ok1 == true {
				return tool.Quit(utils_fmt.FormatMultiLine(message))
			} else {
				return "", fmt.Errorf("agents.%s: %s", method, "Invalid parameter \"message\" is not a string.")
			}

		} else {
			return "", fmt.Errorf("agents.%s: Invalid method.", method)
		}

	} else {
		return "", fmt.Errorf("agents.%s: Method not allowed.", method)
	}

}

func (tool *Agents) GetContent(id string) (any, error) {

	name := utils_fmt.FormatAgentName(id)

	tool.mutex.Lock()
	content, ok := tool.contents[name]
	tool.mutex.Unlock()

	if ok == true {
		return content, nil
	} else {
		return nil, fmt.Errorf("agents.Get: %s does not exist?", name)
	}

}

func (tool *Agents) GetContentIdentifiers() []string {

	result := make([]string, 0)

	tool.mutex.Lock()

	for id, _ := range tool.contents {
		result = append(result, id)
	}

	tool.mutex.Unlock()

	sort.Strings(result)

	return result

}

func (tool *Agents) HasMethod(method string) bool {
	return slices.Contains(tool.Methods, method) == true
}

func (tool *Agents) Schemas() []schemas.Tool {

	result := make([]schemas.Tool, 0)

	for _, method := range tool.Methods {

		for _, schema := range AgentsSchema {

			// NOTE: Patch the JSON Schema based on available Agent Roles _at runtime_
			if schema.Function.Name == fmt.Sprintf("%s.%s", tool.Name(), "Hire") || schema.Function.Name == fmt.Sprintf("%s.%s", tool.Name(), "Switch") {

				roles := make([]string, 0)

				for role, _ := range agents_roles.Roles {

					if schema.Function.Name == fmt.Sprintf("%s.%s", tool.Name(), "Hire") && agents_roles.IsCoordinatorRole(role) == true {
						continue
					}

					roles = append(roles, role)

				}

				sort.Strings(roles)

				property, ok := schema.Function.Parameters.Properties["role"]

				if ok == true {

					property.Enum = roles
					schema.Function.Parameters.Properties["role"] = property

				}

			}

			if schema.Function.Name == fmt.Sprintf("%s.%s", tool.Name(), method) {
				result = append(result, schema)
			}

		}

	}

	return result

}

// NOTE: Wait blocks until the named agents finish or the timeout expires.
// This is deliberate: the software-lead model would otherwise poll in a hot loop and
// blow up its limited context window with identical "still working" tool
// messages. The lifecycle guarantees the done channel always closes
// (reader EOF -> cmd.Wait() -> finalize, forced by the liveness watchdog).
func (tool *Agents) Wait(names []string, mode string, timeout_seconds int) (string, error) {

	normalized, normalized_mode, normalized_timeout, err0 := normalizeWaitRequest(tool, names, mode, timeout_seconds)

	if err0 == nil {
		return tool.waitForAgents(normalized, normalized_mode, normalized_timeout)
	} else {
		return "", err0
	}

}

func (tool *Agents) waitForAgents(names []string, mode string, timeout_seconds int) (string, error) {

	deadline := time.Now().Add(time.Duration(timeout_seconds) * time.Second)
	timed_out := false

	for {

		tool.mutex.Lock()

		finished := 0

		for _, name := range names {

			if agentIsFinished(tool.contents[name]) == true {
				finished++
			}

		}

		tool.mutex.Unlock()

		if mode == "any" && finished > 0 {

			break

		} else if mode == "all" && finished == len(names) {

			break

		}

		if timeout_seconds == 0 {

			break

		} else if time.Now().After(deadline) == true {

			timed_out = true
			break

		}

		time.Sleep(100 * time.Millisecond)

	}

	tool.mutex.Lock()
	defer tool.mutex.Unlock()

	finished := 0
	lines := make([]string, 0, len(names))

	for _, name := range names {

		agent, ok := tool.contents[name]

		if ok == true {

			if agentIsFinished(agent) == true {
				finished++
			}

			status := agent.Status

			if status == "" {
				status = "unknown"
			}

			report := getAgentWorkReport(agent)

			if report != "" {

				report = utils_findings.LimitText(utils_findings.RedactSecrets(report), 4096)
				lines = append(lines, fmt.Sprintf("- Name: \"%s\", Role: %s, Status: %s, Report: %s", name, agent.Role, status, report))

			} else if agentIsFinished(agent) == true {

				lines = append(lines, fmt.Sprintf("- Name: \"%s\", Role: %s, Status: %s, Report: none", name, agent.Role, status))

			} else {

				last := strings.ReplaceAll(formatAgentTrace(agent, 1), "\n", " ")
				lines = append(lines, fmt.Sprintf("- Name: \"%s\", Role: %s, Status: %s, Last: %s", name, agent.Role, status, last))

			}

		}

	}

	result := make([]string, 0)
	result = append(result, fmt.Sprintf("agents.Wait: %d agents, mode=%s, timed_out=%t, %d finished.", len(names), mode, timed_out, finished))
	result = append(result, lines...)

	return strings.Join(result, "\n"), nil

}

func (tool *Agents) Steer(name string, content string) (string, error) {

	result, err0 := tool.SendMessage(name, content)

	if err0 == nil {
		return strings.Replace(result, "agents.SendMessage:", "agents.Steer:", 1), nil
	} else {
		return "", fmt.Errorf("agents.Steer: %s", err0.Error())
	}

}

func (tool *Agents) Trace(name string, limit int) (string, error) {

	if limit <= 0 {
		limit = 20
	} else if limit > 100 {
		limit = 100
	}

	tool.mutex.Lock()
	defer tool.mutex.Unlock()

	agent, ok := tool.contents[name]

	if ok == true {

		status := agent.Status

		if status == "" {
			status = "unknown"
		}

		result := make([]string, 0)
		result = append(result, fmt.Sprintf("agents.Trace: \"%s\" (%s, %s)", name, agent.Role, status))
		result = append(result, formatAgentTrace(agent, limit))

		return strings.Join(result, "\n"), nil

	} else {
		return "", fmt.Errorf("agents.Trace: Agent \"%s\" didn't work for us!", name)
	}

}

func (tool *Agents) await(name string) (string, error) {

	tool.mutex.Lock()
	process, running := tool.processes[name]
	tool.mutex.Unlock()

	if running == true {
		<-process.done
	}

	tool.mutex.Lock()
	agent, ok := tool.contents[name]
	report := ""
	status := ""

	if ok == true {

		report = getAgentWorkReport(agent)
		status = agent.Status

	}

	tool.mutex.Unlock()

	if ok == true {

		if report != "" {

			return fmt.Sprintf("agents.Wait: Agent \"%s\"'s Work Report\n===%s\n===", name, report), nil

		} else {

			if status == "fired" {
				return "", fmt.Errorf("agents.Wait: Agent \"%s\" was fired!", name)
			} else {
				return "", fmt.Errorf("agents.Wait: Agent \"%s\" never finished with a work report!", name)
			}

		}

	} else {
		return "", fmt.Errorf("agents.Wait: Agent \"%s\" didn't work for us!", name)
	}

}

func (tool *Agents) Fire(name string) (string, error) {

	tool.mutex.Lock()
	process, running := tool.processes[name]
	agent, ok := tool.contents[name]

	if ok == true && running == true {
		agent.Status = "fired"
	}

	tool.mutex.Unlock()

	if running == true {

		process.cancel()
		<-process.done

		return fmt.Sprintf("agents.Fire: Agent \"%s\" fired.", name), nil

	} else {
		return "", fmt.Errorf("agents.Fire: Agent \"%s\" already quit!", name)
	}

}

func (tool *Agents) GetAgent(name string) *types.Agent {

	sanitized_name := utils_fmt.FormatAgentName(name)

	tool.mutex.Lock()
	agent, ok := tool.contents[sanitized_name]
	tool.mutex.Unlock()

	if ok == true {
		return agent
	} else {
		return nil
	}

}

func (tool *Agents) GetAgentInfo(name string) *types.Agent {

	sanitized_name := utils_fmt.FormatAgentName(name)

	tool.mutex.Lock()
	agent, ok := tool.contents[sanitized_name]
	tool.mutex.Unlock()

	if ok == true {
		return agent.CloneInfo()
	} else {
		return nil
	}

}

func (tool *Agents) GetAgentSnapshot(name string) *types.Agent {

	sanitized_name := utils_fmt.FormatAgentName(name)

	tool.mutex.Lock()
	agent, ok := tool.contents[sanitized_name]
	tool.mutex.Unlock()

	if ok == true {
		return agent.Clone()
	} else {
		return nil
	}

}

func (tool *Agents) GetAgents() []*types.Agent {

	tool.mutex.Lock()

	result := make([]*types.Agent, 0, len(tool.contents))

	for _, agent := range tool.contents {
		result = append(result, agent.Clone())
	}

	tool.mutex.Unlock()

	sort.Slice(result, func(a int, b int) bool {
		return result[a].Name < result[b].Name
	})

	return result

}

func (tool *Agents) GetNames() []string {

	result := make([]string, 0)

	tool.mutex.Lock()
	for name, _ := range tool.contents {
		result = append(result, name)
	}
	tool.mutex.Unlock()

	sort.Strings(result)

	return result

}

func (tool *Agents) Hire(role string, prompt string, sandbox string) (string, error) {

	name := utils_rand.AgentName(role)

	tool.mutex.Lock()
	_, ok := tool.contents[name]
	tool.mutex.Unlock()

	if ok == false {

		resolved, err0 := utils_sandbox.ResolvePath(tool.Sandbox, sandbox)

		if err0 == nil {

			stat, err1 := os.Stat(resolved)

			if err1 == nil && stat.IsDir() == true {
				// Do Nothing
			} else {
				os.MkdirAll(resolved, 0755)
			}

			exe, err2 := utils_cli.FindAgentBinary()

			if err2 == nil {

				arguments := []string{
					fmt.Sprintf("--name=\"%s\"", name),
					fmt.Sprintf("--role=\"%s\"", role),
					fmt.Sprintf("--prompt=\"%s\"", prompt),
					// --temperature set by agent role
					fmt.Sprintf("--playground=\"%s\"", tool.Sandbox),
					fmt.Sprintf("--sandbox=\"%s\"", resolved),
					fmt.Sprintf("--url=\"%s\"", tool.URL.String()),
				}

				if tool.Debug == true {
					arguments = append(arguments, "--debug")
				}

				timeout := tool.Timeout

				if timeout <= 0 {
					timeout = 30 * time.Minute
				}

				// NOTE: child's playground is parent's sandbox
				ctx, cancel := context.WithTimeout(context.Background(), timeout)
				cmd := exec.CommandContext(ctx, exe, arguments...)
				cmd.Dir = resolved

				stdin_pipe, err3 := cmd.StdinPipe()

				if err3 == nil {

					// XXX: Use this for debugging
					// cmd.Stderr = os.Stderr

					stdout_pipe, err4 := cmd.StdoutPipe()

					if err4 == nil {

						err5 := cmd.Start()

						if err5 == nil {

							agent := agents_roles.NewAgent(types.NewConfig(
								name,
								role,
								tool.Model,
								prompt,
								0.0, // Don't change temperature
								tool.Sandbox,
								resolved,
								tool.URL,
								false,
							))

							if tool.Debug == true {
								// NOTE: exocomp-agent prints the first system message
								agent.Messages = make([]*schemas.Message, 0)
							}

							process := &agentProcess{
								cmd:         cmd,
								cancel:      cancel,
								done:        make(chan struct{}),
								last_write:  time.Now(),
								stdin:       stdin_pipe,
								write_mutex: &sync.Mutex{},
							}

							tool.mutex.Lock()
							tool.contents[name] = agent
							tool.processes[name] = process
							tool.mutex.Unlock()

							// NOTE: Single reader goroutine owns the child stdout lifecycle. It
							// reads unbounded lines, appends messages, and on EOF reaps the
							// process and finalizes the agent status.
							go readProcess(tool, name, process, stdout_pipe)

							// NOTE: Liveness watchdog kills a child that stops producing output.
							go watchProcess(tool, process)

							sandbox_path, _ := utils_sandbox.SanitizePath(tool.Sandbox, resolved)

							return fmt.Sprintf("agents.Hire: Agent \"%s\" hired to work in \"%s\" on:\n%s", name, sandbox_path, prompt), nil

						} else {

							stdin_pipe.Close()
							cancel()
							return "", fmt.Errorf("agents.Hire: Cannot start agent \"%s\".", name)

						}

					} else {

						stdin_pipe.Close()
						cancel()
						return "", fmt.Errorf("agents.Hire: Cannot capture agent output for \"%s\".", name)

					}

				} else {

					cancel()
					return "", fmt.Errorf("agents.Hire: Cannot capture agent input for \"%s\".", name)

				}

			} else {
				return "", fmt.Errorf("agents.Hire: exocomp-agent is not installed.")
			}

		} else {
			return "", fmt.Errorf("agents.Hire: %s", err0.Error())
		}

	} else {
		return "", fmt.Errorf("agents.Hire: Generated agent name \"%s\" is already in use. Please retry agents.Hire.", name)
	}

}

func (tool *Agents) List() (string, error) {

	len_content := 0

	tool.mutex.Lock()
	len_content = len(tool.contents)
	tool.mutex.Unlock()

	if len_content > 0 {

		lines := make([]string, 0)

		tool.mutex.Lock()
		for name, agent := range tool.contents {

			status := agent.Status

			if status == "" {
				status = "unknown"
			}

			lines = append(lines, fmt.Sprintf("- Name: \"%s\", Type: %s, Status: %s", name, agent.Role, status))

		}
		tool.mutex.Unlock()

		sort.Strings(lines)

		result := make([]string, 0)
		result = append(result, fmt.Sprintf("agents.List: %d agents were working for us.", len(lines)))

		for l := 0; l < len(lines); l++ {
			result = append(result, lines[l])
		}

		if tool.readError != nil {
			result = append(result, fmt.Sprintf("- Warning: %s", tool.readError.Error()))
		}

		return strings.Join(result, "\n"), nil

	} else {
		return "", fmt.Errorf("agents.List: No agents are working for us!")
	}

}

func (tool *Agents) Quit(message string) (string, error) {

	report := fmt.Sprintf("agents.Quit: Work Report\n%s", strings.TrimSpace(message))

	if strings.Contains(strings.ToLower(message), "my work is done") == true {

		if tool.OnQuit != nil {
			go tool.OnQuit(strings.TrimSpace(message), true)
		}

		return report, nil

	} else {

		if tool.OnQuit != nil {
			go tool.OnQuit(strings.TrimSpace(message), false)
		}

		return report, nil

	}

}

func (tool *Agents) Roles() (string, error) {

	lines := make([]string, 0)

	for _, template := range agents_roles.Roles {

		if agents_roles.IsCoordinatorRole(template.Role) == false {
			lines = append(lines, fmt.Sprintf("- Role: \"%s\", Description: %s", template.Role, template.Description))
		}

	}

	sort.Strings(lines)

	result := make([]string, 0)
	result = append(result, fmt.Sprintf("agents.Roles: %d available agent roles.", len(lines)))

	for l := 0; l < len(lines); l++ {
		result = append(result, lines[l])
	}

	if tool.readError != nil {
		result = append(result, fmt.Sprintf("- Warning: %s", tool.readError.Error()))
	}

	return strings.Join(result, "\n"), nil

}

func (tool *Agents) SendMessage(name string, content string) (string, error) {

	sanitized_name := utils_fmt.FormatAgentName(name)
	message := strings.TrimSpace(content)

	if message != "" {

		tool.mutex.Lock()
		process, running := tool.processes[sanitized_name]
		tool.mutex.Unlock()

		if running == true && process != nil && process.stdin != nil {

			payload, err0 := json.Marshal(schemas.Message{
				Role:    "user",
				Content: message,
			})

			if err0 == nil {

				process.write_mutex.Lock()
				_, err1 := io.WriteString(process.stdin, string(payload)+"\n")
				process.write_mutex.Unlock()

				if err1 == nil {
					return fmt.Sprintf("agents.SendMessage: Message sent to agent \"%s\".", sanitized_name), nil
				} else {
					return "", fmt.Errorf("agents.SendMessage: Cannot write to agent \"%s\".", sanitized_name)
				}

			} else {
				return "", fmt.Errorf("agents.SendMessage: Cannot encode message for agent \"%s\".", sanitized_name)
			}

		} else {
			return "", fmt.Errorf("agents.SendMessage: Agent \"%s\" is not working.", sanitized_name)
		}

	} else {
		return "", fmt.Errorf("agents.SendMessage: Message must not be empty.")
	}

}

func (tool *Agents) SetAgent(agent *types.Agent) bool {

	sanitized_name := utils_fmt.FormatAgentName(agent.Name)

	if sanitized_name == agent.Name {

		tool.mutex.Lock()
		_, ok := tool.contents[sanitized_name]
		tool.mutex.Unlock()

		if ok == false {

			tool.mutex.Lock()
			tool.contents[sanitized_name] = agent
			tool.mutex.Unlock()

			return true

		}

	}

	return false

}

func (tool *Agents) Summarize(messages []*schemas.Message) (string, error) {

	prompt := strings.Join([]string{
		"Please create a detailed technical summary of the following conversation.",
		"Preserve the user's goals, decisions, important file paths, symbols, tool results and unfinished work.",
		"The latest messages are the newest ones.",
		"",
		utils_chat.SummarizeMessages(messages, true, true, true),
	}, "\n")

	summary, err0 := tool.summarizeMessages(prompt)

	if err0 == nil {
		return summary, nil
	} else {
		return "", fmt.Errorf("agents.Switch: Failed to summarize previous conversation.")
	}

}

func (tool *Agents) summarizeMessages(prompt string) (string, error) {

	tmp, err0 := os.MkdirTemp("/tmp", "exocomp-summarizer-*")

	if err0 == nil {

		exe, err1 := utils_cli.FindAgentBinary()

		if err1 == nil {

			timeout := tool.Timeout

			if timeout <= 0 {
				timeout = 30 * time.Minute
			}

			resolved_url := ""

			if tool.URL != nil {
				resolved_url = tool.URL.String()
			}

			arguments := []string{
				fmt.Sprintf("--name=\"%s\"", utils_rand.AgentName("summarizer")),
				fmt.Sprintf("--role=\"%s\"", "summarizer"),
				fmt.Sprintf("--model=\"%s\"", tool.Model),
				fmt.Sprintf("--prompt=\"%s\"", prompt),
				// --temperature set by agent role
				// --playground set by cmd.Dir
				// --sandbox set by cmd.Dir
				fmt.Sprintf("--url=\"%s\"", resolved_url),
			}

			if tool.Debug == true {
				arguments = append(arguments, "--debug")
			}

			ctx, cancel := context.WithTimeout(context.Background(), timeout)
			defer cancel()

			cmd := exec.CommandContext(ctx, exe, arguments...)
			cmd.Dir = tmp

			stdout_buffer := bytes.Buffer{}
			cmd.Stdout = &stdout_buffer

			err2 := cmd.Run()

			if err2 == nil {

				os.RemoveAll(tmp)

				lines := strings.Split(strings.TrimSpace(stdout_buffer.String()), "\n")

				if len(lines) > 0 {

					line := strings.TrimSpace(lines[len(lines)-1])
					summary := schemas.Message{}

					if strings.HasPrefix(line, "schemas.Message:") == true {
						line = strings.TrimSpace(line[16:])
					}

					err3 := json.Unmarshal([]byte(line), &summary)

					if err3 == nil {
						return strings.TrimSpace(summary.Content), nil
					} else {
						return "", fmt.Errorf("agents.Summarize: Cannot parse summary.")
					}

				} else {
					return "", fmt.Errorf("agents.Summarize: Cannot parse summary.")
				}

			} else {

				os.RemoveAll(tmp)
				return "", fmt.Errorf("agents.Summarize: Cannot summarize messages.")

			}

		} else {

			os.RemoveAll(tmp)
			return "", fmt.Errorf("agents.Summarize: exocomp-agent is not installed.")

		}

	} else {
		return "", fmt.Errorf("agents.Summarize: Cannot create temporary workspace.")
	}

}

func (tool *Agents) Switch(role string) (string, error) {

	role = utils_fmt.FormatAgentRole(role)

	template, ok := agents_roles.Roles[role]

	if ok == true && template != nil {

		if tool.OnSwitch != nil {
			return tool.OnSwitch(role)
		} else {
			return "", fmt.Errorf("agents.Switch: Agent profiles can only be switched in the main session.")
		}

	} else {
		return "", fmt.Errorf("agents.Switch: Unknown agent role \"%s\".", role)
	}

}
