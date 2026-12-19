package implants

import "exocomp/schemas"
import _ "embed"
import "encoding/json"

//go:embed Implants.json
var implantsJSON []byte

var ImplantsSchema []schemas.Tool

func init() {

	schema := make([]schemas.Tool, 0)
	err := json.Unmarshal(implantsJSON, &schema)

	if err == nil {
		ImplantsSchema = schema
	} else {
		panic(err)
	}

}
