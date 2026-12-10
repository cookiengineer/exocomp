package jsonl

import "exocomp/engine"
import "exocomp/schemas"
import "exocomp/tools/agents"
import "exocomp/tools/humans"
import "exocomp/types"
import utils_capabilities "exocomp/utils/capabilities"
import "bufio"
import "encoding/json"
import "fmt"
import "os"
import "os/signal"
import "strings"
import "sync"
import "syscall"
import "time"

type Client struct {
	Renderer *Renderer
	Session  *engine.Session
	Output   *sync.Mutex
	role     string
	queue    chan schemas.Message
	humans   *humans.Humans
}

func NewClient(agent *types.Agent, config *types.Config) *Client {

	// NOTE: Session Recovery managed by Agents Tool

	session := engine.NewSession(agent, config)
	renderer := NewRenderer(session)

	if encoded := strings.TrimSpace(os.Getenv("EXOCOMP_CAPABILITIES")); encoded != "" {
		if capabilities, err := utils_capabilities.Decode(encoded); err == nil {
			_ = session.Capabilities.Grant(capabilities)
		}
	}

	session.InstallTools()
	session.InstallAdapters()

	// NOTE: Agent Recovery managed by Agents Tool

	client := &Client{
		Renderer: renderer,
		Session:  session,
		Output:   renderer.Output,
		role:     "user",
		queue:    make(chan schemas.Message, 64),
		humans:   nil,
	}

	tool := session.GetTool("agents.Quit")

	if tool != nil {

		agents_tool, ok := tool.(*agents.Agents)

		if ok == true {
			agents_tool.OnQuit = client.QuitHook
		}

	}

	human_tool := session.GetTool("humans")

	if human_tool != nil {

		humans_tool, ok := human_tool.(*humans.Humans)

		if ok == true {

			client.humans = humans_tool
			humans_tool.OnQuestion = client.QuestionHook
			humans_tool.OnDone = client.QuestionDoneHook

		}

	}

	return client

}

func (client *Client) writeLine(prefix string, payload any) error {

	bytes, err0 := json.Marshal(payload)

	if err0 == nil {

		client.Output.Lock()
		_, err1 := fmt.Fprintf(os.Stdout, "%s:%s\n", prefix, string(bytes))
		os.Stdout.Sync()
		client.Output.Unlock()

		return err1

	} else {
		return err0
	}

}

func (client *Client) QuestionHook(question *types.Question) error {
	return client.writeLine("types.Question", question)
}

func (client *Client) QuestionDoneHook(question *types.Question) {
	_ = client.writeLine("types.QuestionDone", types.QuestionDone{ID: question.ID})
}

func (client *Client) QuitHook(report string, is_success bool) {

	deadline := time.Now().Add(5 * time.Second)

	for time.Now().Before(deadline) == true {

		if client.Renderer.Flushed() == true {
			break
		} else {
			time.Sleep(20 * time.Millisecond)
		}

	}

	os.Stdout.Sync()

	if is_success == true {
		os.Exit(0)
	} else {
		os.Exit(1)
	}

}

func (client *Client) Destroy() {

	if client.Session != nil {
		client.Session.Destroy()
	}

	if client.Renderer != nil {
		client.Renderer.Destroy()
	}

}

func (client *Client) Init() bool {

	signals := make(chan os.Signal, 1)

	signal.Notify(
		signals,
		syscall.SIGINT,
		syscall.SIGTERM,
	)

	go func() {
		client.Session.Init()
	}()

	go func() {
		client.InputLoop()
	}()

	go func() {
		client.MessageLoop()
	}()

	go func() {
		client.ContextUsageLoop()
	}()

	go func() {
		client.Renderer.RenderLoop()
	}()

	select {
	case sig := <-signals:

		switch sig {

		case syscall.SIGINT:

			client.Destroy()
			fmt.Fprintf(os.Stderr, "Received signal: %s\n", "SIGINT")
			os.Exit(0)

		case syscall.SIGTERM:

			client.Destroy()
			fmt.Fprintf(os.Stderr, "Received signal: %s\n", "SIGTERM")
			os.Exit(0)

		default:

			client.Destroy()
			fmt.Fprintf(os.Stderr, "Received signal: %s\n", sig.String())
			os.Exit(0)

		}

	}

	return true

}

