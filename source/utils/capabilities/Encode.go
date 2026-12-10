package capabilities

import "encoding/base64"
import "encoding/json"

// Encode serializes a capability set for the ephemeral child-process channel.
func Encode(capabilities []Capability) string {

	bytes, err := json.Marshal(capabilities)

	if err == nil {
		return base64.StdEncoding.EncodeToString(bytes)
	} else {
		return ""
	}

}
