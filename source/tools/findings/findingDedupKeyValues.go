package findings

import "sort"
import "strings"

func findingDedupKeyValues(vuln_class string, cwe string, endpoint string, parameter string, title string, asset_ids []string) string {

	class := strings.ToLower(strings.TrimSpace(vuln_class))

	if class == "" {
		class = strings.ToLower(strings.TrimSpace(cwe))
	}

	if class == "" {
		class = strings.ToLower(strings.TrimSpace(title))
	}

	endpoint = strings.ToLower(strings.TrimSpace(endpoint))
	parameter = strings.ToLower(strings.TrimSpace(parameter))

	assets := append([]string{}, asset_ids...)
	sort.Strings(assets)

	return strings.Join([]string{
		class,
		endpoint,
		parameter,
		strings.Join(assets, "\x00"),
	}, "\x00")

}
