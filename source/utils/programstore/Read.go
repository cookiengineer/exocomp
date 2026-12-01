package programstore

import "encoding/json"
import "fmt"
import "os"

func Read(playground string) ([]Program, error) {

	data, err0 := os.ReadFile(definedProgramsPath(playground))

	if err0 == nil {

		index := Index{}

		if err1 := json.Unmarshal(data, &index); err1 == nil {
			return index.Programs, nil
		} else {
			return nil, fmt.Errorf("programstore.Read: Cannot parse defined programs.")
		}

	} else if os.IsNotExist(err0) == true {
		return make([]Program, 0), nil
	} else {
		return nil, fmt.Errorf("programstore.Read: Cannot read defined programs.")
	}

}
