package packaging

import "strconv"
import "strings"

func quoteArray(values []string) string {

	quoted := make([]string, 0, len(values))

	for _, value := range values {
		quoted = append(quoted, strconv.Quote(value))
	}

	return strings.Join(quoted, " ")

}
