package sarif

import "encoding/json"
import "fmt"

func Unmarshal(data []byte) (Document, error) {

	document := Document{}

	if err := json.Unmarshal(data, &document); err == nil {

		return document, nil
	} else {
		return Document{}, fmt.Errorf("sarif.Unmarshal: Cannot parse SARIF results.")
	}

}
