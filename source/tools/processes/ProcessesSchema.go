package processes

import "exocomp/schemas"
import _ "embed"
import "encoding/json"

//go:embed Processes.json
var processesJSON []byte

var ProcessesSchema []schemas.Tool

func init() {

	schema := make([]schemas.Tool, 0)
	err := json.Unmarshal(processesJSON, &schema)

	if err == nil {
		ProcessesSchema = schema
	} else {
		panic(err)
	}

}
