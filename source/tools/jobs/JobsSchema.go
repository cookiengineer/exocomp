package jobs

import "exocomp/schemas"
import _ "embed"
import "encoding/json"

//go:embed Jobs.json
var jobsJSON []byte

var JobsSchema []schemas.Tool

func init() {

	schema := make([]schemas.Tool, 0)
	err := json.Unmarshal(jobsJSON, &schema)

	if err == nil {
		JobsSchema = schema
	} else {
		panic(err)
	}

}
