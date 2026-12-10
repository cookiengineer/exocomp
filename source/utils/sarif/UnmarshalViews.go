package sarif

import "encoding/json"
import "fmt"

func UnmarshalViews(data []byte) ([]View, error) {

	result := make([]View, 0)

	if err := json.Unmarshal(data, &result); err == nil {

		return result, nil
	} else {
		return nil, fmt.Errorf("sarif.UnmarshalViews: Cannot parse SARIF views.")
	}

}
