package sarif

import "encoding/json"
import "fmt"

func Marshal(document Document) ([]byte, error) {

	data, err0 := json.MarshalIndent(document, "", "\t")

	if err0 == nil {

		return data, nil
	} else {
		return nil, fmt.Errorf("sarif.Marshal: Cannot serialize SARIF document.")
	}

}
