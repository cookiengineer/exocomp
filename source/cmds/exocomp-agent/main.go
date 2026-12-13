package main

import "exocomp/actions"
import "exocomp/blueprints"
import ui_jsonl "exocomp/ui/jsonl"
import utils_cli "exocomp/utils/cli"
import "fmt"
import "os"
import "strings"

func main() {

	utils_cli.PrependExocompProgramsToPath()

	arguments := os.Args[1:]
	show_usage := false

	if len(arguments) == 0 {
		show_usage = true
	}

	for _, argument := range arguments {

		tmp := strings.TrimSpace(argument)

		if strings.HasPrefix(tmp, "--") == false || tmp == "--help" {

			show_usage = true
			break

		}

	}

	if show_usage == false {

		config := utils_cli.ParseConfig(arguments)

		if config != nil {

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

				ui_jsonl.Run(agent, config)

			} else {

				fmt.Fprintf(os.Stderr, "Error: %s", err0.Error())
				os.Exit(1)

			}

		} else {

			actions.UsageAgent()

		}

	} else {

		actions.UsageAgent()

	}

}
