package samples

import "exocomp/schemas"
import _ "embed"
import "encoding/json"

//go:embed Samples.json
var samplesJSON []byte

var SamplesSchema []schemas.Tool

func init() {

	schema := make([]schemas.Tool, 0)
	err := json.Unmarshal(samplesJSON, &schema)

	if err == nil {
		SamplesSchema = schema
	} else {
		panic(err)
	}

}
