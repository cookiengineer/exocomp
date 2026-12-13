package programs

import utils_chat "exocomp/utils/chat"
import utils_programstore "exocomp/utils/programstore"
import "fmt"
import "strings"

func parseDefineArguments(tool *Programs, arguments utils_chat.Arguments) (string, string, bool, error) {

	name, ok1 := arguments.String("name")
	source, ok2 := arguments.String("source")

	if ok1 == true && ok2 == true {

		name = strings.TrimSpace(name)
		source = strings.TrimSpace(source)

		if utils_programstore.IsValidName(name) == false {
			return "", "", false, fmt.Errorf("programs.Define: Invalid program name \"%s\".", name)
		} else if isReservedProgram(tool, name) == true {
			return "", "", false, fmt.Errorf("programs.Define: Program name \"%s\" is reserved.", name)
		} else if source == "" {
			return "", "", false, fmt.Errorf("programs.Define: Invalid parameter \"source\" is empty.")
		} else {

			overwrite, _ := arguments.Bool("overwrite")
			return name, source, overwrite, nil

		}

	} else {
		return "", "", false, fmt.Errorf("programs.Define: Invalid parameters \"name\" and \"source\" are required.")
	}

}
