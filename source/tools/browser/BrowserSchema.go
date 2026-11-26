package browser

import "exocomp/schemas"
import _ "embed"
import "encoding/json"

//go:embed Browser.json
var browserJSON []byte

var BrowserSchema []schemas.Tool

func init() {

	schema := make([]schemas.Tool, 0)
	err := json.Unmarshal(browserJSON, &schema)

	if err == nil {
		BrowserSchema = schema
	} else {
		panic(err)
	}

}
