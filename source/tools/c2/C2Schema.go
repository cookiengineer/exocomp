package c2

import "exocomp/schemas"
import _ "embed"
import "encoding/json"

//go:embed C2.json
var c2JSON []byte

var C2Schema []schemas.Tool

func init() {

	schema := make([]schemas.Tool, 0)
	err := json.Unmarshal(c2JSON, &schema)

	if err == nil {
		C2Schema = schema
	} else {
		panic(err)
	}

}
