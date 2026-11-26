package facts

import "exocomp/schemas"
import _ "embed"
import "encoding/json"

//go:embed Facts.json
var factsJSON []byte

var FactsSchema []schemas.Tool

func init() {

	schema := make([]schemas.Tool, 0)
	err := json.Unmarshal(factsJSON, &schema)

	if err == nil {
		FactsSchema = schema
	} else {
		panic(err)
	}

}
