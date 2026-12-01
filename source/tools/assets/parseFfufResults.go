package assets

import "exocomp/types"
import "encoding/json"
import "fmt"
import "strconv"
import "strings"

func parseFfufResults(data []byte, target string, in_scope bool) ([]types.Asset, int, error) {

	trimmed := strings.TrimSpace(string(data))

	if trimmed == "" {
		return make([]types.Asset, 0), 0, nil
	} else {

		document := struct {
			Results []ffufImportLine `json:"results"`
		}{}

		if err := json.Unmarshal([]byte(trimmed), &document); err == nil {

			result := make([]types.Asset, 0, len(document.Results))
			invalid := 0

			for _, line := range document.Results {

				value := strings.TrimSpace(line.URL)

				if value == "" {
					value = strings.TrimSpace(line.Host)
				}

				if value == "" {

					invalid++
					continue

				}

				if strings.HasPrefix(value, "http://") == false && strings.HasPrefix(value, "https://") == false {

					if target != "" {
						value = strings.TrimRight(target, "/") + "/" + strings.TrimLeft(value, "/")
					} else {
						value = "https://" + value
					}

				}

				asset := newImportedAsset(types.AssetTypeEndpoint, value, "ffuf", in_scope)
				asset.URL = value
				asset.Endpoint = value
				asset.Domain = hostFromValue(value)
				asset.Props = map[string]string{}

				if line.Status > 0 {
					asset.Props["status_code"] = strconv.Itoa(line.Status)
				}

				if line.Length > 0 {
					asset.Props["content_length"] = strconv.Itoa(line.Length)
				}

				if line.Words > 0 {
					asset.Props["words"] = strconv.Itoa(line.Words)
				}

				if line.Lines > 0 {
					asset.Props["lines"] = strconv.Itoa(line.Lines)
				}

				if line.ContentType != "" {
					asset.Props["content_type"] = line.ContentType
				}

				if line.RedirectLocation != "" {
					asset.Props["redirect_location"] = line.RedirectLocation
				}

				if line.Duration > 0 {
					asset.Props["duration_ms"] = strconv.FormatInt(line.Duration/1000000, 10)
				}

				for name, input := range line.Input {
					if name != "" && input != "" {
						asset.Props["input."+name] = input
					}
				}

				result = append(result, asset)

			}

			return result, invalid, nil

		} else {
			return nil, 0, fmt.Errorf("Cannot parse ffuf results.")
		}

	}

}
