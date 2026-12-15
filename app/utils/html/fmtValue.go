package html

import "encoding/json"

func fmtValue(value any) string {

	if value == nil {
		return "null"
	} else {

		switch value.(type) {

		case string:

			return value.(string)

		default:

			bytes, err := json.Marshal(value)

			if err == nil {
				return string(bytes)
			}

		}

		return ""

	}
}
