package jsonl

import "exocomp/types"
import "fmt"
import "os"
import "strings"

func Run(agent *types.Agent, config *types.Config) {

	harness := ""

	if agent.Harness != nil {
		harness = agent.Harness.Name
	}

	fmt.Fprintf(os.Stderr, "[config]:\n")
	fmt.Fprintf(os.Stderr, "| Agent:   %s | %s | %s | %.2f\n", agent.Name, agent.Role, agent.Model, agent.Temperature)
	fmt.Fprintf(os.Stderr, "| Harness: %s\n", harness)
	fmt.Fprintf(os.Stderr, "| Tools:   %s\n", strings.Join(agent.AllowedTools, ", "))
	fmt.Fprintf(os.Stderr, "| Sandbox: %s\n", config.Sandbox)
	fmt.Fprintf(os.Stderr, "| URL:     %s\n", config.URL.String())
	fmt.Fprintf(os.Stderr, "| Debug:   %t\n", config.Debug)
	fmt.Fprintf(os.Stderr, "\n")

	os.Stdout.Sync()
	os.Stderr.Sync()

	client := NewClient(agent, config)
	client.SetRole("user")

	result := client.Init()

	if result == true {
		os.Exit(0)
	} else {
		os.Exit(1)
	}

}
