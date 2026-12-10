package capabilities

import "encoding/base64"
import "encoding/json"
import "fmt"

// Decode parses the ephemeral child-process capability channel.
func Decode(encoded string) ([]Capability, error) {

	bytes, err0 := base64.StdEncoding.DecodeString(encoded)

	if err0 == nil {

		result := make([]Capability, 0)
		err1 := json.Unmarshal(bytes, &result)

		if err1 == nil {
			return result, nil
		} else {
			return nil, fmt.Errorf("capabilities.Decode: Invalid payload.")
		}

	} else {
		return nil, fmt.Errorf("capabilities.Decode: Invalid encoding.")
	}

}
