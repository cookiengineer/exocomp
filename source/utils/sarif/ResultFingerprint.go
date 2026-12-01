package sarif

import "sort"
import "strings"

func ResultFingerprint(result Result) string {

	keys := make([]string, 0, len(result.PartialFingerprints)+len(result.Fingerprints))

	for key := range result.PartialFingerprints {
		keys = append(keys, "partial:"+key)
	}

	for key := range result.Fingerprints {
		keys = append(keys, "full:"+key)
	}

	sort.Strings(keys)

	for _, key := range keys {

		if strings.HasPrefix(key, "partial:") == true {

			if value := result.PartialFingerprints[strings.TrimPrefix(key, "partial:")]; value != "" {
				return value
			}

		} else if value := result.Fingerprints[strings.TrimPrefix(key, "full:")]; value != "" {
			return value
		}

	}

	return ""

}
