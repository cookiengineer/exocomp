package sarif

import "encoding/json"
import "fmt"

func MarshalViews(views []View) ([]byte, error) {

	data, err0 := json.MarshalIndent(views, "", "\t")

	if err0 == nil {

		return data, nil
	} else {
		return nil, fmt.Errorf("sarif.MarshalViews: Cannot serialize SARIF views.")
	}

}
