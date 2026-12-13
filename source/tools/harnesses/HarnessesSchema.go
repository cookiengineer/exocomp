package harnesses

import "exocomp/schemas"
import _ "embed"
import "encoding/json"

//go:embed Harnesses.json
var harnessesJSON []byte

var HarnessesSchema []schemas.Tool

func init() {

	schema := make([]schemas.Tool, 0)
	err := json.Unmarshal(harnessesJSON, &schema)

	if err == nil {
		HarnessesSchema = schema
	} else {
		panic(err)
	}

}
