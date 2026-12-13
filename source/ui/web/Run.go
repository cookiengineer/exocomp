package web

import "exocomp/types"
import "fmt"
import "os"
import "strings"

func Run(agent *types.Agent, config *types.Config) {

	server := NewServer(agent, config)
	harness := ""

	if agent.Harness != nil {
		harness = agent.Harness.Name
	}

	fmt.Fprintf(os.Stdout, "[config]:\n")
	fmt.Fprintf(os.Stdout, "| Agent:   %s | %s | %s | %.2f\n", agent.Name, agent.Role, agent.Model, agent.Temperature)
	fmt.Fprintf(os.Stdout, "| Harness: %s\n", harness)
	fmt.Fprintf(os.Stdout, "| Tools:   %s\n", strings.Join(agent.AllowedTools, ", "))
	fmt.Fprintf(os.Stdout, "| Sandbox: %s\n", config.Sandbox)
	fmt.Fprintf(os.Stdout, "| URL:     %s\n", config.URL.String())
	fmt.Fprintf(os.Stdout, "| Web:     %s\n", server.URL.String())
	fmt.Fprintf(os.Stdout, "| Debug:   %t\n", config.Debug)
	fmt.Fprintf(os.Stdout, "\n")
	os.Stdout.Sync()

	server.Init()

}