func (client *Client) InputLoop() {

	scanner := bufio.NewScanner(os.Stdin)
	scanner.Buffer(make([]byte, 64*1024), 4*1024*1024)

	for scanner.Scan() == true {

		role := client.role
		prompt := strings.TrimSpace(scanner.Text())

		if prompt != "" && client.Session != nil {

			if client.Session.Config.Debug == true {
				fmt.Fprintf(os.Stderr, "jsonl.Client: input %q\n", prompt)
			}

			if strings.HasPrefix(prompt, "types.Answer:") == true {

				answer := types.Answer{}
				err0 := json.Unmarshal([]byte(prompt[13:]), &answer)

				if err0 == nil && client.humans != nil {

					if client.Session.Config.Debug == true {
						fmt.Fprintf(os.Stderr, "jsonl.Client: received answer id=%s\n", answer.ID)
					}

					_, err1 := client.humans.AnswerByID(answer.ID, answer.Answer)

					if err1 != nil && client.Session.Config.Debug == true {
						fmt.Fprintf(os.Stderr, "jsonl.Client: cannot answer id=%s: %s\n", answer.ID, err1.Error())
					}

				}

			} else if role == "user" || role == "assistant" {

				command := types.ParseCommand(prompt)

				if command != nil {

					client.Session.CallTool("", command.Namespace, command.Method, command.Arguments)

				} else if strings.HasPrefix(prompt, "{") && strings.HasSuffix(prompt, "}") {

					tmp := schemas.Message{}
					err1 := json.Unmarshal([]byte(prompt), &tmp)

					if err1 == nil && role == tmp.Role {

						if client.Session.Config.Debug == true {
							fmt.Fprintf(os.Stderr, "jsonl.Client: enqueue user message\n")
						}

						client.queue <- schemas.Message{
							Role:    tmp.Role,
							Content: tmp.Content,
						}

					} else {
						fmt.Fprintf(os.Stderr, "Error: jsonl.Client: %s", "Invalid schemas.Message")
					}

				}

			}

		}

	}

}

// MessageLoop serializes user messages behind the current inference request.
// The previous implementation called SendChatRequest directly from InputLoop,
// which dropped agents.Steer messages whenever the agent was busy.
func (client *Client) MessageLoop() {

	for message := range client.queue {

		for client.Session.IsWaiting() == true {
			time.Sleep(20 * time.Millisecond)
		}

		if client.Session.Config.Debug == true {
			fmt.Fprintf(os.Stderr, "jsonl.Client: sending queued user message\n")
		}

		for {

			err := client.Session.SendChatRequest(message)

			if err == nil {

				if client.Session.Config.Debug == true {
					fmt.Fprintf(os.Stderr, "jsonl.Client: queued user message sent\n")
				}

				break

			} else if strings.Contains(err.Error(), "busy") == true {

				time.Sleep(20 * time.Millisecond)
				continue

			} else {

				fmt.Fprintf(os.Stderr, "Error: jsonl.Client: %s\n", err.Error())
				break

			}

		}

	}

}

func (client *Client) ContextUsageLoop() {

	last_tokens := 0
	heartbeat := time.NewTicker(15 * time.Second)
	defer heartbeat.Stop()

	for {

		select {

		case <-heartbeat.C:

			client.RenderContextUsage()

		default:

			tokens := client.Session.Agent.ContextUsage.Tokens

			if last_tokens != tokens {

				last_tokens = tokens
				client.RenderContextUsage()

			}

			time.Sleep(100 * time.Millisecond)

		}

	}

}

func (client *Client) RenderContextUsage() {

	bytes, err := json.Marshal(client.Session.Agent.ContextUsage)

	if err == nil {

		client.Output.Lock()
		fmt.Fprintf(os.Stdout, "types.ContextUsage:%s\n", string(bytes))
		os.Stdout.Sync()
		client.Output.Unlock()

	}

}

func (client *Client) SetRole(role string) {

	if role == "user" || role == "assistant" {
		client.role = role
	}

}
