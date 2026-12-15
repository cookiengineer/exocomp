package main

import "exocomp/actions"
import "exocomp/blueprints"
import "exocomp/engine"
import "exocomp/types"
import ui_web "exocomp/ui/web"
import utils_cli "exocomp/utils/cli"
import "fmt"
import "os"
import "strings"

func main() {

	utils_cli.PrependExocompProgramsToPath()

	var config *types.Config = nil
	var mode string = ""

	if len(os.Args) > 1 {

		tmp1 := strings.TrimSpace(os.Args[1])

		switch tmp1 {

		case "config":
			mode = "config"

		case "web":
			mode = "web"

		}

		config = utils_cli.ParseConfig(os.Args[1:])

	}

	if mode != "" && config != nil {

		store, _ := blueprints.NewStore(config.Playground)
		agent := store.NewAgent(config)

		if agent != nil {

			config.Update(
				agent.Name,
				agent.Role,
				agent.Model,
				config.Prompt,
				agent.Temperature,
			)

		} else {

			fmt.Fprintf(os.Stderr, "Error: Unknown agent role or harness.")
			os.Exit(1)

		}

		err0 := os.MkdirAll(config.Sandbox, 0755)

		if err0 == nil {

			switch mode {

			case "config":
				actions.Config(agent, config)

			case "web":
				if err1 := engine.ValidateRecovery(config.Playground, config.Role, config.Name, utils_cli.HasOption(os.Args[1:], "name")); err1 != nil {

					fmt.Fprintf(os.Stderr, "Error: %s\n", err1.Error())
					os.Exit(1)

				}
				ui_web.Run(agent, config)

			default:
				actions.Usage([]string{"config", "web"})

			}

		} else {

			fmt.Fprintf(os.Stderr, "Error: %s", err0.Error())
			os.Exit(1)

		}

	} else {

		actions.Usage([]string{"config", "web"})

	}

}
