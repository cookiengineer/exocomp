package types

import "fmt"
import "strings"

type Command struct {
	Name      string         `json:"name"`
	Namespace string         `json:"namespace"`
	Method    string         `json:"method"`
	Arguments map[string]any `json:"arguments"`
}

func ParseCommand(prompt string) *Command {

	command := &Command{
		Name:      "",
		Namespace: "",
		Method:    "",
		Arguments: make(map[string]any),
	}

	err := command.Parse(prompt)

	if err == nil {
		return command
	} else {
		return nil
	}

}

func (command *Command) Parse(prompt string) error {

	if strings.HasPrefix(prompt, "/") && strings.Contains(prompt, " ") && strings.Contains(prompt, "\n") == false {

		name := prompt[1:strings.Index(prompt, " ")]

		if strings.Contains(name, ".") == true {

			command.Name = strings.TrimSpace(name)
			command.Namespace = strings.TrimSpace(command.Name[0:strings.Index(command.Name, ".")])
			command.Method = strings.TrimSpace(command.Name[strings.LastIndex(command.Name, ".")+1:])
			command.Arguments = parseCommandArguments(strings.TrimSpace(prompt[1+len(name)+1:]))

			return nil

		} else {
			return fmt.Errorf("types.ParseCommand: Invalid command tool name \"%s\".", name)
		}

	} else {
		return fmt.Errorf("types.ParseCommand: Invalid command prompt syntax.")
	}

}
