package facts

import "exocomp/types"
import "strings"

func factMatchesQuery(fact types.Fact, query string) bool {

	query = strings.ToLower(strings.TrimSpace(query))

	if query == "" {
		return true
	} else {

		values := []string{
			fact.Summary,
			fact.Detail,
			fact.Evidence,
			fact.Source,
		}

		values = append(values, fact.AssetIDs...)
		values = append(values, fact.FindingIDs...)
		values = append(values, fact.Tags...)

		for _, value := range values {

			if strings.Contains(strings.ToLower(value), query) == true {
				return true
			}

		}

		return false

	}

}
